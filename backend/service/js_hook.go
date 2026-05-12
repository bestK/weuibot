package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/bestk/weuibot/backend/model"
	"github.com/bestk/weuibot/pkg/logger"
	"github.com/dop251/goja"
	"github.com/fsnotify/fsnotify"
	"github.com/go-resty/resty/v2"
)

// HookResult JavaScript 处理结果
type HookResult struct {
	Reply string // 回复内容
	Skip  bool   // 是否跳过（不回复）
	UseAI bool   // 是否使用 AI 处理
}

// JSHookService JavaScript 消息钩子服务
type JSHookService struct {
	scriptPath string
	vm         *goja.Runtime
	onMessage  goja.Callable
	scriptService *ScriptService
	httpClient *resty.Client
	watcher    *fsnotify.Watcher
	mu         sync.Mutex
	loaded     bool
	enabled    bool
	lastError  string
}

// NewJSHookService 创建 JS Hook 服务
func NewJSHookService(scriptPath string, scriptService *ScriptService) *JSHookService {
	s := &JSHookService{
		scriptPath: scriptPath,
		scriptService: scriptService,
		httpClient: resty.New(),
	}
	return s
}

// IsEnabled 检查 Hook 是否启用且已加载
func (s *JSHookService) IsEnabled() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.enabled && s.loaded
}

// SetEnabled 设置启用状态
func (s *JSHookService) SetEnabled(enabled bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.enabled = enabled
}

// SetScriptPath 设置脚本路径
func (s *JSHookService) SetScriptPath(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scriptPath = path
}

// Load 加载脚本
func (s *JSHookService) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 读取脚本文件
	absPath, err := filepath.Abs(s.scriptPath)
	if err != nil {
		s.lastError = fmt.Sprintf("获取脚本路径失败: %v", err)
		return fmt.Errorf(s.lastError)
	}

	content, err := os.ReadFile(absPath)
	if err != nil {
		s.lastError = fmt.Sprintf("读取脚本失败: %v", err)
		return fmt.Errorf(s.lastError)
	}

	// 创建新的 JS 运行时
	s.vm = goja.New()

	// 注册内置函数
	s.registerBuiltins()

	// 执行脚本
	_, err = s.vm.RunString(string(content))
	if err != nil {
		s.lastError = fmt.Sprintf("执行脚本失败: %v", err)
		return fmt.Errorf(s.lastError)
	}

	// 获取 onMessage 函数
	onMessageVal := s.vm.Get("onMessage")
	if onMessageVal == nil || goja.IsUndefined(onMessageVal) {
		s.lastError = "脚本中未定义 onMessage 函数"
		return fmt.Errorf(s.lastError)
	}

	onMessage, ok := goja.AssertFunction(onMessageVal)
	if !ok {
		s.lastError = "onMessage 不是一个有效的函数"
		return fmt.Errorf(s.lastError)
	}

	s.onMessage = onMessage
	s.loaded = true
	s.lastError = ""
	logger.Info().Str("path", absPath).Msg("✅ JS Hook 脚本已加载")

	// 设置文件监听
	go s.watchFile(absPath)

	return nil
}

// watchFile 监听脚本文件变化
func (s *JSHookService) watchFile(filePath string) {
	s.mu.Lock()
	if s.watcher != nil {
		s.watcher.Close()
	}
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		logger.Warn().Err(err).Msg("无法创建文件监听器")
		s.mu.Unlock()
		return
	}
	s.watcher = watcher
	s.mu.Unlock()

	defer watcher.Close()

	if err := watcher.Add(filePath); err != nil {
		logger.Warn().Err(err).Str("path", filePath).Msg("无法监听脚本文件")
		return
	}

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			// 监听写入或重命名（有些编辑器通过重命名保存）事件
			if event.Has(fsnotify.Write) || event.Has(fsnotify.Rename) {
				// 延迟一小会儿，等待文件写入完成
				time.Sleep(100 * time.Millisecond)
				logger.Info().Str("path", filePath).Msg("🔄 检测到脚本更改，正在自动重载")
				if err := s.Reload(); err != nil {
					logger.Warn().Err(err).Msg("脚本重载失败")
				}
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			logger.Warn().Err(err).Msg("文件监听错误")
		}
	}
}

