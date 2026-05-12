//go:build windows
// +build windows

package service

import (
	"bufio"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/bestk/weuibot/pkg/logger"
	"github.com/bestk/weuibot/backend/utils"
)

// WorkerRequest 发送给 worker 的请求
type WorkerRequest struct {
	Type    string `json:"type"`    // "execute", "ping", "shutdown"
	Command string `json:"command"` // AHK 代码
}

// WorkerResponse 从 worker 接收的响应
type WorkerResponse struct {
	Success bool   `json:"success"`
	Result  string `json:"result,omitempty"`
	Error   string `json:"error,omitempty"`
}

type AhkResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Code    int32       `json:"code"`
}

type ScriptService struct {
	ctx          context.Context
	started      bool
	ahkDll       *syscall.DLL
	newThread    *syscall.Proc
	ahkExec      *syscall.Proc
	ahkFunction  *syscall.Proc
	ahkReady     *syscall.Proc
	ahkGetVar    *syscall.Proc
	ahkAssign    *syscall.Proc
	ahkPause     *syscall.Proc
	addScript    *syscall.Proc
	threadID     uintptr
	scriptDir    string
	embedScripts embed.FS  // 嵌入的脚本文件系统
	resetting    bool      // 标记是否正在重置
	timeoutCount int       // 超时计数
	bufferPool   sync.Pool // 缓冲区对象池

	// 子进程模式
	useWorkerProcess bool           // 是否使用子进程模式
	workerCmd        *exec.Cmd      // worker 进程
	workerStdin      io.WriteCloser // 原始 stdin 管道
	workerStdinBuf   *bufio.Writer  // 带缓冲区的 stdin writer（512KB 缓冲区）
	workerStdout     *bufio.Reader  // 从 worker 读取的管道
	workerMutex      sync.Mutex     // 保护 worker 操作的互斥锁

}

// 创建服务
func NewScriptService(embedScripts ...embed.FS) *ScriptService {
	s := &ScriptService{
		bufferPool: sync.Pool{
			New: func() interface{} {
				// 创建 1024 个 uint16 的缓冲区
				buf := make([]uint16, 1024)
				return &buf
			},
		},
		useWorkerProcess: true, // 默认使用子进程模式
	}
	if len(embedScripts) > 0 {
		s.embedScripts = embedScripts[0]
	}
	return s
}

// getRootPathLine 获取用于设置 _ROOT_PATH 的 AHK 脚本行
func (s *ScriptService) getRootPathLine(suffix string) string {
	cwd, err := utils.GetProjectRoot()
	if err != nil || cwd == "" {
		return ""
	}

	if suffix != "" {
		return fmt.Sprintf(`_ROOT_PATH := "%s"%s`, cwd, suffix)
	}
	return fmt.Sprintf(`_ROOT_PATH := "%s"`, cwd)
}

func (s *ScriptService) Startup(ctx context.Context) error {
	s.ctx = ctx

	if s.useWorkerProcess {
		return s.startWorkerProcess()
	}

	err := s.InitEngine()
	if err != nil {
		return fmt.Errorf("初始化 AHK 引擎失败: %v", err)
	}

	return nil
}

// startWorkerProcess 启动 worker 子进程
func (s *ScriptService) startWorkerProcess() error {
	s.workerMutex.Lock()
	defer s.workerMutex.Unlock()
	return s.startWorkerProcessLocked()
}

