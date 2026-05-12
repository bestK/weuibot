//go:build windows

package narrator

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ClickElement 点击 UI 元素
func ClickElement(element *UIElement) error {
	if element == nil {
		return fmt.Errorf("元素为空")
	}

	// 方法1: 尝试使用 UI Automation Invoke Pattern（更可靠）
	// if err := InvokeElementByUIAutomation(element); err == nil {
	// 	return nil
	// }

	// 方法2: 使用鼠标模拟点击（备用方案）
	// 注意：这里使用的是传入的 element 的边界信息
	// 如果需要最新位置，应该在调用前重新获取元素
	return ClickElementByMouse(element)
}

// ClickElementWithRefresh 点击 UI 元素（自动刷新位置信息）
func ClickElementWithRefresh(element *UIElement) error {
	if element == nil {
		return fmt.Errorf("元素为空")
	}

	// 重新获取元素的最新位置信息
	refreshedElement, err := RefreshElementPosition(element)
	if err != nil {
		// 如果刷新失败，使用原始元素信息
		return ClickElement(element)
	}

	return ClickElement(refreshedElement)
}

// RefreshElementPosition 刷新元素的位置信息
func RefreshElementPosition(element *UIElement) (*UIElement, error) {
	// 创建 UI Automation 实例
	ua, err := NewUIAutomationNative()
	if err != nil {
		return nil, fmt.Errorf("创建 UI Automation 实例失败: %w", err)
	}
	defer ua.Close()

	// 获取微信窗口句柄
	hwnd, err := GetWeChatWindowHandle()
	if err != nil {
		return nil, fmt.Errorf("获取微信窗口失败: %w", err)
	}

	// 从窗口句柄获取根元素
	rootElement, err := ua.ElementFromHandle(hwnd)
	if err != nil {
		return nil, fmt.Errorf("获取根元素失败: %w", err)
	}
	defer ua.ReleaseElement(rootElement)

	// 查找目标元素
	targetElement, err := findElementInTree(ua, rootElement, element)
	if err != nil {
		return nil, fmt.Errorf("查找目标元素失败: %w", err)
	}
	defer ua.ReleaseElement(targetElement)

	// 获取最新的位置信息
	refreshed := &UIElement{
		Name:         ua.GetElementName(targetElement),
		ClassName:    ua.GetElementClassName(targetElement),
		ControlType:  GetControlTypeName(int(ua.GetElementControlType(targetElement))),
		AutomationId: ua.GetElementAutomationId(targetElement),
		BoundingRect: ua.GetElementBoundingRect(targetElement),
		IsEnabled:    ua.GetElementIsEnabled(targetElement),
		IsOffscreen:  ua.GetElementIsOffscreen(targetElement),
	}

	return refreshed, nil
}

// InvokeElementByUIAutomation 通过 UI Automation Invoke Pattern 点击元素
func InvokeElementByUIAutomation(element *UIElement) error {
	// 创建 UI Automation 实例
	ua, err := NewUIAutomationNative()
	if err != nil {
		return fmt.Errorf("创建 UI Automation 实例失败: %w", err)
	}
	defer ua.Close()

	// 获取微信窗口句柄
	hwnd, err := GetWeChatWindowHandle()
	if err != nil {
		return fmt.Errorf("获取微信窗口失败: %w", err)
	}

	// 从窗口句柄获取根元素
	rootElement, err := ua.ElementFromHandle(hwnd)
	if err != nil {
		return fmt.Errorf("获取根元素失败: %w", err)
	}
	defer ua.ReleaseElement(rootElement)

	// 查找目标元素（通过名称和类名匹配）
	targetElement, err := findElementInTree(ua, rootElement, element)
	if err != nil {
		return fmt.Errorf("查找目标元素失败: %w", err)
	}
	defer ua.ReleaseElement(targetElement)

	// 调用 Invoke 方法
	if err := ua.InvokeElement(targetElement); err != nil {
		return fmt.Errorf("Invoke 调用失败: %w", err)
	}

	return nil
}

// findElementInTree 在 UI 树中查找匹配的元素
func findElementInTree(ua *UIAutomationNative, root *IUIAutomationElement, target *UIElement) (*IUIAutomationElement, error) {
	// 获取遍历器
	walker, err := ua.GetRawViewWalker()
	if err != nil {
		return nil, err
	}
	defer ua.ReleaseWalker(walker)

	// 递归查找
	return findElementRecursive(ua, walker, root, target, 0, 15)
}