// registerBuiltins 注册内置函数
func (s *JSHookService) registerBuiltins() {
	// httpGet(url)
	s.vm.Set("httpGet", func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) < 1 {
			return s.vm.ToValue(map[string]interface{}{"error": "缺少 URL 参数"})
		}
		url := call.Arguments[0].String()
		resp, err := s.httpClient.R().Get(url)
		if err != nil {
			return s.vm.ToValue(map[string]interface{}{"error": err.Error()})
		}

		result := map[string]interface{}{
			"status": resp.StatusCode(),
			"body":   resp.String(),
		}
		var jsonData interface{}
		if err := json.Unmarshal(resp.Body(), &jsonData); err == nil {
			result["json"] = jsonData
		}
		return s.vm.ToValue(result)
	})

	// httpPost(url, body)
	s.vm.Set("httpPost", func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) < 1 {
			return s.vm.ToValue(map[string]interface{}{"error": "缺少 URL 参数"})
		}
		url := call.Arguments[0].String()
		req := s.httpClient.R()

		if len(call.Arguments) >= 2 {
			body := call.Arguments[1].Export()
			if str, ok := body.(string); ok {
				req.SetBody(str)
			} else {
				req.SetBody(body)
			}
		}

		resp, err := req.Post(url)
		if err != nil {
			return s.vm.ToValue(map[string]interface{}{"error": err.Error()})
		}

		result := map[string]interface{}{
			"status": resp.StatusCode(),
			"body":   resp.String(),
		}
		var jsonData interface{}
		if err := json.Unmarshal(resp.Body(), &jsonData); err == nil {
			result["json"] = jsonData
		}
		return s.vm.ToValue(result)
	})

	// console.log
	console := s.vm.NewObject()
	console.Set("log", func(call goja.FunctionCall) goja.Value {
		args := make([]interface{}, len(call.Arguments))
		for i, arg := range call.Arguments {
			args[i] = arg.Export()
		}
		logger.Info().Msgf("[JS] %v", args)
		return goja.Undefined()
	})
	s.vm.Set("console", console)

	// log 函数（简写）
	s.vm.Set("log", func(call goja.FunctionCall) goja.Value {
		args := make([]interface{}, len(call.Arguments))
		for i, arg := range call.Arguments {
			args[i] = arg.Export()
		}
		logger.Info().Msgf("[JS] %v", args)
		return goja.Undefined()
	})

	// sendText 发送文本消息
	s.vm.Set("sendText", func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) < 2 {
			return s.vm.ToValue(map[string]interface{}{
				"success": false,
				"error":   "sendText 需要 2 个参数: target, content",
			})
		}
		target := call.Arguments[0].String()
		content := call.Arguments[1].String()

		if s.scriptService != nil {
			ret, err := s.scriptService.CallFuncSync("SendText", []interface{}{target, content})
			if err != nil {
				return s.vm.ToValue(map[string]interface{}{
					"success": false,
					"error":   err.Error(),
				})
			}
			return s.vm.ToValue(map[string]interface{}{
				"success": ret.Code == 200,
				"message": ret.Message,
			})
		}
		return s.vm.ToValue(map[string]interface{}{
			"success": false,
			"error":   "AHK 服务不可用",
		})
	})

	// sendFile 发送文件
	s.vm.Set("sendFile", func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) < 2 {
			return s.vm.ToValue(map[string]interface{}{
				"success": false,
				"error":   "sendFile 需要 2 个参数: target, filePath",
			})
		}
		target := call.Arguments[0].String()
		filePath := call.Arguments[1].String()

		if s.scriptService != nil {
			ret, err := s.scriptService.CallFuncSync("SendFile", []interface{}{target, filePath})
			if err != nil {
				return s.vm.ToValue(map[string]interface{}{
					"success": false,
					"error":   err.Error(),
				})
			}
			return s.vm.ToValue(map[string]interface{}{
				"success": ret.Code == 200,
				"message": ret.Message,
			})
		}
		return s.vm.ToValue(map[string]interface{}{
			"success": false,
			"error":   "AHK 服务不可用",
		})
	})
}

// ProcessMessage 处理消息
func (s *JSHookService) ProcessMessage(msg model.Message) (*HookResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.loaded || s.onMessage == nil {
		return nil, fmt.Errorf("脚本未加载")
	}

	// 将消息转换为 JS 对象
	msgObj := s.vm.NewObject()
	msgObj.Set("seq", msg.Seq)
	msgObj.Set("time", msg.Time)
	msgObj.Set("talker", msg.Talker)
	msgObj.Set("talkerName", msg.TalkerName)
	msgObj.Set("isChatRoom", msg.IsChatRoom)
	msgObj.Set("sender", msg.Sender)
	msgObj.Set("senderName", msg.SenderName)
	msgObj.Set("isSelf", msg.IsSelf)
	msgObj.Set("type", msg.Type)
	msgObj.Set("subType", msg.SubType)
	msgObj.Set("content", msg.Content)

	// 调用 onMessage 函数
	result, err := s.onMessage(goja.Undefined(), msgObj)
	if err != nil {
		return nil, fmt.Errorf("调用 onMessage 失败: %v", err)
	}

	// 解析返回值
	return s.parseResult(result)
}

// parseResult 解析 JS 返回值
func (s *JSHookService) parseResult(result goja.Value) (*HookResult, error) {
	// null 或 undefined -> 跳过
	if result == nil || goja.IsNull(result) || goja.IsUndefined(result) {
		return &HookResult{Skip: true}, nil
	}

	exported := result.Export()

	// 字符串 -> 直接回复
	if str, ok := exported.(string); ok {
		return &HookResult{Reply: str}, nil
	}

	// 对象 -> 检查 useAI 或其他字段
	if obj, ok := exported.(map[string]interface{}); ok {
		hookResult := &HookResult{}

		if useAI, exists := obj["useAI"]; exists {
			if b, ok := useAI.(bool); ok && b {
				hookResult.UseAI = true
				return hookResult, nil
			}
		}

		if reply, exists := obj["reply"]; exists {
			if str, ok := reply.(string); ok {
				hookResult.Reply = str
				return hookResult, nil
			}
		}

		if skip, exists := obj["skip"]; exists {
			if b, ok := skip.(bool); ok && b {
				hookResult.Skip = true
				return hookResult, nil
			}
		}

		// 未识别的对象，转为 JSON 作为回复
		jsonBytes, _ := json.Marshal(obj)
		hookResult.Reply = string(jsonBytes)
		return hookResult, nil
	}

	// 其他类型 -> 转字符串作为回复
	return &HookResult{Reply: result.String()}, nil
}

// IsLoaded 检查脚本是否已加载
func (s *JSHookService) IsLoaded() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loaded
}

// GetLastError 获取最后一次错误
func (s *JSHookService) GetLastError() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastError
}

// Reload 重新加载脚本
func (s *JSHookService) Reload() error {
	s.mu.Lock()
	s.loaded = false
	s.onMessage = nil
	s.vm = nil
	s.mu.Unlock()

	return s.Load()
}