// startWorkerProcessLocked 内部方法，调用前必须持有锁
func (s *ScriptService) startWorkerProcessLocked() error {
	if s.started {
		return nil
	}

	// 获取 worker 可执行文件路径
	cwd, err := utils.GetProjectRoot()
	if err != nil {
		return fmt.Errorf("获取工作目录失败: %v", err)
	}

	workerPath := filepath.Join(cwd, "plugins", "autohotkey", "worker.exe")

	if _, err := os.Stat(workerPath); os.IsNotExist(err) {
		logger.Warn().Str("path", workerPath).Msg("⚠️ worker.exe 不存在，回退到直接 DLL 模式")
		s.useWorkerProcess = false
		return s.InitEngine()
	}

	logger.Info().Str("path", workerPath).Msg("🚀 启动 AHK Worker 进程")

	// 创建子进程
	s.workerCmd = exec.Command(workerPath)
	s.workerCmd.Dir = cwd

	// 隐藏子进程窗口
	s.workerCmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}

	// 设置管道
	stdin, err := s.workerCmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("创建 stdin 管道失败: %v", err)
	}
	s.workerStdin = stdin
	s.workerStdinBuf = bufio.NewWriterSize(stdin, 512*1024) // 512KB 缓冲区，足以处理大型脚本

	stdout, err := s.workerCmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("创建 stdout 管道失败: %v", err)
	}
	s.workerStdout = bufio.NewReader(stdout)

	// 启动进程
	if err := s.workerCmd.Start(); err != nil {
		return fmt.Errorf("启动 worker 进程失败: %v", err)
	}

	// 等待 ready 信号（不持锁读取，避免阻塞）
	readyResp, err := s.readWorkerResponseLocked()
	if err != nil {
		s.cleanupWorkerLocked()
		return fmt.Errorf("等待 worker ready 信号失败: %v", err)
	}

	if !readyResp.Success {
		s.cleanupWorkerLocked()
		return fmt.Errorf("worker 初始化失败: %s", readyResp.Error)
	}

	logger.Info().Int("pid", s.workerCmd.Process.Pid).Msg("✅ AHK Worker 进程已就绪")
	s.started = true

	// 监控子进程
	go s.monitorWorkerProcess()

	return nil
}

// monitorWorkerProcess 监控子进程状态
func (s *ScriptService) monitorWorkerProcess() {
	if s.workerCmd == nil || s.workerCmd.Process == nil {
		return
	}

	err := s.workerCmd.Wait()
	if err != nil {
		logger.Warn().Err(err).Msg("⚠️ AHK Worker 进程异常退出")
	} else {
		logger.Info().Msg("👋 AHK Worker 进程正常退出")
	}

	s.workerMutex.Lock()
	s.started = false
	s.workerCmd = nil
	s.workerMutex.Unlock()
}

// stopWorkerProcess 停止 worker 子进程
func (s *ScriptService) stopWorkerProcess() {
	s.workerMutex.Lock()
	defer s.workerMutex.Unlock()
	s.cleanupWorkerLocked()
}

// cleanupWorkerLocked 清理 worker 资源，调用前必须持有锁
func (s *ScriptService) cleanupWorkerLocked() {
	// 尝试发送 shutdown 命令（忽略错误）
	if s.workerStdin != nil {
		req := WorkerRequest{Type: "shutdown"}
		if data, err := json.Marshal(req); err == nil {
			s.workerStdin.Write(append(data, '\n'))
		}
		s.workerStdin.Close()
		s.workerStdin = nil
	}

	// 强制终止
	if s.workerCmd != nil && s.workerCmd.Process != nil {
		// 给进程一点时间正常退出
		time.Sleep(100 * time.Millisecond)
		s.workerCmd.Process.Kill()
	}

	s.workerCmd = nil
	s.workerStdout = nil
	s.started = false
}

// sendWorkerCommand 发送命令给 worker
// 注意：整个请求-响应周期持有锁，避免并发请求导致响应混乱
func (s *ScriptService) sendWorkerCommand(req WorkerRequest) (*WorkerResponse, error) {
	s.workerMutex.Lock()
	defer s.workerMutex.Unlock()

	if s.workerStdin == nil || s.workerStdout == nil {
		return nil, fmt.Errorf("worker 未启动")
	}

	// 验证请求类型
	if req.Type == "" {
		return nil, fmt.Errorf("命令类型不能为空")
	}

	// 发送 JSON 命令（使用带缓冲的 writer）
	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %v", err)
	}

	// 写入数据并刷新缓冲区
	_, err = s.workerStdinBuf.Write(append(data, '\n'))
	if err != nil {
		return nil, fmt.Errorf("发送命令失败: %v", err)
	}
	if err = s.workerStdinBuf.Flush(); err != nil {
		return nil, fmt.Errorf("刷新缓冲区失败: %v", err)
	}

	// 读取响应（持锁状态）
	return s.readWorkerResponseInternal(s.workerStdout)
}

// readWorkerResponseInternal 内部读取响应方法
func (s *ScriptService) readWorkerResponseInternal(stdout *bufio.Reader) (*WorkerResponse, error) {
	if stdout == nil {
		return nil, fmt.Errorf("worker stdout 未初始化")
	}

	// 设置读取超时（15秒）
	done := make(chan struct{})
	var line string
	var readErr error

	go func() {
		line, readErr = stdout.ReadString('\n')
		close(done)
	}()

	select {
	case <-done:
		if readErr != nil {
			return nil, fmt.Errorf("读取响应失败: %v", readErr)
		}
	case <-time.After(15 * time.Second):
		return nil, fmt.Errorf("读取响应超时")
	}

	var resp WorkerResponse
	if err := json.Unmarshal([]byte(line), &resp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}

	return &resp, nil
}

