//go:build windows

package narrator

import (
	"strings"
	"testing"
	"time"
)

// TestScrollContactList 测试滚动通讯录列表
func TestScrollContactList(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	t.Log("测试向下滚动...")
	if err := ScrollContactList(ScrollDown, 5); err != nil {
		t.Fatalf("向下滚动失败: %v", err)
	}

	time.Sleep(1 * time.Second)

	t.Log("测试向上滚动...")
	if err := ScrollContactList(ScrollUp, 5); err != nil {
		t.Fatalf("向上滚动失败: %v", err)
	}

	t.Log("✓ 滚动测试成功")
}

// TestScrollToTopAndBottom 测试滚动到顶部和底部
func TestScrollToTopAndBottom(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	t.Log("滚动到顶部...")
	if err := ScrollToTop(); err != nil {
		t.Fatalf("滚动到顶部失败: %v", err)
	}

	time.Sleep(1 * time.Second)

	t.Log("滚动到底部...")
	if err := ScrollToBottom(); err != nil {
		t.Fatalf("滚动到底部失败: %v", err)
	}

	t.Log("✓ 滚动到顶部和底部测试成功")
}

// TestGetAllContactsWithScroll 测试通过滚动获取所有联系人
func TestGetAllContactsWithScroll(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	t.Log("开始获取所有联系人（通过滚动）...")
	t.Log("注意：这个过程可能需要较长时间，请耐心等待...")

	contacts, err := GetAllContactsWithScroll()
	if err != nil {
		t.Fatalf("获取所有联系人失败: %v", err)
	}

	t.Logf("✓ 成功获取所有联系人，共 %d 个", len(contacts))

	// 打印联系人列表（前20个）
	if len(contacts) > 0 {
		displayCount := len(contacts)
		if displayCount > 20 {
			displayCount = 20
		}

		t.Logf("\n=== 联系人列表 (显示前 %d 个，共 %d 个) ===", displayCount, len(contacts))
		for i := 0; i < displayCount; i++ {
			name := strings.TrimSpace(strings.Split(contacts[i].Name, "\n")[0])
			t.Logf("%d. %s (类型: %s, 类名: %s)",
				i+1, name, contacts[i].ControlType, contacts[i].ClassName)
		}

		if len(contacts) > 20 {
			t.Logf("... 还有 %d 个联系人未显示", len(contacts)-20)
		}
	}

	// 统计联系人类型
	typeCount := make(map[string]int)
	for _, contact := range contacts {
		typeCount[contact.ClassName]++
	}

	t.Log("\n=== 联系人类型统计 ===")
	for className, count := range typeCount {
		t.Logf("%s: %d 个", className, count)
	}
}
