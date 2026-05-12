//go:build windows
// +build windows

package main

import (
	"bufio"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

//go:embed all:scripts
var embedScripts embed.FS

// WorkerRequest 表示从主进程接收的命令
type WorkerRequest struct {
	Type    string `json:"type"`    // "execute", "ping", "shutdown"
	Command string `json:"command"` // 要执行的AHK代码
}

// WorkerResponse 表示返回给主进程的响应
type WorkerResponse struct {
	Success bool   `json:"success"`
	Result  string `json:"result,omitempty"`
	Error   string `json:"error,omitempty"`
}

// AhkWorker 封装AHK DLL操作
type AhkWorker struct {
	ahkDll       *syscall.DLL
	newThread    *syscall.Proc
	scriptDir    string
	embedScripts embed.FS
	bufferPool   sync.Pool
	started      bool
}

func NewAhkWorker() *AhkWorker {
	// Try to use embedded scripts if available, otherwise will fallback to file system
	return &AhkWorker{
		embedScripts: embedScripts,
		bufferPool: sync.Pool{
			New: func() interface{} {
				buf := make([]uint16, 1024)
				return &buf
			},
		},
	}
}

// Init 初始化AHK引擎
func (w *AhkWorker) Init() error {
	if w.started {
		return nil
	}

	// 获取DLL路径
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("获取工作目录失败: %v", err)
	}

	baseDir := filepath.Join(cwd, "plugins", "autohotkey")
	dllPath := filepath.Join(baseDir, "AutoHotkey64.dll")

	// 检查DLL是否存在
	if _, err := os.Stat(dllPath); os.IsNotExist(err) {
		return fmt.Errorf("DLL文件不存在: %s", dllPath)
	}

	w.scriptDir = filepath.Join(baseDir, "scripts")

	// 加载DLL
	dll, err := syscall.LoadDLL(dllPath)
	if err != nil {
		return fmt.Errorf("加载AHK DLL失败: %v", err)
	}
	w.ahkDll = dll

	// 获取NewThread函数
	w.newThread, err = dll.FindProc("NewThread")
	if err != nil {
		return fmt.Errorf("找不到NewThread函数: %v", err)
	}

	w.started = true
	return nil
}

// Execute 执行AHK代码
func (w *AhkWorker) Execute(command string) (string, error) {
	if !w.started || w.newThread == nil {
		return "", fmt.Errorf("AHK引擎未初始化")
	}

	if command == "" {
		return "", fmt.Errorf("脚本内容不能为空")
	}

	// 从对象池获取缓冲区
	bufPtr := w.bufferPool.Get().(*[]uint16)
	buf := *bufPtr
	defer func() {
		for i := range buf {
			buf[i] = 0
		}
		w.bufferPool.Put(bufPtr)
	}()

	returnBufferPtr := uintptr(unsafe.Pointer(&buf[0]))
	defer runtime.KeepAlive(buf)

	// customFunc := strings.HasPrefix(command, "_")
	retrunFunc := ""
	// if !customFunc {
	// 	retrunFunc = `
	// 	_Return(_SuccessStruct("", "ok"))
	// 	`
	// }

	// 读取main.ahk脚本内容（优先从嵌入文件系统读取）
	mainScriptBytes, err := w.readScriptFile("main.ahk")
	if err != nil {
		return "", fmt.Errorf("读取main.ahk失败: %v", err)
	}
	mainScriptContent := string(mainScriptBytes)

	// 预处理#Include指令
	mainScriptContent, err = w.preprocessIncludes(mainScriptContent, "")
	if err != nil {
		return "", fmt.Errorf("预处理#Include失败: %v", err)
	}

	// 将用户脚本包装在try-catch中
	wrappedCommand := fmt.Sprintf(`
try {
	%s
} catch as err { 
	_Return(Format("ERROR: {}", err.Message))
}`, command)

	// 获取项目根路径
	cwd, _ := os.Getwd()
	rootPathLine := fmt.Sprintf(`_ROOT_PATH := "%s"`, cwd)

	// 构建完整脚本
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
		return "", fmt.Errorf("转换脚本失败: %v", err)
	}

	// 执行脚本
	_, _, err = w.newThread.Call(
		uintptr(unsafe.Pointer(scriptPtr)),
		returnBufferPtr,
		0,
		uintptr(10000),
		0,
	)
	if err != nil && err.(syscall.Errno) != 0 {
		return "", fmt.Errorf("调用newThread失败: %v", err)
	}

	// 等待返回结果
	return w.waitReturnBuffer(buf)
}

// ExecuteRaw 执行原始 AHK 代码（不包含 main.ahk，不等待返回）
func (w *AhkWorker) ExecuteRaw(script string) error {
	if !w.started || w.newThread == nil {
		return fmt.Errorf("AHK引擎未初始化")
	}

	if script == "" {
		return fmt.Errorf("脚本内容不能为空")
	}

	scriptPtr, err := syscall.UTF16PtrFromString(script)
	if err != nil {
		return fmt.Errorf("转换脚本失败: %v", err)
	}

	// 执行脚本（不等待返回）
	_, _, err = w.newThread.Call(
		uintptr(unsafe.Pointer(scriptPtr)),
		0, // 不需要返回缓冲区
		0,
		uintptr(0), // 不等待
		0,
	)
	if err != nil && err.(syscall.Errno) != 0 {
		return fmt.Errorf("调用newThread失败: %v", err)
	}

	return nil
}