// readWorkerResponseLocked 读取 worker 响应（调用前已持有锁）
func (s *ScriptService) readWorkerResponseLocked() (*WorkerResponse, error) {
	return s.readWorkerResponseInternal(s.workerStdout)
}

// restartWorkerProcess 重启 worker 进程
func (s *ScriptService) restartWorkerProcess() error {
	logger.Info().Msg("正在重启 AHK Worker 进程...")
	s.workerMutex.Lock()
	defer s.workerMutex.Unlock()

	s.cleanupWorkerLocked()
	time.Sleep(300 * time.Millisecond)
	return s.startWorkerProcessLocked()
}

// 自动检测系统位数并返回 DLL 路径 + 脚本路径根目录
func (s *ScriptService) GetAhkDllPath() (string, error) {
	root, _ := utils.GetProjectRoot()

	dllPath := filepath.Join(
		root,
		"plugins",
		"autohotkey",
		"AutoHotkey64.dll",
	)
	logger.Debug().Str("path", dllPath).Str("arch", runtime.GOARCH).Msg("使用 AHK DLL")

	// 检查 DLL 文件是否存在
	if _, err := os.Stat(dllPath); os.IsNotExist(err) {
		return "", fmt.Errorf("DLL 文件不存在: %s", dllPath)
	}

	return dllPath, nil
}

func (s *ScriptService) GetScriptsPath() (string, error) {
	root, _ := utils.GetProjectRoot()
	scriptPath := filepath.Join(
		root,
		"plugins",
		"autohotkey",
		"scripts",
	)

	return scriptPath, nil
}

// 初始化 AHK 引擎（直接 DLL 模式）
func (s *ScriptService) InitEngine() error {
	if s.started {
		logger.Info().Msg("AHK 引擎已初始化")
		return nil
	}

	// 获取 DLL 和脚本路径
	dllPath, err := s.GetAhkDllPath()
	if err != nil {
		logger.Error().Err(err).Msg("获取 AHK DLL 路径失败")
		return err
	}

	scriptDir, err := s.GetScriptsPath()
	if err != nil {
		logger.Error().Err(err).Msg("获取 AHK 脚本路径失败")
		return err
	}

	s.scriptDir = scriptDir

	// 加载 DLL 和函数
	dll, err := syscall.LoadDLL(dllPath)
	if err != nil {
		return fmt.Errorf("加载 AHK DLL 失败: %v", err)
	}
	s.ahkDll = dll

	s.ahkExec, err = dll.FindProc("ahkExec")
	if err != nil {
		return fmt.Errorf("找不到 ahkExec 函数: %v", err)
	}

	s.ahkFunction, err = dll.FindProc("ahkFunction")
	if err != nil {
		return fmt.Errorf("找不到 ahkFunction 函数: %v", err)
	}

	// 加载可选函数
	s.ahkReady, _ = dll.FindProc("ahkReady")
	s.ahkGetVar, _ = dll.FindProc("ahkGetVar")
	s.ahkAssign, _ = dll.FindProc("ahkAssign")
	s.ahkPause, _ = dll.FindProc("ahkPause")
	s.addScript, _ = dll.FindProc("addScript")

	s.newThread, err = dll.FindProc("NewThread")
	if err != nil {
		return fmt.Errorf("找不到 NewThread 函数: %v", err)
	}

	s.started = true
	logger.Info().Msg("🚀 AHK 引擎初始化成功")
	return nil
}

func (s *ScriptService) CallFuncSync(scriptName string, args []interface{}) (*AhkResponse, error) {
	command := s.parseCommand(scriptName, args)
	ret, err := s.ExecuteScript(command)
	if err != nil {
		return nil, err
	}

	var response AhkResponse
	if err := json.Unmarshal([]byte(ret), &response); err != nil {
		return nil, fmt.Errorf("解析 AHK 响应失败: %v, raw: %s", err, ret)
	}

	return &response, nil
}

