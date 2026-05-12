//go:build windows

package narrator

import (
	"strings"
	"testing"
)

// TestGetWeChatContactList 测试获取微信通讯录列表
func TestGetWeChatContactList(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// // 先停止讲述人（如果正在运行）
	// if IsRunning() {
	// 	t.Log("停止已运行的讲述人...")
	// 	if err := Stop(); err != nil {
	// 		t.Logf("停止讲述人失败: %v", err)
	// 	}
	// 	time.Sleep(2 * time.Second)
	// }

	// // 解锁微信 UI
	// t.Log("解锁微信 UI...")
	// if err := UnlockWeChatUI(); err != nil {
	// 	t.Fatalf("解锁失败: %v", err)
	// }

	// 获取通讯录列表
	t.Log("获取通讯录列表...")
	contacts, err := GetWeChatContactList()
	if err != nil {
		t.Fatalf("获取通讯录列表失败: %v", err)
	}

	t.Logf("✓ 成功获取通讯录列表，共 %d 个联系人", len(contacts))

	// 打印通讯录列表
	if len(contacts) > 0 {
		t.Logf("\n=== 通讯录列表 (共 %d 个) ===", len(contacts))
		for i, contact := range contacts {
			// 清理联系人名称（去除多余空白）
			name := strings.TrimSpace(strings.Split(contact.Name, "\n")[0])
			t.Logf("%d. %s (类型: %s, 类名: %s)",
				i+1, name, contact.ControlType, contact.ClassName)
		}
	} else {
		t.Log("通讯录列表为空")
	}
}

// TestFindContactList 测试查找通讯录列表元素
func TestFindContactList(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// 获取 UI 树（失败时自动解锁重试）
	tree, err := GetWeChatUITreeWithRetry(&UITreeOptions{
		MaxDepth:      15,
		IncludeHidden: false,
	})
	if err != nil {
		t.Fatalf("获取 UI 树失败: %v", err)
	}

	// 查找通讯录列表
	t.Log("查找通讯录列表...")
	contactList := FindContactList(tree)
	if contactList == nil {
		t.Fatal("未找到通讯录列表")
	}

	t.Logf("✓ 找到通讯录列表: %s (类型: %s, 类名: %s)",
		contactList.Name, contactList.ControlType, contactList.ClassName)
	t.Logf("  AutomationId: %s", contactList.AutomationId)
	t.Logf("  子元素数: %d", len(contactList.Children))

	// 验证通讯录列表属性
	if contactList.ControlType != "List" {
		t.Errorf("通讯录列表类型错误: 期望 List, 实际 %s", contactList.ControlType)
	}

	if contactList.ClassName != "mmui::StickyHeaderRecyclerListView" {
		t.Errorf("通讯录列表类名错误: 期望 mmui::StickyHeaderRecyclerListView, 实际 %s",
			contactList.ClassName)
	}

	// AutomationId 可能为空，不强制要求
	if contactList.AutomationId != "" {
		t.Logf("  AutomationId: %s", contactList.AutomationId)
	}
}

// TestFindContactByName 测试按名称查找联系人
func TestFindContactByName(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// 获取通讯录（失败时自动解锁重试）
	contacts, err := GetWeChatContactList()
	if err != nil {
		t.Fatalf("获取通讯录列表失败: %v", err)
	}

	// 测试查找特定联系人（根据你的通讯录实际情况修改）
	searchNames := []string{"白羽彤", "Boni", "BOSS王", "Carson"}

	for _, name := range searchNames {
		t.Logf("查找联系人: %s", name)
		found := false

		for _, contact := range contacts {
			if strings.Contains(contact.Name, name) {
				t.Logf("✓ 找到联系人: %s",
					strings.TrimSpace(strings.Split(contact.Name, "\n")[0]))
				found = true
				break
			}
		}

		if !found {
			t.Logf("未找到联系人: %s", name)
		}
	}
}

// TestFindElementByAutomationId 测试通过 AutomationId 查找元素
func TestFindElementByAutomationId(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// 获取 UI 树（失败时自动解锁重试）
	tree, err := GetWeChatUITreeWithRetry(&UITreeOptions{
		MaxDepth:      15,
		IncludeHidden: false,
	})
	if err != nil {
		t.Fatalf("获取 UI 树失败: %v", err)
	}

	// 测试查找通讯录列表（使用 FindContactList）
	t.Log("查找通讯录列表...")
	element := FindContactList(tree)
	if element == nil {
		t.Fatal("未找到通讯录列表")
	}

	t.Logf("✓ 找到元素: %s (类型: %s, 类名: %s)",
		element.Name, element.ControlType, element.ClassName)
	if element.AutomationId != "" {
		t.Logf("  AutomationId: %s", element.AutomationId)
	}

	// 打印当前显示的联系人
	t.Logf("  当前显示联系人数: %d", len(element.Children))
	if len(element.Children) > 0 {
		t.Log("  前 5 个联系人:")
		for i := 0; i < len(element.Children) && i < 5; i++ {
			name := strings.TrimSpace(strings.Split(element.Children[i].Name, "\n")[0])
			t.Logf("    %d. %s", i+1, name)
		}
	}
}
