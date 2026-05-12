//go:build darwin

package narrator

import (
	"fmt"
	"strings"
	"time"
)

// --- narrator.go stubs ---

func Start() error {
	return fmt.Errorf("narrator: macOS 不需要讲述人")
}

func Stop() error {
	return nil
}

func IsRunning() bool {
	return false
}

func IsWeChatRunning() bool {
	return isWeChatRunningDarwin()
}

func GetNarratorPID() uint32 {
	return 0
}

func UnlockWeChatUI() error {
	return nil
}

func UnlockWeChatUIWithRetry(maxRetries int, retryDelay time.Duration) error {
	return nil
}

func GetWeChatWindowHandle() (uintptr, error) {
	return findWeChatWindowDarwin()
}

func FocusWeChatWindow() error {
	return focusWeChatWindowDarwin()
}

func AutoUnlockOnWeChatStart(stopChan <-chan struct{}) {
	// macOS 不需要自动解锁
}

func GetUIAutomationStatus() (bool, error) {
	return false, fmt.Errorf("未实现")
}

// --- uitree.go stubs ---

func GetWeChatUITree(options *UITreeOptions) (*UIElement, error) {
	return getUITreeDarwin(options)
}

func GetWeChatUITreeSimple() (string, error) {
	tree, err := GetWeChatUITree(&UITreeOptions{
		MaxDepth:      5,
		IncludeHidden: false,
	})
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	PrintUITree(tree, &sb, 0)
	return sb.String(), nil
}

func GetWeChatUITreeWithRetry(options *UITreeOptions) (*UIElement, error) {
	return GetWeChatUITree(options)
}

func GetWeChatContactList() ([]*UIElement, error) {
	tree, err := GetWeChatUITreeWithRetry(&UITreeOptions{
		MaxDepth:      15,
		IncludeHidden: false,
	})
	if err != nil {
		return nil, err
	}
	contactList := FindContactList(tree)
	if contactList == nil {
		return nil, ErrContactListNotFound
	}
	return contactList.Children, nil
}

func GetWeChatContactListElement() (*UIElement, error) {
	tree, err := GetWeChatUITreeWithRetry(&UITreeOptions{
		MaxDepth:      15,
		IncludeHidden: false,
	})
	if err != nil {
		return nil, err
	}
	contactList := FindContactList(tree)
	if contactList == nil {
		return nil, ErrContactListNotFound
	}
	return contactList, nil
}

// --- uitree_click.go stubs ---

func ClickElement(element *UIElement) error {
	return clickElementDarwin(element)
}

func ClickElementWithRefresh(element *UIElement) error {
	return ClickElement(element)
}

func RefreshElementPosition(element *UIElement) (*UIElement, error) {
	return element, nil
}

func InvokeElementByUIAutomation(element *UIElement) error {
	return ClickElement(element)
}

func ClickElementByMouse(element *UIElement) error {
	return clickElementDarwin(element)
}

func ClickSessionByName(sessionName string) error {
	return clickSessionByNameDarwin(sessionName)
}

func RefreshSessionList() error {
	return nil
}

func ClickContactByName(contactName string) error {
	return fmt.Errorf("macOS: ClickContactByName 未实现")
}

func ClickContactByNameWithScroll(contactName string) error {
	return fmt.Errorf("macOS: ClickContactByNameWithScroll 未实现")
}

func GetWeChatSessionList() ([]*UIElement, error) {
	return nil, fmt.Errorf("macOS: GetWeChatSessionList 未实现")
}

func GetAllSessionsWithScroll() ([]*UIElement, error) {
	return nil, fmt.Errorf("macOS: GetAllSessionsWithScroll 未实现")
}

func ScrollSessionList(direction ScrollDirection, scrollCount int) error {
	return fmt.Errorf("macOS: ScrollSessionList 未实现")
}

func ScrollSessionListToTop() error {
	return fmt.Errorf("macOS: ScrollSessionListToTop 未实现")
}

func ScrollSessionListToBottom() error {
	return fmt.Errorf("macOS: ScrollSessionListToBottom 未实现")
}

func DoubleClickElement(element *UIElement) error {
	return fmt.Errorf("macOS: DoubleClickElement 未实现")
}

func RightClickElement(element *UIElement) error {
	return fmt.Errorf("macOS: RightClickElement 未实现")
}

func ClickElementAt(element *UIElement, offsetX, offsetY int32) error {
	return fmt.Errorf("macOS: ClickElementAt 未实现")
}

func GetMousePosition() (x, y int32, err error) {
	return 0, 0, fmt.Errorf("macOS: GetMousePosition 未实现")
}

// --- uitree_scroll.go stubs ---

func ScrollContactList(direction ScrollDirection, scrollCount int) error {
	return fmt.Errorf("macOS: ScrollContactList 未实现")
}

func ScrollToTop() error {
	return fmt.Errorf("macOS: ScrollToTop 未实现")
}

func ScrollToBottom() error {
	return fmt.Errorf("macOS: ScrollToBottom 未实现")
}

func GetAllContactsWithScroll() ([]*UIElement, error) {
	return nil, fmt.Errorf("macOS: GetAllContactsWithScroll 未实现")
}