// ExecuteScriptFile 在新线程中执行脚本文件（不等待返回）
func (s *ScriptService) ExecuteScriptFile(scriptPath string) error {
	// Worker 模式下，读取脚本内容然后通过 execute_raw 命令执行
	if s.useWorkerProcess {
		scriptBytes, err := s.readScriptFile(scriptPath)
		if err != nil {
			return fmt.Errorf("读取脚本文件失败: %v", err)
		}

		rootPathLine := s.getRootPathLine("\n")
		script := string(scriptBytes)
		// 总是在脚本开头添加 _ROOT_PATH 变量定义
		if rootPathLine != "" {
			script = rootPathLine + script
		}

		// 预处理 #Include 指令，将 #Include 替换为实际文件内容
		scriptDir := filepath.Dir(scriptPath)
		script, err = s.preprocessIncludes(script, scriptDir)
		if err != nil {
			return fmt.Errorf("预处理 #Include 指令失败: %v", err)
		}

		// 通过 worker 执行（使用 execute_raw）
		req := WorkerRequest{
			Type:    "execute_raw",
			Command: script,
		}
		resp, err := s.sendWorkerCommand(req)
		if err != nil {
			return fmt.Errorf("执行脚本失败: %v", err)
		}
		if !resp.Success {
			return fmt.Errorf("%s", resp.Error)
		}
		return nil
	}

	// 直接 DLL 模式
	if !s.started || s.newThread == nil {
		return fmt.Errorf("AHK 引擎未初始化")
	}

	// 读取脚本文件内容（从嵌入文件系统或文件系统）
	scriptBytes, err := s.readScriptFile(scriptPath)
	if err != nil {
		return fmt.Errorf("读取脚本文件失败: %v", err)
	}

	// 获取项目根路径，用于在脚本中设置全局变量
	rootPathLine := s.getRootPathLine("\n")

	// 在脚本开头插入 _ROOT_PATH 设置（如果脚本中还没有定义）
	// 注意：检查的是变量定义（:=），而不是变量使用
	script := string(scriptBytes)
	if rootPathLine != "" && !strings.Contains(script, "_ROOT_PATH :=") {
		script = rootPathLine + script
	}

	// 预处理 #Include 指令，将 #Include 替换为实际文件内容
	scriptDir := filepath.Dir(scriptPath)
	script, err = s.preprocessIncludes(script, scriptDir)
	if err != nil {
		return fmt.Errorf("预处理 #Include 指令失败: %v", err)
	}

	// 将脚本内容转换为 UTF-16
	scriptPtr, err := syscall.UTF16PtrFromString(script)
	if err != nil {
		return fmt.Errorf("转换脚本失败: %v", err)
	}

	// 创建新线程执行脚本（不等待返回）
	_, _, err = s.newThread.Call(
		uintptr(unsafe.Pointer(scriptPtr)),
		0, // 不需要返回缓冲区
		0,
		uintptr(0), // 不等待
		0,
	)

	if err != nil && err.(syscall.Errno) != 0 {
		return fmt.Errorf("调用 NewThread 失败: %v", err)
	}

	return nil
}

// GetCacheInfo 获取缓存信息
func (s *ScriptService) GetCacheInfo() (map[string]interface{}, error) {
	cwd, err := utils.GetProjectRoot()
	if err != nil {
		return nil, fmt.Errorf("获取工作目录失败: %v", err)
	}

	cacheDir := filepath.Join(cwd, "cache")
	windowCacheFile := filepath.Join(cacheDir, "window_handles.json")
	buttonCacheFile := filepath.Join(cacheDir, "button_handles.json")

	result := map[string]interface{}{
		"windowCache": map[string]interface{}{
			"exists": false,
			"size":   int64(0),
			"items":  0,
		},
		"buttonCache": map[string]interface{}{
			"exists": false,
			"size":   int64(0),
			"items":  0,
		},
		"totalItems": 0,
		"lastUpdate": nil,
	}

	// 检查窗口句柄缓存
	if info, err := os.Stat(windowCacheFile); err == nil {
		windowCache := result["windowCache"].(map[string]interface{})
		windowCache["exists"] = true
		windowCache["size"] = info.Size()
		windowCache["modTime"] = info.ModTime()

		// 读取文件内容计算缓存项数量
		if data, err := os.ReadFile(windowCacheFile); err == nil {
			var cacheData map[string]interface{}
			if err := json.Unmarshal(data, &cacheData); err == nil {
				windowCache["items"] = len(cacheData)
			}
		}
	}

	// 检查按钮句柄缓存
	if info, err := os.Stat(buttonCacheFile); err == nil {
		buttonCache := result["buttonCache"].(map[string]interface{})
		buttonCache["exists"] = true
		buttonCache["size"] = info.Size()
		buttonCache["modTime"] = info.ModTime()

		if data, err := os.ReadFile(buttonCacheFile); err == nil {
			var cacheData map[string]interface{}
			if err := json.Unmarshal(data, &cacheData); err == nil {
				buttonCache["items"] = len(cacheData)
			}
		}
	}

	// 计算总缓存项数
	windowItems := result["windowCache"].(map[string]interface{})["items"].(int)
	buttonItems := result["buttonCache"].(map[string]interface{})["items"].(int)
	result["totalItems"] = windowItems + buttonItems

	// 获取最后更新时间
	var lastModTime time.Time
	if windowModTime, ok := result["windowCache"].(map[string]interface{})["modTime"].(time.Time); ok && !windowModTime.IsZero() {
		lastModTime = windowModTime
	}
	if buttonModTime, ok := result["buttonCache"].(map[string]interface{})["modTime"].(time.Time); ok && !buttonModTime.IsZero() {
		if lastModTime.IsZero() || buttonModTime.After(lastModTime) {
			lastModTime = buttonModTime
		}
	}
	if !lastModTime.IsZero() {
		result["lastUpdate"] = lastModTime.Format("2006-01-02 15:04:05")
	}

	return result, nil
}

