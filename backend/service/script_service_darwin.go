//go:build darwin

package service

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/bestk/weuibot/pkg/logger"
)

// ScriptService macOS 实现 — 使用 AppleScript/osascript 替代 AutoHotkey
type ScriptService struct {
	ctx     context.Context
	started bool
}

type AhkResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Code    int32       `json:"code"`
}

func NewScriptService(embedScripts ...interface{}) *ScriptService {
	return &ScriptService{}
}

func (s *ScriptService) Startup(ctx context.Context) error {
	s.ctx = ctx
	s.started = true
	logger.Info().Msg("macOS 脚本服务已启动（使用 osascript）")
	return nil
}

func (s *ScriptService) Shutdown() error {
	s.started = false
	logger.Info().Msg("macOS 脚本服务已关闭")
	return nil
}

func (s *ScriptService) CallFuncSync(scriptName string, args []interface{}) (*AhkResponse, error) {
	switch scriptName {
	case "SendMessageOnly":
		if len(args) < 1 {
			return nil, fmt.Errorf("SendMessageOnly 需要 1 个参数")
		}
		content := fmt.Sprintf("%v", args[0])
		return s.sendMessage(content)
	case "SendFileOnly":
		if len(args) < 1 {
			return nil, fmt.Errorf("SendFileOnly 需要 1 个参数")
		}
		filePath := fmt.Sprintf("%v", args[0])
		return s.sendFile(filePath)
	case "_ClearHandleCache":
		return &AhkResponse{Code: 200, Message: "ok"}, nil
	default:
		return nil, fmt.Errorf("macOS: 不支持的脚本函数 %s", scriptName)
	}
}

func (s *ScriptService) ExecuteScript(command string) (string, error) {
	return "", fmt.Errorf("macOS: ExecuteScript 不支持直接 AHK 脚本")
}

func (s *ScriptService) ExecuteScriptFile(scriptPath string) error {
	return fmt.Errorf("macOS: ExecuteScriptFile 不支持 AHK 脚本文件")
}

func (s *ScriptService) GetCacheInfo() (map[string]interface{}, error) {
	return map[string]interface{}{
		"totalItems": 0,
		"lastUpdate": nil,
	}, nil
}

func (s *ScriptService) ClearHandleCache() (*AhkResponse, error) {
	return &AhkResponse{Code: 200, Message: "ok"}, nil
}

// sendMessage 通过模拟键盘输入发送文本消息
func (s *ScriptService) sendMessage(content string) (*AhkResponse, error) {
	// 使用 AppleScript 设置剪贴板并粘贴
	script := fmt.Sprintf(`
		set the clipboard to "%s"
		delay 0.1
		tell application "System Events"
			keystroke "v" using command down
			delay 0.1
			key code 36
		end tell
	`, escapeAppleScript(content))

	if err := runAppleScript(script); err != nil {
		return nil, fmt.Errorf("发送消息失败: %w", err)
	}

	return &AhkResponse{Code: 200, Message: "ok"}, nil
}

// sendFile 通过拖拽或剪贴板发送文件
func (s *ScriptService) sendFile(filePath string) (*AhkResponse, error) {
	// 使用 AppleScript 通过 Finder 复制文件到剪贴板，然后粘贴
	script := fmt.Sprintf(`
		tell application "Finder"
			set theFile to POSIX file "%s" as alias
			set the clipboard to theFile
		end tell
		delay 0.3
		tell application "System Events"
			keystroke "v" using command down
			delay 0.5
			key code 36
		end tell
	`, filePath)

	if err := runAppleScript(script); err != nil {
		return nil, fmt.Errorf("发送文件失败: %w", err)
	}

	return &AhkResponse{Code: 200, Message: "ok"}, nil
}

// runAppleScript 执行 AppleScript
func runAppleScript(script string) error {
	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("osascript 执行失败: %w, output: %s", err, string(output))
	}
	return nil
}

// escapeAppleScript 转义 AppleScript 字符串中的特殊字符
func escapeAppleScript(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	s = strings.ReplaceAll(s, "\t", "\\t")
	return s
}