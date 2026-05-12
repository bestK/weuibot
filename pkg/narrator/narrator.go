//go:build windows

package narrator

import (
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	narratorExe     = "Narrator.exe"
	wechatExe       = "Weixin.exe"
	narratorTimeout = 10 * time.Second
)

var (
	kernel32           = windows.NewLazySystemDLL("kernel32.dll")
	procOpenProcess    = kernel32.NewProc("OpenProcess")
	procTerminateProcess = kernel32.NewProc("TerminateProcess")
)

// Start 启动 Windows 讲述人
func Start() error {
	if IsRunning() {
		return fmt.Errorf("讲述人已在运行")
	}

	// 使用 Windows API 启动讲述人
	cmd := exec.Command("cmd", "/c", "start", narratorExe)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动讲述人失败: %w", err)
	}

	// 等待讲述人启动
	timeout := time.After(narratorTimeout)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			return fmt.Errorf("启动讲述人超时")
		case <-ticker.C:
			if IsRunning() {
				return nil
			}
		}
	}
}

// Stop 停止 Windows 讲述人
func Stop() error {
	if !IsRunning() {
		return nil
	}

	// 方法1: 使用 taskkill 命令
	cmd := exec.Command("taskkill", "/F", "/IM", narratorExe)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000,
	}

	if err := cmd.Run(); err != nil {
		// 方法2: 尝试使用 Windows API 终止进程
		pid := GetNarratorPID()
		if pid > 0 {
			return terminateProcess(pid)
		}
		return fmt.Errorf("停止讲述人失败: %w", err)
	}

	// 等待讲述人停止
	timeout := time.After(5 * time.Second)
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			return fmt.Errorf("停止讲述人超时")
		case <-ticker.C:
			if !IsRunning() {
				return nil
			}
		}
	}
}

// IsRunning 检查讲述人是否正在运行
func IsRunning() bool {
	return GetNarratorPID() > 0
}

// IsWeChatRunning 检查微信是否正在运行
func IsWeChatRunning() bool {
	return getProcessPID(wechatExe) > 0
}

// GetNarratorPID 获取讲述人进程 ID
func GetNarratorPID() uint32 {
	return getProcessPID(narratorExe)
}

// UnlockWeChatUI 解锁微信 UI 控件
// 通过启动讲述人触发 UI Automation，然后停止讲述人
func UnlockWeChatUI() error {
	if !IsWeChatRunning() {
		return fmt.Errorf("微信未运行")
	}

	// 1. 启动讲述人
	if err := Start(); err != nil {
		return fmt.Errorf("启动讲述人失败: %w", err)
	}

	// 2. 等待 UI Automation 生效（5秒足够）
	time.Sleep(5 * time.Second)

	// 3. 停止讲述人
	if err := Stop(); err != nil {
		return fmt.Errorf("停止讲述人失败: %w", err)
	}

	return nil
}

// UnlockWeChatUIWithRetry 带重试的解锁微信 UI
func UnlockWeChatUIWithRetry(maxRetries int, retryDelay time.Duration) error {
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		if i > 0 {
			time.Sleep(retryDelay)
		}

		if err := UnlockWeChatUI(); err != nil {
			lastErr = err
			continue
		}

		return nil
	}

	return fmt.Errorf("解锁失败，已重试 %d 次: %w", maxRetries, lastErr)
}

// getProcessPID 获取指定进程的 PID
func getProcessPID(processName string) uint32 {
	cmd := exec.Command("tasklist", "/FI", fmt.Sprintf("IMAGENAME eq %s", processName), "/FO", "CSV", "/NH")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000,
	}

	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	// 解析输出: "Narrator.exe","1234","Console","1","12,345 K"
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, processName) {
			fields := strings.Split(line, ",")
			if len(fields) >= 2 {
				pidStr := strings.Trim(fields[1], "\" ")
				var pid uint32
				fmt.Sscanf(pidStr, "%d", &pid)
				return pid
			}
		}
	}

	return 0
}

// terminateProcess 使用 Windows API 终止进程
func terminateProcess(pid uint32) error {
	const PROCESS_TERMINATE = 0x0001

	handle, _, err := procOpenProcess.Call(
		uintptr(PROCESS_TERMINATE),
		uintptr(0),
		uintptr(pid),
	)

	if handle == 0 {
		return fmt.Errorf("打开进程失败: %w", err)
	}
	defer windows.CloseHandle(windows.Handle(handle))

	ret, _, err := procTerminateProcess.Call(
		handle,
		uintptr(0),
	)

	if ret == 0 {
		return fmt.Errorf("终止进程失败: %w", err)
	}

	return nil
}

// GetWeChatWindowHandle 获取微信主窗口句柄（可选功能）
func GetWeChatWindowHandle() (windows.HWND, error) {
	user32 := windows.NewLazySystemDLL("user32.dll")
	procFindWindow := user32.NewProc("FindWindowW")

	// 查找微信窗口类名
	className, _ := windows.UTF16PtrFromString("WeChatMainWndForPC")
	hwnd, _, _ := procFindWindow.Call(
		uintptr(unsafe.Pointer(className)),
		0,
	)

	if hwnd == 0 {
		// 尝试通过窗口标题查找
		title, _ := windows.UTF16PtrFromString("微信")
		hwnd, _, _ = procFindWindow.Call(
			0,
			uintptr(unsafe.Pointer(title)),
		)
	}

	if hwnd == 0 {
		return 0, fmt.Errorf("未找到微信窗口")
	}

	return windows.HWND(hwnd), nil
}

// FocusWeChatWindow 将微信窗口置于前台（可选功能）
func FocusWeChatWindow() error {
	hwnd, err := GetWeChatWindowHandle()
	if err != nil {
		return err
	}

	user32 := windows.NewLazySystemDLL("user32.dll")
	procSetForegroundWindow := user32.NewProc("SetForegroundWindow")
	procShowWindow := user32.NewProc("ShowWindow")

	const SW_RESTORE = 9

	// 恢复窗口（如果最小化）
	procShowWindow.Call(uintptr(hwnd), SW_RESTORE)

	// 置于前台
	ret, _, _ := procSetForegroundWindow.Call(uintptr(hwnd))
	if ret == 0 {
		return fmt.Errorf("无法将微信窗口置于前台")
	}

	return nil
}

// AutoUnlockOnWeChatStart 自动检测微信启动并解锁（后台监控）
func AutoUnlockOnWeChatStart(stopChan <-chan struct{}) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	wasRunning := IsWeChatRunning()

	for {
		select {
		case <-stopChan:
			return
		case <-ticker.C:
			isRunning := IsWeChatRunning()

			// 检测到微信从未运行变为运行
			if !wasRunning && isRunning {
				// 等待微信完全启动
				time.Sleep(3 * time.Second)

				// 尝试解锁
				if err := UnlockWeChatUI(); err != nil {
					// 静默失败，不影响主流程
					_ = err
				}
			}

			wasRunning = isRunning
		}
	}
}

// GetUIAutomationStatus 检查 UI Automation 是否已激活（实验性）
func GetUIAutomationStatus() (bool, error) {
	// 这是一个占位函数，实际检测需要通过 COM 接口
	// 可以通过检查注册表或尝试访问 UI Automation 元素来判断
	return false, fmt.Errorf("未实现")
}