// ClearHandleCache 清除句柄缓存
func (s *ScriptService) ClearHandleCache() (*AhkResponse, error) {
	ret, err := s.CallFuncSync("_ClearHandleCache", []interface{}{})
	if err != nil {
		return nil, fmt.Errorf("清除句柄缓存失败: %v", err)
	}
	return ret, nil
}

// 执行 AutoHotkey 脚本（核心方法）
func (s *ScriptService) ExecuteScript(command string) (ret string, err error) {
	// logger.Debug().Str("cmd", command).Msg("")

	// 参数验证
	if command == "" {
		return "", fmt.Errorf("脚本内容不能为空")
	}

	// 使用子进程模式
	if s.useWorkerProcess {
		// 如果 worker 未启动，等待一小段时间（可能正在重启）
		if !s.started {
			// 等待最多 3 秒让 worker 重启完成
			for i := 0; i < 6; i++ {
				time.Sleep(500 * time.Millisecond)
				if s.started {
					break
				}
			}
			// 如果仍未启动，尝试手动启动
			if !s.started {
				if err := s.startWorkerProcess(); err != nil {
					return "", fmt.Errorf("worker 启动失败: %v", err)
				}
			}
		}
		return s.executeViaWorker(command)
	}

	// 回退到直接 DLL 模式
	return s.executeViaDLL(command)
}

// executeViaWorker 通过子进程执行
func (s *ScriptService) executeViaWorker(command string) (string, error) {
	req := WorkerRequest{
		Type:    "execute",
		Command: command,
	}

	resp, err := s.sendWorkerCommand(req)
	if err != nil {
		// Worker 可能已崩溃，尝试重启（后台）
		logger.Warn().Err(err).Msg("Worker 通信失败，后台重启")
		go func() {
			if restartErr := s.restartWorkerProcess(); restartErr != nil {
				logger.Error().Err(restartErr).Msg("Worker 重启失败")
			}
		}()
		// 不重试相同命令（可能是非法代码导致的崩溃），直接返回错误
		return "", fmt.Errorf("AHK 执行失败（可能是代码语法错误），Worker 已在后台重启")
	}

	if !resp.Success {
		return "", fmt.Errorf("%s", resp.Error)
	}

	// logger.Debug().Str("ret", resp.Result).Msg("")
	return resp.Result, nil
}