// findElementRecursive 递归查找元素
func findElementRecursive(ua *UIAutomationNative, walker *IUIAutomationTreeWalker, current *IUIAutomationElement, target *UIElement, depth int, maxDepth int) (*IUIAutomationElement, error) {
	if depth >= maxDepth {
		return nil, fmt.Errorf("达到最大深度")
	}

	// 检查当前元素是否匹配
	name := ua.GetElementName(current)
	className := ua.GetElementClassName(current)

	if name == target.Name && className == target.ClassName {
		// 找到匹配的元素，增加引用计数
		syscall.Syscall(
			(*IUnknown)(unsafe.Pointer(current)).vtbl.AddRef,
			1,
			uintptr(unsafe.Pointer(current)),
			0,
			0,
		)
		return current, nil
	}

	// 遍历子元素
	child, err := ua.GetFirstChild(walker, current)
	if err != nil || child == nil {
		return nil, fmt.Errorf("未找到元素")
	}

	currentChild := child
	for currentChild != nil {
		// 递归查找
		if found, err := findElementRecursive(ua, walker, currentChild, target, depth+1, maxDepth); err == nil {
			ua.ReleaseElement(currentChild)
			return found, nil
		}

		// 获取下一个兄弟
		nextSibling, err := ua.GetNextSibling(walker, currentChild)
		ua.ReleaseElement(currentChild)

		if err != nil || nextSibling == nil {
			break
		}

		currentChild = nextSibling
	}

	return nil, fmt.Errorf("未找到元素")
}

// ClickElementByMouse 通过鼠标模拟点击元素（备用方案）
func ClickElementByMouse(element *UIElement) error {
	if element == nil {
		return fmt.Errorf("元素为空")
	}

	// 获取元素的边界矩形
	rect := element.BoundingRect

	// 计算元素中心点
	centerX := (rect.Left + rect.Right) / 2
	centerY := (rect.Top + rect.Bottom) / 2

	// 将微信窗口置于前台
	if err := FocusWeChatWindow(); err != nil {
		return fmt.Errorf("激活微信窗口失败: %w", err)
	}

	time.Sleep(200 * time.Millisecond)

	// 移动鼠标到元素中心
	if err := moveMouse(int(centerX), int(centerY)); err != nil {
		return fmt.Errorf("移动鼠标失败: %w", err)
	}

	time.Sleep(100 * time.Millisecond)

	// 执行鼠标左键点击
	if err := mouseClick(); err != nil {
		return fmt.Errorf("点击失败: %w", err)
	}

	return nil
}

// ClickSessionByName 点击指定名称的会话
func ClickSessionByName(sessionName string) error {
	// 先点击会话列表区域刷新
	if err := RefreshSessionList(); err != nil {
		return fmt.Errorf("刷新会话列表失败: %w", err)
	}

	time.Sleep(300 * time.Millisecond)

	// 实时获取最新的会话列表（失败时自动解锁重试）
	sessions, err := GetWeChatSessionList()
	if err != nil {
		return fmt.Errorf("获取会话列表失败: %w", err)
	}

	// 查找匹配的会话
	for _, session := range sessions {
		if containsIgnoreCase(session.Name, sessionName) {
			return ClickElement(session)
		}
	}

	return fmt.Errorf("未找到会话: %s", sessionName)
}

// RefreshSessionList 刷新会话列表（通过点击会话列表区域）
func RefreshSessionList() error {
	// 获取 UI 树
	tree, err := GetWeChatUITreeWithRetry(&UITreeOptions{
		MaxDepth:      15,
		IncludeHidden: false,
	})
	if err != nil {
		return fmt.Errorf("获取 UI 树失败: %w", err)
	}

	// 查找会话列表
	sessionList := findSessionList(tree)
	if sessionList == nil {
		return fmt.Errorf("未找到会话列表")
	}

	// 点击会话列表区域（触发刷新）
	return ClickElement(sessionList)
}

// ClickContactByName 点击指定名称的联系人
func ClickContactByName(contactName string) error {
	// 实时获取最新的通讯录列表（失败时自动解锁重试）
	contacts, err := GetWeChatContactList()
	if err != nil {
		return fmt.Errorf("获取通讯录列表失败: %w", err)
	}

	// 查找匹配的联系人
	for _, contact := range contacts {
		if containsIgnoreCase(contact.Name, contactName) {
			return ClickElement(contact)
		}
	}

	return fmt.Errorf("未找到联系人: %s", contactName)
}

