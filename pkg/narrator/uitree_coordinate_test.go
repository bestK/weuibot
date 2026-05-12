//go:build windows

package narrator

import (
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// TestVerifyCoordinateSystem 验证坐标系统
func TestVerifyCoordinateSystem(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// 获取微信窗口句柄和位置
	hwnd, err := GetWeChatWindowHandle()
	if err != nil {
		t.Fatalf("获取微信窗口失败: %v", err)
	}

	// 获取微信窗口的屏幕位置
	user32 := windows.NewLazySystemDLL("user32.dll")
	procGetWindowRect := user32.NewProc("GetWindowRect")

	type RECT struct {
		Left   int32
		Top    int32
		Right  int32
		Bottom int32
	}

	var windowRect RECT
	ret, _, _ := procGetWindowRect.Call(
		uintptr(hwnd),
		uintptr(unsafe.Pointer(&windowRect)),
	)

	if ret == 0 {
		t.Fatal("获取窗口矩形失败")
	}

	t.Logf("微信窗口位置（屏幕坐标）:")
	t.Logf("  Left=%d, Top=%d, Right=%d, Bottom=%d",
		windowRect.Left, windowRect.Top, windowRect.Right, windowRect.Bottom)
	t.Logf("  宽度=%d, 高度=%d",
		windowRect.Right-windowRect.Left, windowRect.Bottom-windowRect.Top)

	// 获取会话列表
	sessions, err := GetWeChatSessionList()
	if err != nil {
		t.Fatalf("获取会话列表失败: %v", err)
	}

	if len(sessions) > 0 {
		t.Logf("\n第一个会话的位置（UI Automation 返回）:")
		t.Logf("  Left=%d, Top=%d, Right=%d, Bottom=%d",
			sessions[0].BoundingRect.Left,
			sessions[0].BoundingRect.Top,
			sessions[0].BoundingRect.Right,
			sessions[0].BoundingRect.Bottom)

		// 判断坐标系统
		if sessions[0].BoundingRect.Left >= windowRect.Left &&
			sessions[0].BoundingRect.Top >= windowRect.Top {
			t.Log("\n✓ 确认：UI Automation 返回的是屏幕绝对坐标")
		} else {
			t.Log("\n✗ 坐标系统异常")
		}
	}

	// 获取当前鼠标位置
	mouseX, mouseY, _ := GetMousePosition()
	t.Logf("\n当前鼠标位置（屏幕坐标）: (%d, %d)", mouseX, mouseY)

	// 测试移动鼠标到会话中心
	if len(sessions) > 0 {
		centerX := (sessions[0].BoundingRect.Left + sessions[0].BoundingRect.Right) / 2
		centerY := (sessions[0].BoundingRect.Top + sessions[0].BoundingRect.Bottom) / 2

		t.Logf("\n准备移动鼠标到第一个会话中心: (%d, %d)", centerX, centerY)

		if err := moveMouse(int(centerX), int(centerY)); err != nil {
			t.Fatalf("移动鼠标失败: %v", err)
		}

		time.Sleep(500 * time.Millisecond)

		// 验证鼠标是否移动到正确位置
		newX, newY, _ := GetMousePosition()
		t.Logf("移动后鼠标位置: (%d, %d)", newX, newY)

		if newX == centerX && newY == centerY {
			t.Log("✓ 鼠标成功移动到目标位置")
		} else {
			t.Logf("✗ 鼠标位置不匹配，期望 (%d, %d), 实际 (%d, %d)",
				centerX, centerY, newX, newY)
		}
	}
}