// waitReturnBuffer 等待UTF-16缓冲区被写入
func (w *AhkWorker) waitReturnBuffer(buf []uint16) (string, error) {
	timeout := time.After(15 * time.Second)
	tick := time.Tick(200 * time.Millisecond)

	for {
		select {
		case <-timeout:
			return "", fmt.Errorf("等待AHK返回超时")
		case <-tick:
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

// preprocessIncludes 预处理#Include指令
func (w *AhkWorker) preprocessIncludes(scriptContent string, baseDir string) (string, error) {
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
					continue
				}

				// 优先从嵌入文件系统读取
				includeBytes, err := w.readScriptFile(includeFile)
				if err != nil {
					// 如果嵌入文件系统读取失败，尝试从文件系统读取（开发模式）
					includeBytes, err = os.ReadFile(includePath)
					if err != nil {
						// 尝试从scripts目录读取
						includePath = filepath.Join(w.scriptDir, includeFile)
						includeBytes, err = os.ReadFile(includePath)
						if err != nil {
							return "", fmt.Errorf("无法读取#Include文件 %s: %v", includeFile, err)
						}
					}
				}

				includeContent := string(includeBytes)
				processedFiles[normalizedPath] = true

				processedInclude, err := processIncludes(includeContent, dir)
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

// readScriptFile 读取脚本文件内容（优先从嵌入文件系统读取，失败则从文件系统读取）
func (w *AhkWorker) readScriptFile(scriptName string) ([]byte, error) {
	// 尝试从嵌入文件系统读取（脚本嵌入在 scripts 目录下）
	possiblePaths := []string{
		filepath.Join("scripts", scriptName),
		scriptName,
	}

	for _, path := range possiblePaths {
		path = filepath.ToSlash(path)
		scriptBytes, err := fs.ReadFile(w.embedScripts, path)
		if err == nil {
			return scriptBytes, nil
		}
	}

	// 如果嵌入文件系统读取失败，尝试从文件系统读取（开发模式或回退）
	scriptPath := filepath.Join(w.scriptDir, scriptName)
	if scriptBytes, err := os.ReadFile(scriptPath); err == nil {
		return scriptBytes, nil
	}

	return nil, fmt.Errorf("无法读取脚本文件: %s", scriptName)
}

// Shutdown 关闭AHK引擎
func (w *AhkWorker) Shutdown() {
	if w.ahkDll != nil {
		w.ahkDll.Release()
	}
	w.started = false
}

func main() {
	worker := NewAhkWorker()

	// 初始化引擎
	if err := worker.Init(); err != nil {
		resp := WorkerResponse{Success: false, Error: err.Error()}
		json.NewEncoder(os.Stdout).Encode(resp)
		os.Exit(1)
	}

	// 发送ready信号
	readyResp := WorkerResponse{Success: true, Result: "ready"}
	json.NewEncoder(os.Stdout).Encode(readyResp)

	// 主循环：从stdin读取命令
	scanner := bufio.NewScanner(os.Stdin)
	// 增大缓冲区至 1MB，支持大型脚本传输
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var req WorkerRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			resp := WorkerResponse{Success: false, Error: fmt.Sprintf("无效的JSON请求: %v, 原始数据长度: %d", err, len(line))}
			json.NewEncoder(os.Stdout).Encode(resp)
			continue
		}

		// 验证请求类型
		if req.Type == "" {
			resp := WorkerResponse{Success: false, Error: fmt.Sprintf("命令类型为空, 原始数据长度: %d", len(line))}
			json.NewEncoder(os.Stdout).Encode(resp)
			continue
		}

		var resp WorkerResponse

		switch req.Type {
		case "ping":
			resp = WorkerResponse{Success: true, Result: "pong"}
		case "shutdown":
			worker.Shutdown()
			resp = WorkerResponse{Success: true, Result: "shutdown"}
			json.NewEncoder(os.Stdout).Encode(resp)
			os.Exit(0)
		case "execute":
			result, err := worker.Execute(req.Command)
			if err != nil {
				resp = WorkerResponse{Success: false, Error: err.Error()}
			} else {
				resp = WorkerResponse{Success: true, Result: result}
			}
		case "execute_raw":
			err := worker.ExecuteRaw(req.Command)
			if err != nil {
				resp = WorkerResponse{Success: false, Error: err.Error()}
			} else {
				resp = WorkerResponse{Success: true, Result: "ok"}
			}
		case "execute_file":
			// 从文件读取脚本内容并执行
			scriptBytes, err := os.ReadFile(req.Command)
			if err != nil {
				resp = WorkerResponse{Success: false, Error: fmt.Sprintf("读取脚本文件失败: %v", err)}
			} else {
				err = worker.ExecuteRaw(string(scriptBytes))
				if err != nil {
					resp = WorkerResponse{Success: false, Error: err.Error()}
				} else {
					resp = WorkerResponse{Success: true, Result: "ok"}
				}
			}
		default:
			resp = WorkerResponse{Success: false, Error: fmt.Sprintf("未知的命令类型: %s", req.Type)}
		}

		json.NewEncoder(os.Stdout).Encode(resp)
	}
}