// ClickContactByNameWithScroll 通过滚动查找并点击联系人
func ClickContactByNameWithScroll(contactName string) error {
	// 先滚动到顶部
	if err := ScrollToTop(); err != nil {
		return fmt.Errorf("滚动到顶部失败: %w", err)
	}

	time.Sleep(500 * time.Millisecond)

	maxScrollRounds := 20 // 最多滚动20次
	for i := 0; i < maxScrollRounds; i++ {
		// 获取当前可见的联系人
		contacts, err := GetWeChatContactList()
		if err != nil {
			return fmt.Errorf("获取通讯录列表失败: %w", err)
		}

		// 查找匹配的联系人
		for _, contact := range contacts {
			if containsIgnoreCase(contact.Name, contactName) {
				return ClickElement(contact)
			}
		}

		// 向下滚动继续查找
		if err := ScrollContactList(ScrollDown, 3); err != nil {
			return fmt.Errorf("滚动失败: %w", err)
		}

		time.Sleep(300 * time.Millisecond)
	}

	return fmt.Errorf("未找到联系人: %s", contactName)
}

// mouseClick 执行鼠标左键点击
func mouseClick() error {
	user32 := windows.NewLazySystemDLL("user32.dll")
	procMouseEvent := user32.NewProc("mouse_event")

	const (
		MOUSEEVENTF_LEFTDOWN = 0x0002
		MOUSEEVENTF_LEFTUP   = 0x0004
	)

	// 按下左键
	procMouseEvent.Call(
		MOUSEEVENTF_LEFTDOWN,
		0,
		0,
		0,
		0,
	)

	time.Sleep(50 * time.Millisecond)

	// 释放左键
	procMouseEvent.Call(
		MOUSEEVENTF_LEFTUP,
		0,
		0,
		0,
		0,
	)

	return nil
}

// containsIgnoreCase 不区分大小写的字符串包含检查
func containsIgnoreCase(s, substr string) bool {
	s = toLower(s)
	substr = toLower(substr)
	return contains(s, substr)
}

// toLower 转换为小写（简单实现）
func toLower(s string) string {
	result := make([]rune, 0, len(s))
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			r = r + ('a' - 'A')
		}
		result = append(result, r)
	}
	return string(result)
}

// contains 检查字符串是否包含子串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && indexOf(s, substr) >= 0
}

// indexOf 查找子串位置
func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// GetWeChatSessionList 获取微信会话列表
func GetWeChatSessionList() ([]*UIElement, error) {
	// 获取 UI 树（失败时自动解锁重试）
	tree, err := GetWeChatUITreeWithRetry(&UITreeOptions{
		MaxDepth:      15,
		IncludeHidden: false,
	})
	if err != nil {
		return nil, fmt.Errorf("获取 UI 树失败: %w", err)
	}

	// 查找会话列表
	sessionList := findSessionList(tree)
	if sessionList == nil {
		return nil, fmt.Errorf("未找到会话列表")
	}

	// 返回会话列表的子元素（会话项）
	return sessionList.Children, nil
}

// GetAllSessionsWithScroll 通过滚动获取所有会话
// 使用 Home 键跳到顶部，然后反复按 DOWN 键逐条曝光并采集
func GetAllSessionsWithScroll() ([]*UIElement, error) {
	// 激活微信窗口
	if err := FocusWeChatWindow(); err != nil {
		return nil, fmt.Errorf("激活微信窗口失败: %w", err)
	}

	time.Sleep(200 * time.Millisecond)

	// 获取会话列表元素并点击确保焦点
	tree, err := GetWeChatUITreeWithRetry(&UITreeOptions{
		MaxDepth:      15,
		IncludeHidden: false,
	})
	if err != nil {
		return nil, fmt.Errorf("获取 UI 树失败: %w", err)
	}

	sessionList := findSessionList(tree)
	if sessionList == nil {
		return nil, fmt.Errorf("未找到会话列表")
	}

	// 点击会话列表确保焦点
	if err := ClickElement(sessionList); err != nil {
		return nil, fmt.Errorf("点击会话列表失败: %w", err)
	}

	time.Sleep(200 * time.Millisecond)

	// 按 Home 键跳到顶部
	if err := sendKey(windows.VK_HOME); err != nil {
		return nil, fmt.Errorf("发送 Home 键失败: %w", err)
	}

	time.Sleep(300 * time.Millisecond)

	allSessions := make([]*UIElement, 0)
	seenNames := make(map[string]bool)
	duplicateStreak := 0
	maxDuplicates := 5 // 连续5次没有新会话就停止

	for {
		// 获取当前可见的会话
		sessions, err := GetWeChatSessionList()
		if err != nil {
			return nil, fmt.Errorf("获取会话列表失败: %w", err)
		}

		// 记录新会话
		newFound := false
		for _, session := range sessions {
			// 使用名称+类名作为唯一标识
			key := session.Name + "|" + session.ClassName
			if !seenNames[key] {
				seenNames[key] = true
				allSessions = append(allSessions, session)
				newFound = true
			}
		}

		// 如果没有发现新会话
		if !newFound {
			duplicateStreak++
			if duplicateStreak >= maxDuplicates {
				break // 连续多次没有新会话，认为已到底部
			}
		} else {
			duplicateStreak = 0
		}

		// 按 DOWN 键让列表滚动一格，曝光新条目
		if err := sendKey(windows.VK_DOWN); err != nil {
			return nil, fmt.Errorf("发送 Down 键失败: %w", err)
		}

		time.Sleep(50 * time.Millisecond) // 等待UI刷新
	}

	return allSessions, nil
}

