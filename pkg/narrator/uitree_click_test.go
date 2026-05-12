//go:build windows

package narrator

import (
	"strings"
	"testing"
	"time"
)

// TestClickSessionByName 测试点击会话
func TestClickSessionByName(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// 测试点击名为 "momo" 的会话
	sessionName := "南方。"
	t.Logf("尝试点击会话: %s", sessionName)

	// 先获取会话列表查看详情
	sessions, err := GetWeChatSessionList()
	if err != nil {
		t.Fatalf("获取会话列表失败: %v", err)
	}

	t.Logf("当前会话列表 (共 %d 个):", len(sessions))
	for i, session := range sessions {
		name := strings.TrimSpace(strings.Split(session.Name, "\n")[0])
		t.Logf("  %d. %s - 位置: (%d,%d)-(%d,%d)",
			i+1, name,
			session.BoundingRect.Left, session.BoundingRect.Top,
			session.BoundingRect.Right, session.BoundingRect.Bottom)
	}

	// 查找目标会话
	var targetSession *UIElement
	for _, session := range sessions {
		if containsIgnoreCase(session.Name, sessionName) {
			targetSession = session
			break
		}
	}

	if targetSession == nil {
		t.Fatalf("未找到会话: %s", sessionName)
	}

	t.Logf("找到目标会话: %s", targetSession.Name)
	t.Logf("  边界: Left=%d, Top=%d, Right=%d, Bottom=%d",
		targetSession.BoundingRect.Left,
		targetSession.BoundingRect.Top,
		targetSession.BoundingRect.Right,
		targetSession.BoundingRect.Bottom)

	centerX := (targetSession.BoundingRect.Left + targetSession.BoundingRect.Right) / 2
	centerY := (targetSession.BoundingRect.Top + targetSession.BoundingRect.Bottom) / 2
	t.Logf("  计算的中心点: (%d, %d)", centerX, centerY)

	// 获取点击前的鼠标位置
	beforeX, beforeY, _ := GetMousePosition()
	t.Logf("点击前鼠标位置: (%d, %d)", beforeX, beforeY)

	// 强制使用鼠标点击（测试用）
	t.Log("使用鼠标模拟点击...")
	if err := ClickElementByMouse(targetSession); err != nil {
		t.Fatalf("鼠标点击失败: %v", err)
	}

	// 获取点击后的鼠标位置
	afterX, afterY, _ := GetMousePosition()
	t.Logf("点击后鼠标位置: (%d, %d)", afterX, afterY)

	// 验证鼠标是否移动到了正确位置
	if afterX == centerX && afterY == centerY {
		t.Logf("✓ 鼠标成功移动到目标位置")
	} else {
		t.Logf("✗ 鼠标位置不匹配，期望 (%d, %d), 实际 (%d, %d)",
			centerX, centerY, afterX, afterY)
	}

	t.Logf("✓ 成功点击会话: %s", sessionName)
	time.Sleep(2 * time.Second) // 等待界面响应
}

// TestClickContactByName 测试点击联系人
func TestClickContactByName(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// 测试点击联系人
	contactName := "白羽彤"
	t.Logf("尝试点击联系人: %s", contactName)

	if err := ClickContactByName(contactName); err != nil {
		t.Logf("直接点击失败，尝试滚动查找: %v", err)

		// 尝试通过滚动查找
		if err := ClickContactByNameWithScroll(contactName); err != nil {
			t.Fatalf("滚动查找点击失败: %v", err)
		}
	}

	t.Logf("✓ 成功点击联系人: %s", contactName)
	time.Sleep(1 * time.Second)
}

// TestGetWeChatSessionList 测试获取会话列表
func TestGetWeChatSessionList(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	t.Log("获取会话列表...")
	sessions, err := GetWeChatSessionList()
	if err != nil {
		t.Fatalf("获取会话列表失败: %v", err)
	}

	t.Logf("✓ 成功获取会话列表，共 %d 个会话", len(sessions))

	// 打印会话列表
	if len(sessions) > 0 {
		t.Logf("\n=== 会话列表 (共 %d 个) ===", len(sessions))
		for i, session := range sessions {
			name := strings.TrimSpace(strings.Split(session.Name, "\n")[0])
			t.Logf("%d. %s (类型: %s, 类名: %s)",
				i+1, name, session.ControlType, session.ClassName)
		}
	} else {
		t.Log("会话列表为空")
	}
}

// TestFindSessionByName 测试查找会话
func TestFindSessionByName(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	sessions, err := GetWeChatSessionList()
	if err != nil {
		t.Fatalf("获取会话列表失败: %v", err)
	}

	// 测试查找特定会话
	searchNames := []string{"momo", "文件传输助手", "微信"}

	for _, name := range searchNames {
		t.Logf("查找会话: %s", name)
		found := false

		for _, session := range sessions {
			if containsIgnoreCase(session.Name, name) {
				t.Logf("✓ 找到会话: %s",
					strings.TrimSpace(strings.Split(session.Name, "\n")[0]))
				found = true
				break
			}
		}

		if !found {
			t.Logf("未找到会话: %s", name)
		}
	}
}

// TestDoubleClickSession 测试双击会话
func TestDoubleClickSession(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	sessions, err := GetWeChatSessionList()
	if err != nil {
		t.Fatalf("获取会话列表失败: %v", err)
	}

	if len(sessions) == 0 {
		t.Skip("没有可用的会话")
	}

	// 双击第一个会话
	t.Logf("双击会话: %s", sessions[0].Name)
	if err := DoubleClickElement(sessions[0]); err != nil {
		t.Fatalf("双击失败: %v", err)
	}

	t.Log("✓ 双击成功")
	time.Sleep(1 * time.Second)
}

// TestGetMousePosition 测试获取鼠标位置
func TestGetMousePosition(t *testing.T) {
	x, y, err := GetMousePosition()
	if err != nil {
		t.Fatalf("获取鼠标位置失败: %v", err)
	}

	t.Logf("✓ 当前鼠标位置: (%d, %d)", x, y)
}

// TestClickElement 测试点击元素
func TestClickElement(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// 获取会话列表
	sessions, err := GetWeChatSessionList()
	if err != nil {
		t.Fatalf("获取会话列表失败: %v", err)
	}

	if len(sessions) == 0 {
		t.Skip("没有可用的会话")
	}

	// 点击第一个会话
	t.Logf("点击会话: %s", sessions[0].Name)
	if err := ClickElement(sessions[0]); err != nil {
		t.Fatalf("点击失败: %v", err)
	}

	t.Log("✓ 点击成功")
	time.Sleep(1 * time.Second)
}
