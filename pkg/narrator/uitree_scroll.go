package narrator

import (
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ScrollDirection 滚动方向
type ScrollDirection int

const (
	ScrollUp   ScrollDirection = iota // 向上滚动
	ScrollDown                         // 向下滚动
)

// ScrollContactList 滚动通讯录列表
// direction: 滚动方向
// scrollCount: 滚动次数
func ScrollContactList(direction ScrollDirection, scrollCount int) error {
	// 将微信窗口置于前台
	if err := FocusWeChatWindow(); err != nil {
		return fmt.Errorf("激活微信窗口失败: %w", err)
	}

	// 等待窗口激活
	time.Sleep(200 * time.Millisecond)

	// 获取通讯录列表元素
	contactList, err := GetWeChatContactListElement()
	if err != nil {
		return fmt.Errorf("获取通讯录列表失败: %w", err)
	}

	// 计算滚动区域中心点
	rect := contactList.BoundingRect
	centerX := (rect.Left + rect.Right) / 2
	centerY := (rect.Top + rect.Bottom) / 2

	// 移动鼠标到通讯录列表中心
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
		time.Sleep(100 * time.Millisecond) // 等待滚动完成
	}

	return nil
}

// ScrollToTop 滚动到通讯录顶部
func ScrollToTop() error {
	// 多次向上滚动以确保到达顶部
	return ScrollContactList(ScrollUp, 50)
}

// ScrollToBottom 滚动到通讯录底部
func ScrollToBottom() error {
	// 多次向下滚动以确保到达底部
	return ScrollContactList(ScrollDown, 50)
}

// GetAllContactsWithScroll 通过滚动获取所有通讯录联系人
// 注意：这个方法会滚动通讯录列表，可能需要较长时间
func GetAllContactsWithScroll() ([]*UIElement, error) {
	// 先滚动到顶部
	if err := ScrollToTop(); err != nil {
		return nil, fmt.Errorf("滚动到顶部失败: %w", err)
	}

	time.Sleep(500 * time.Millisecond)

	allContacts := make([]*UIElement, 0)
	seenNames := make(map[string]bool)
	noNewContactsCount := 0
	maxNoNewRounds := 3 // 连续3次没有新联系人就停止

	for {
		// 获取当前可见的联系人
		contacts, err := GetWeChatContactList()
		if err != nil {
			return nil, fmt.Errorf("获取联系人列表失败: %w", err)
		}

		// 记录新联系人
		newContactsFound := false
		for _, contact := range contacts {
			// 使用名称+类名作为唯一标识
			key := contact.Name + "|" + contact.ClassName
			if !seenNames[key] {
				seenNames[key] = true
				allContacts = append(allContacts, contact)
				newContactsFound = true
			}
		}

		// 如果没有发现新联系人
		if !newContactsFound {
			noNewContactsCount++
			if noNewContactsCount >= maxNoNewRounds {
				break // 连续多次没有新联系人，认为已到底部
			}
		} else {
			noNewContactsCount = 0
		}

		// 向下滚动
		if err := ScrollContactList(ScrollDown, 3); err != nil {
			return nil, fmt.Errorf("滚动失败: %w", err)
		}

		time.Sleep(300 * time.Millisecond) // 等待UI更新
	}

	return allContacts, nil
}

// moveMouse 移动鼠标到指定位置（屏幕绝对坐标）
func moveMouse(x, y int) error {
	user32 := windows.NewLazySystemDLL("user32.dll")
	procSetCursorPos := user32.NewProc("SetCursorPos")

	ret, _, err := procSetCursorPos.Call(
		uintptr(x),
		uintptr(y),
	)

	if ret == 0 {
		return fmt.Errorf("移动鼠标失败: %w", err)
	}

	return nil
}

// mouseWheel 发送鼠标滚轮事件（使用 SendInput 更可靠）
func mouseWheel(delta int) error {
	user32 := windows.NewLazySystemDLL("user32.dll")
	procSendInput := user32.NewProc("SendInput")

	const (
		INPUT_MOUSE       = 0
		MOUSEEVENTF_WHEEL = 0x0800
	)

	type MOUSEINPUT struct {
		Dx          int32
		Dy          int32
		MouseData   uint32
		DwFlags     uint32
		Time        uint32
		DwExtraInfo uintptr
	}

	type INPUT struct {
		Type uint32
		_    [4]byte // padding to align to 8 bytes
		Mi   MOUSEINPUT
	}

	input := INPUT{
		Type: INPUT_MOUSE,
		Mi: MOUSEINPUT{
			Dx:          0,
			Dy:          0,
			MouseData:   uint32(delta),
			DwFlags:     MOUSEEVENTF_WHEEL,
			Time:        0,
			DwExtraInfo: 0,
		},
	}

	ret, _, err := procSendInput.Call(
		1,
		uintptr(unsafe.Pointer(&input)),
		unsafe.Sizeof(input),
	)

	if ret == 0 {
		return fmt.Errorf("发送滚轮事件失败: %w", err)
	}

	return nil
}