// sendKey 发送键盘按键
func sendKey(vkCode uint16) error {
	user32 := windows.NewLazySystemDLL("user32.dll")
	procKeybd_event := user32.NewProc("keybd_event")

	// 按下键
	procKeybd_event.Call(
		uintptr(vkCode),
		0,
		0,
		0,
	)

	time.Sleep(50 * time.Millisecond)

	// 释放键
	const KEYEVENTF_KEYUP = 0x0002
	procKeybd_event.Call(
		uintptr(vkCode),
		0,
		KEYEVENTF_KEYUP,
		0,
	)

	return nil
}

// ScrollSessionList 滚动会话列表
func ScrollSessionList(direction ScrollDirection, scrollCount int) error {
	// 将微信窗口置于前台
	if err := FocusWeChatWindow(); err != nil {
		return fmt.Errorf("激活微信窗口失败: %w", err)
	}

	time.Sleep(200 * time.Millisecond)

	// 获取会话列表元素
	tree, err := GetWeChatUITreeWithRetry(&UITreeOptions{
		MaxDepth:      15,
		IncludeHidden: false,
	})
	if err != nil {
		return fmt.Errorf("获取 UI 树失败: %w", err)
	}

	sessionList := findSessionList(tree)
	if sessionList == nil {
		return fmt.Errorf("未找到会话列表")
	}

	// 计算滚动区域中心点
	rect := sessionList.BoundingRect
	centerX := (rect.Left + rect.Right) / 2
	centerY := (rect.Top + rect.Bottom) / 2

	// 移动鼠标到会话列表中心
	if err := moveMouse(int(centerX), int(centerY)); err != nil {
		return fmt.Errorf("移动鼠标失败: %w", err)
	}

	time.Sleep(100 * time.Millisecond)

	// 执行滚动
	wheelDelta := 120 // 标准滚轮增量
	if direction == ScrollDown {
		wheelDelta = -120
	}

	for i := 0; i < scrollCount; i++ {
		if err := mouseWheel(wheelDelta); err != nil {
			return fmt.Errorf("滚动失败: %w", err)
		}
		time.Sleep(100 * time.Millisecond)
	}

	return nil
}

// ScrollSessionListToTop 滚动到会话列表顶部
func ScrollSessionListToTop() error {
	return ScrollSessionList(ScrollUp, 50)
}

// ScrollSessionListToBottom 滚动到会话列表底部
func ScrollSessionListToBottom() error {
	return ScrollSessionList(ScrollDown, 50)
}

// findSessionList 查找会话列表元素
func findSessionList(root *UIElement) *UIElement {
	if root == nil {
		return nil
	}

	// 根据 AutomationId 查找
	if root.AutomationId == "session_list" {
		return root
	}

	// 根据类名查找
	if root.ClassName == "mmui::XTableView" && contains(root.Name, "会话") {
		return root
	}

	// 递归查找子元素
	for _, child := range root.Children {
		if result := findSessionList(child); result != nil {
			return result
		}
	}

	return nil
}

// DoubleClickElement 双击 UI 元素
func DoubleClickElement(element *UIElement) error {
	if element == nil {
		return fmt.Errorf("元素为空")
	}

	// 获取元素的边界矩形
	rect := element.BoundingRect

	// 计算元素中心点
	centerX := (rect.Left + rect.Right) / 2
	centerY := (rect.Top + rect.Bottom) / 2

	// 将微信窗口置于前台
	if err := FocusWeChatWindow(); err != nil {
		return fmt.Errorf("激活微信窗口失败: %w", err)
	}

	time.Sleep(200 * time.Millisecond)

	// 移动鼠标到元素中心
	if err := moveMouse(int(centerX), int(centerY)); err != nil {
		return fmt.Errorf("移动鼠标失败: %w", err)
	}

	time.Sleep(100 * time.Millisecond)

	// 执行双击
	if err := mouseDoubleClick(); err != nil {
		return fmt.Errorf("双击失败: %w", err)
	}

	return nil
}

