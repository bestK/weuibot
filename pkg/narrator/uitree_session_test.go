//go:build windows

package narrator

import (
	"fmt"
	"testing"
)

// TestGetAllSessionsWithScroll 测试通过滚动获取所有会话
func TestGetAllSessionsWithScroll(t *testing.T) {
	sessions, err := GetAllSessionsWithScroll()
	if err != nil {
		t.Fatalf("获取所有会话失败: %v", err)
	}

	fmt.Printf("共获取到 %d 个会话:\n", len(sessions))
	for i, session := range sessions {
		fmt.Printf("%d. %s (类名: %s)\n", i+1, session.Name, session.ClassName)
	}
}

// TestScrollSessionList 测试滚动会话列表
func TestScrollSessionList(t *testing.T) {
	// 测试向下滚动
	t.Run("ScrollDown", func(t *testing.T) {
		err := ScrollSessionList(ScrollDown, 5)
		if err != nil {
			t.Errorf("向下滚动失败: %v", err)
		}
	})

	// 测试向上滚动
	t.Run("ScrollUp", func(t *testing.T) {
		err := ScrollSessionList(ScrollUp, 5)
		if err != nil {
			t.Errorf("向上滚动失败: %v", err)
		}
	})
}

// TestScrollSessionListToTop 测试滚动到顶部
func TestScrollSessionListToTop(t *testing.T) {
	err := ScrollSessionListToTop()
	if err != nil {
		t.Fatalf("滚动到顶部失败: %v", err)
	}
	fmt.Println("成功滚动到会话列表顶部")
}

// TestScrollSessionListToBottom 测试滚动到底部
func TestScrollSessionListToBottom(t *testing.T) {
	err := ScrollSessionListToBottom()
	if err != nil {
		t.Fatalf("滚动到底部失败: %v", err)
	}
	fmt.Println("成功滚动到会话列表底部")
}

// TestGetSessionsBeforeAndAfterScroll 测试滚动前后的会话列表变化
func TestGetSessionsBeforeAndAfterScroll(t *testing.T) {
	// 滚动到顶部
	if err := ScrollSessionListToTop(); err != nil {
		t.Fatalf("滚动到顶部失败: %v", err)
	}

	// 获取顶部会话
	topSessions, err := GetWeChatSessionList()
	if err != nil {
		t.Fatalf("获取顶部会话失败: %v", err)
	}

	fmt.Printf("顶部可见会话数: %d\n", len(topSessions))
	for i, session := range topSessions {
		if i < 5 { // 只显示前5个
			fmt.Printf("  %d. %s\n", i+1, session.Name)
		}
	}

	// 向下滚动
	if err := ScrollSessionList(ScrollDown, 10); err != nil {
		t.Fatalf("向下滚动失败: %v", err)
	}

	// 获取滚动后的会话
	bottomSessions, err := GetWeChatSessionList()
	if err != nil {
		t.Fatalf("获取滚动后会话失败: %v", err)
	}

	fmt.Printf("\n滚动后可见会话数: %d\n", len(bottomSessions))
	for i, session := range bottomSessions {
		if i < 5 { // 只显示前5个
			fmt.Printf("  %d. %s\n", i+1, session.Name)
		}
	}
}

// TestRefreshSessionList 测试刷新会话列表
func TestRefreshSessionList(t *testing.T) {
	err := RefreshSessionList()
	if err != nil {
		t.Fatalf("刷新会话列表失败: %v", err)
	}
	fmt.Println("成功刷新会话列表")
}