// executeViaDLL 直接通过 DLL 执行（保留原有逻辑）
func (s *ScriptService) executeViaDLL(command string) (ret string, err error) {
	if !s.started || s.newThread == nil {
		return "", fmt.Errorf("AHK 引擎未初始化")
	}

	// 使用带超时的 goroutine 执行，防止 DLL 崩溃导致永久阻塞
	type result struct {
		ret string
		err error
	}
	resultChan := make(chan result, 1)

	go func() {
		// 捕获 Go 层面的 panic
		defer func() {
			if r := recover(); r != nil {
					logger.Error().Msgf("goroutine 发生 panic: %v, cmd=%s", r, command)
				resultChan <- result{"", fmt.Errorf("执行 AHK 脚本时发生 panic: %v", r)}
			}
		}()

		// 从对象池获取缓冲区
		bufPtr := s.bufferPool.Get().(*[]uint16)
		buf := *bufPtr
		defer func() {
			// 清空缓冲区并归还到池中
			for i := range buf {
				buf[i] = 0
			}
			s.bufferPool.Put(bufPtr)
		}()

		returnBufferPtr := uintptr(unsafe.Pointer(&buf[0]))
		// 确保在整个函数执行期间 buf 不会被 GC 回收
		defer runtime.KeepAlive(buf)

		// customFunc := strings.HasPrefix(command, "_")
		retrunFunc := ""
		// if !customFunc {
		// 	retrunFunc = `
		// 	_Return(_SuccessStruct("", "ok"))
		// 	`
		// }

		// 读取 main.ahk 脚本内容（从嵌入文件系统或文件系统）
		mainScriptPath := filepath.Join(s.scriptDir, "main.ahk")
		mainScriptBytes, err := s.readScriptFile(mainScriptPath)
		if err != nil {
			resultChan <- result{"", fmt.Errorf("读取 main.ahk 失败: %v", err)}
			return
		}
		mainScriptContent := string(mainScriptBytes)

		// 预处理 #Include 指令，将 #Include 替换为实际文件内容
		mainScriptContent, err = s.preprocessIncludes(mainScriptContent, s.scriptDir)
		if err != nil {
			resultChan <- result{"", fmt.Errorf("预处理 #Include 指令失败: %v", err)}
			return
		}

		// 将用户脚本包装在 try-catch 中，防止 AHK 层面的错误导致崩溃
		wrappedCommand := fmt.Sprintf(`
try {
	%s
} catch as err { 
	_Return(Format("ERROR: {}", err.Message))
}`, command)

		// 获取项目根路径，用于在脚本中设置全局变量
		rootPathLine := s.getRootPathLine("")

		// 将 main.ahk 的内容直接嵌入脚本，而不是使用 #Include
		script := fmt.Sprintf(`
#Requires AutoHotkey v2.0
%s
%s
_RETURN_PTR := %d
%s
%s
`, rootPathLine, mainScriptContent, returnBufferPtr, wrappedCommand, retrunFunc)

		scriptPtr, err := syscall.UTF16PtrFromString(script)
		if err != nil {
			resultChan <- result{"", fmt.Errorf("转换脚本失败: %v", err)}
			return
		}

		// 启动新线程执行 AHK 脚本
		_, _, err = s.newThread.Call(
			uintptr(unsafe.Pointer(scriptPtr)),
			returnBufferPtr,
			0,
			uintptr(10000),
			0,
		)
		if err != nil && err.(syscall.Errno) != 0 {
			logger.Error().Err(err).Msg("newThread.Call 失败")
			resultChan <- result{"", fmt.Errorf("调用 newThread 失败: %v", err)}
			return
		}

		ret, err := s.WaitReturnBuffer(buf)
		if err != nil {
			resultChan <- result{"", err}
			return
		}

		// logger.Debug().Str("ret", ret).Msg("")
		resultChan <- result{ret, nil}
	}()

	// 等待结果或超时（15秒总超时）
	select {
	case res := <-resultChan:
		if res.err != nil {
			logger.Error().Err(res.err).Msg("执行失败")
		} else if strings.HasPrefix(res.ret, "ERROR:") {
			logger.Warn().Str("ret", res.ret).Msg("AHK 脚本返回错误")
		}
		return res.ret, res.err
	case <-time.After(15 * time.Second):
		s.timeoutCount++
		logger.Warn().Int("count", s.timeoutCount).Str("cmd", command).Msg("ExecuteScript 超时")

		// 只在未重置时才触发重新初始化，避免重复重置
		if !s.resetting {
			s.resetting = true
			go func() {
				logger.Info().Msg("后台重新初始化 AHK 引擎...")
				s.Shutdown()
				time.Sleep(2 * time.Second)
				if err := s.InitEngine(); err != nil {
					logger.Error().Err(err).Msg("重新初始化失败")
				} else {
					logger.Info().Msg("引擎重新初始化成功")
					s.timeoutCount = 0 // 重置成功后清零计数
				}
				s.resetting = false
			}()
		}

		// 警告：goroutine 泄漏（无法强制终止阻塞的 syscall）
		if s.timeoutCount > 5 {
			logger.Warn().Int("count", s.timeoutCount).Msg("⚠️ 检测到多次超时，可能存在 goroutine 泄漏，建议重启应用")
		}

		return "", fmt.Errorf("执行 AHK 脚本超时（可能是脚本错误或 DLL 崩溃），引擎正在后台重置")
	}
}