// mouseDoubleClick 执行鼠标左键双击
func mouseDoubleClick() error {
	user32 := windows.NewLazySystemDLL("user32.dll")
	procMouseEvent := user32.NewProc("mouse_event")

	const (
		MOUSEEVENTF_LEFTDOWN = 0x0002
		MOUSEEVENTF_LEFTUP   = 0x0004
	)

	// 第一次点击
	procMouseEvent.Call(MOUSEEVENTF_LEFTDOWN, 0, 0, 0, 0)
	time.Sleep(50 * time.Millisecond)
	procMouseEvent.Call(MOUSEEVENTF_LEFTUP, 0, 0, 0, 0)

	time.Sleep(50 * time.Millisecond)

	// 第二次点击
	procMouseEvent.Call(MOUSEEVENTF_LEFTDOWN, 0, 0, 0, 0)
	time.Sleep(50 * time.Millisecond)
	procMouseEvent.Call(MOUSEEVENTF_LEFTUP, 0, 0, 0, 0)

	return nil
}

// RightClickElement 右键点击 UI 元素
func RightClickElement(element *UIElement) error {
	if element == nil {
		return fmt.Errorf("元素为空")
	}

	// 获取元素的边界矩形
	rect := element.BoundingRect

	// 计算元素中心点
	centerX := (rect.Left + rect.Right) / 2
	centerY := (rect.Top + rect.Bottom) / 2

	// 将微信窗口置于前台
	if err := FocusWeChatWindow(); err != nil {
		return fmt.Errorf("激活微信窗口失败: %w", err)
	}

	time.Sleep(200 * time.Millisecond)

	// 移动鼠标到元素中心
	if err := moveMouse(int(centerX), int(centerY)); err != nil {
		return fmt.Errorf("移动鼠标失败: %w", err)
	}

	time.Sleep(100 * time.Millisecond)

	// 执行右键点击
	if err := mouseRightClick(); err != nil {
		return fmt.Errorf("右键点击失败: %w", err)
	}

	return nil
}

// mouseRightClick 执行鼠标右键点击
func mouseRightClick() error {
	user32 := windows.NewLazySystemDLL("user32.dll")
	procMouseEvent := user32.NewProc("mouse_event")

	const (
		MOUSEEVENTF_RIGHTDOWN = 0x0008
		MOUSEEVENTF_RIGHTUP   = 0x0010
	)

	// 按下右键
	procMouseEvent.Call(
		MOUSEEVENTF_RIGHTDOWN,
		0,
		0,
		0,
		0,
	)

	time.Sleep(50 * time.Millisecond)

	// 释放右键
	procMouseEvent.Call(
		MOUSEEVENTF_RIGHTUP,
		0,
		0,
		0,
		0,
	)

	return nil
}

// ClickElementAt 点击元素的指定位置（相对于元素左上角的偏移）
func ClickElementAt(element *UIElement, offsetX, offsetY int32) error {
	if element == nil {
		return fmt.Errorf("元素为空")
	}

	// 计算绝对坐标
	x := element.BoundingRect.Left + offsetX
	y := element.BoundingRect.Top + offsetY

	// 将微信窗口置于前台
	if err := FocusWeChatWindow(); err != nil {
		return fmt.Errorf("激活微信窗口失败: %w", err)
	}

	time.Sleep(200 * time.Millisecond)

	// 移动鼠标到指定位置
	if err := moveMouse(int(x), int(y)); err != nil {
		return fmt.Errorf("移动鼠标失败: %w", err)
	}

	time.Sleep(100 * time.Millisecond)

	// 执行点击
	if err := mouseClick(); err != nil {
		return fmt.Errorf("点击失败: %w", err)
	}

	return nil
}

// GetMousePosition 获取当前鼠标位置
func GetMousePosition() (x, y int32, err error) {
	user32 := windows.NewLazySystemDLL("user32.dll")
	procGetCursorPos := user32.NewProc("GetCursorPos")

	type POINT struct {
		X int32
		Y int32
	}

	var pt POINT
	ret, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if ret == 0 {
		return 0, 0, fmt.Errorf("获取鼠标位置失败")
	}

	return pt.X, pt.Y, nil
}