// WaitReturnBuffer 等待 UTF-16 内存缓冲区被 AHK 写入字符串
func (s *ScriptService) WaitReturnBuffer(buf []uint16) (string, error) {
	timeout := time.After(15 * time.Second)
	tick := time.Tick(200 * time.Millisecond)

	for {
		select {
		case <-timeout:
			return "", fmt.Errorf("等待 AHK 返回超时")
		case <-tick:
			// 找到 UTF-16 结束符
			n := 0
			for n < len(buf) && buf[n] != 0 {
				n++
			}
			if n > 0 {
				result := syscall.UTF16ToString(buf[:n])
				return result, nil
			}
		}
	}
}

// 检查 AutoHotkey 线程是否准备就绪
func (s *ScriptService) IsReady() bool {
	if s.ahkReady == nil {
		logger.Warn().Msg("ahkReady 函数不可用")
		return false
	}

	ready, _, _ := s.ahkReady.Call(s.threadID)
	logger.Debug().Uint64("threadID", uint64(s.threadID)).Bool("ready", ready != 0).Msg("检查 AutoHotkey 线程是否准备就绪")
	return ready != 0
}

// 设置 AutoHotkey 变量值
func (s *ScriptService) SetVariable(varName, value string) error {
	if !s.started {
		return fmt.Errorf("AHK 引擎未初始化")
	}

	if s.ahkAssign == nil {
		return fmt.Errorf("ahkAssign 函数不可用")
	}

	varNamePtr, err := syscall.UTF16PtrFromString(varName)
	if err != nil {
		return fmt.Errorf("转换变量名失败: %v", err)
	}

	valuePtr, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		return fmt.Errorf("转换变量值失败: %v", err)
	}

	ret, _, lastErr := s.ahkAssign.Call(
		s.threadID,
		uintptr(unsafe.Pointer(varNamePtr)),
		uintptr(unsafe.Pointer(valuePtr)),
	)

	if ret != 0 {
		return fmt.Errorf("设置变量失败: %v", lastErr)
	}

	logger.Debug().Str("varName", varName).Str("value", value).Msg("设置变量")
	return nil
}

// 暂停/恢复脚本执行
func (s *ScriptService) Pause(pause bool) error {
	if !s.started {
		return fmt.Errorf("AHK 引擎未初始化")
	}

	if s.ahkPause == nil {
		return fmt.Errorf("ahkPause 函数不可用")
	}

	pauseValue := 0
	if pause {
		pauseValue = 1
	}

	ret, _, lastErr := s.ahkPause.Call(
		s.threadID,
		uintptr(pauseValue),
	)

	if ret != 0 {
		return fmt.Errorf("暂停/恢复脚本失败: %v", lastErr)
	}

	logger.Debug().Bool("pause", pause).Msg("脚本暂停状态")
	return nil
}

// 释放资源
func (s *ScriptService) Shutdown() error {
	// 停止 worker 进程
	if s.useWorkerProcess {
		s.stopWorkerProcess()
	}

	if !s.started {
		return nil
	}

	// 释放 DLL
	if s.ahkDll != nil {
		if err := s.ahkDll.Release(); err != nil {
			logger.Error().Err(err).Msg("释放 AHK DLL 失败")
			return err
		}
	}

	s.started = false
	s.ahkDll = nil
	s.newThread = nil
	s.ahkExec = nil
	s.ahkFunction = nil
	s.ahkReady = nil
	s.ahkGetVar = nil
	s.ahkAssign = nil
	s.ahkPause = nil
	s.threadID = 0

	logger.Info().Msg("AHK 引擎已关闭")
	return nil
}

func (s *ScriptService) parseCommand(scriptName string, args []interface{}) string {
	callCmd := scriptName + "("
	for i, arg := range args {
		if i > 0 {
			callCmd += ", "
		}

		switch v := arg.(type) {
		case int, int32, int64, uintptr:
			callCmd += fmt.Sprintf("%v", v) // 整数不加引号
		default:
			callCmd += fmt.Sprintf("\"%v\"", v) // 其他类型加引号
		}
	}

	callCmd += ")"
	return callCmd
}

// UTF16PtrToString 将 UTF-16 指针转换为 Go 字符串
func UTF16PtrToString(ptr *uint16) string {
	if ptr == nil {
		return ""
	}
	// 使用 syscall.UTF16ToString 转换
	// 需要将指针转换为切片
	p := unsafe.Pointer(ptr)
	str := syscall.UTF16ToString((*[1 << 20]uint16)(p)[:])
	return str
}

// readScriptFile 读取脚本文件内容
func (s *ScriptService) readScriptFile(scriptPath string) ([]byte, error) {
	// 开发模式或调试模式下，优先尝试从文件系统读取（便于调试）
	if utils.IsDevMode() || utils.IsDebugMode() {
		if _, err := os.Stat(scriptPath); err == nil {
			scriptBytes, err := os.ReadFile(scriptPath)
			if err == nil {
				return scriptBytes, nil
			}
		}
	}

	// 从嵌入文件系统读取
	// 保留完整的相对路径结构（包括子目录）
	relPath := scriptPath
	if filepath.IsAbs(scriptPath) {
		// 尝试提取相对于 scripts 目录的路径
		// 统一使用正斜杠进行匹配
		normalizedScriptPath := filepath.ToSlash(scriptPath)
		if idx := strings.Index(normalizedScriptPath, "plugins/autohotkey/scripts/"); idx >= 0 {
			relPath = scriptPath[idx+len("plugins/autohotkey/scripts/"):]
		} else if idx := strings.Index(normalizedScriptPath, "scripts/"); idx >= 0 {
			relPath = scriptPath[idx+len("scripts/"):]
		} else {
			relPath = filepath.Base(scriptPath)
		}
	}

	// 尝试多个可能的路径
	possiblePaths := []string{
		filepath.Join("plugins", "autohotkey", "scripts", relPath),
		relPath,
		filepath.Join("scripts", relPath),
	}

	for _, path := range possiblePaths {
		path = filepath.ToSlash(path)
		// 如果 embedScripts 未初始化，fs.ReadFile 会返回错误，这是正常的
		scriptBytes, err := fs.ReadFile(s.embedScripts, path)
		if err == nil {
			return scriptBytes, nil
		}
	}

	return nil, fmt.Errorf("无法读取脚本文件: %s (IsDevMode=%v, IsDebugMode=%v)", scriptPath, utils.IsDevMode(), utils.IsDebugMode())
}

// preprocessIncludes 预处理脚本中的 #Include 指令
func (s *ScriptService) preprocessIncludes(scriptContent string, baseDir string) (string, error) {
	includeRegex := regexp.MustCompile(`(?i)(?m)^\s*#Include\s+(?:"([^"]+)"|<([^>]+)>|([^\s]+))`)

	processedFiles := make(map[string]bool)

	var processIncludes func(content string, dir string) (string, error)
	processIncludes = func(content string, dir string) (string, error) {
		lines := strings.Split(content, "\n")
		var result strings.Builder

		for _, line := range lines {
			matches := includeRegex.FindStringSubmatch(line)
			if matches != nil {
				var includeFile string
				if matches[1] != "" {
					includeFile = matches[1]
				} else if matches[2] != "" {
					includeFile = matches[2]
				} else if matches[3] != "" {
					includeFile = matches[3]
				}

				if includeFile == "" {
					result.WriteString(line)
					result.WriteString("\n")
					continue
				}

				var includePath string
				if filepath.IsAbs(includeFile) {
					includePath = includeFile
				} else {
					includePath = filepath.Join(dir, includeFile)
				}

				normalizedPath := filepath.ToSlash(includePath)
				if processedFiles[normalizedPath] {
					logger.Debug().Str("file", includeFile).Msg("跳过已处理的文件（防止循环依赖）")
					continue
				}

				includeBytes, err := s.readScriptFile(includePath)
				if err != nil {
					return "", fmt.Errorf("无法读取 #Include 文件 %s: %v", includeFile, err)
				}

				includeContent := string(includeBytes)
				processedFiles[normalizedPath] = true

				// 使用 include 文件所在目录作为新的基础目录（支持嵌套 include）
				includeDir := filepath.Dir(includePath)
				processedInclude, err := processIncludes(includeContent, includeDir)
				if err != nil {
					return "", err
				}

				result.WriteString(processedInclude)
				result.WriteString("\n")
			} else {
				result.WriteString(line)
				result.WriteString("\n")
			}
		}

		return result.String(), nil
	}

	return processIncludes(scriptContent, baseDir)
}
