package narrator

import (
	"fmt"
	"strings"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
)

// UIElement 表示 UI 自动化元素
type UIElement struct {
	Name          string
	ClassName     string
	ControlType   string
	AutomationId  string
	IsEnabled     bool
	IsOffscreen   bool
	BoundingRect  Rect
	Children      []*UIElement
	ProcessId     uint32
	NativeHandle  uintptr
}

// Rect 表示矩形区域
type Rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

// UITreeOptions UI 树获取选项
type UITreeOptions struct {
	MaxDepth      int  // 最大遍历深度，0 表示无限制
	IncludeHidden bool // 是否包含隐藏元素
	FilterByClass string // 按类名过滤
}

var (
	// UI Automation COM 接口 GUID（已移至 uitree_native.go）
)

// GetWeChatUITree 获取微信的 UI 树结构（使用原生 Windows API）
func GetWeChatUITree(options *UITreeOptions) (*UIElement, error) {
	if options == nil {
		options = &UITreeOptions{
			MaxDepth:      10,
			IncludeHidden: false,
		}
	}

	// 创建原生 UI Automation 实例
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

	// 从窗口句柄获取 UI 元素
	element, err := ua.ElementFromHandle(hwnd)
	if err != nil {
		return nil, fmt.Errorf("获取 UI 元素失败: %w", err)
	}
	defer ua.ReleaseElement(element)

	// 获取遍历器
	walker, err := ua.GetRawViewWalker()
	if err != nil {
		return nil, fmt.Errorf("获取遍历器失败: %w", err)
	}
	defer ua.ReleaseWalker(walker)

	// 遍历 UI 树
	root := &UIElement{}
	if err := traverseUIElementNative(ua, walker, element, root, 0, options); err != nil {
		return nil, fmt.Errorf("遍历 UI 树失败: %w", err)
	}

	return root, nil
}

// GetWeChatUITreeSimple 获取简化的微信 UI 树（仅包含关键信息）
func GetWeChatUITreeSimple() (string, error) {
	tree, err := GetWeChatUITree(&UITreeOptions{
		MaxDepth:      5,
		IncludeHidden: false,
	})
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	printUITree(tree, &sb, 0)
	return sb.String(), nil
}

// getElementFromHandle 从窗口句柄获取 UI 元素
func getElementFromHandle(automation *ole.IDispatch, hwnd windows.HWND) (*ole.IDispatch, error) {
	// 错误码 0x80040201 = CONNECT_E_NOCONNECTION
	// 这个错误表明需要使用 GetRootElement 而不是 ElementFromHandle

	// 方法1: 尝试使用 GetRootElement 获取桌面根元素
	rootResult, err := oleutil.CallMethod(automation, "GetRootElement")
	if err != nil {
		return nil, fmt.Errorf("GetRootElement 调用失败: %w", err)
	}

	root := rootResult.ToIDispatch()
	if root == nil {
		return nil, fmt.Errorf("无法获取根元素")
	}

	// 方法2: 从根元素查找微信窗口
	// 使用 FindFirst 方法查找指定窗口句柄的元素
	element, err := findElementByHandle(automation, root, hwnd)
	if err != nil {
		root.Release()
		return nil, fmt.Errorf("查找窗口元素失败: %w", err)
	}

	root.Release()
	return element, nil
}

// findElementByHandle 通过窗口句柄查找元素
func findElementByHandle(automation *ole.IDispatch, root *ole.IDispatch, targetHwnd windows.HWND) (*ole.IDispatch, error) {
	// 创建条件：NativeWindowHandle = targetHwnd
	conditionResult, err := oleutil.CallMethod(
		automation,
		"CreatePropertyCondition",
		30003, // UIA_NativeWindowHandlePropertyId
		int32(targetHwnd),
	)
	if err != nil {
		return nil, fmt.Errorf("创建条件失败: %w", err)
	}

	condition := conditionResult.ToIDispatch()
	if condition == nil {
		return nil, fmt.Errorf("条件为空")
	}
	defer condition.Release()

	// 使用 FindFirst 查找元素
	elementResult, err := oleutil.CallMethod(
		root,
		"FindFirst",
		5, // TreeScope_Descendants
		condition,
	)
	if err != nil {
		return nil, fmt.Errorf("FindFirst 调用失败: %w", err)
	}

	element := elementResult.ToIDispatch()
	if element == nil {
		return nil, fmt.Errorf("未找到窗口元素")
	}

	return element, nil
}

// traverseUIElement 遍历 UI 元素树
func traverseUIElement(automation *ole.IDispatch, element *ole.IDispatch, parent *UIElement, depth int, options *UITreeOptions) error {
	if element == nil {
		return nil
	}

	// 检查深度限制
	if options.MaxDepth > 0 && depth >= options.MaxDepth {
		return nil
	}

	// 获取元素属性
	if err := getElementProperties(element, parent); err != nil {
		return err
	}

	// 过滤隐藏元素
	if !options.IncludeHidden && parent.IsOffscreen {
		return nil
	}

	// 按类名过滤
	if options.FilterByClass != "" && !strings.Contains(parent.ClassName, options.FilterByClass) {
		return nil
	}

	// 获取子元素
	children, err := getChildren(automation, element)
	if err != nil {
		// 忽略获取子元素失败的错误
		return nil
	}

	// 遍历子元素
	for _, child := range children {
		childElement := &UIElement{}
		if err := traverseUIElement(automation, child, childElement, depth+1, options); err != nil {
			continue
		}
		parent.Children = append(parent.Children, childElement)
		child.Release()
	}

	return nil
}

// getElementProperties 获取元素属性
func getElementProperties(element *ole.IDispatch, target *UIElement) error {
	// 获取 Name
	if result, err := oleutil.GetProperty(element, "CurrentName"); err == nil {
		target.Name = result.ToString()
	}

	// 获取 ClassName
	if result, err := oleutil.GetProperty(element, "CurrentClassName"); err == nil {
		target.ClassName = result.ToString()
	}

	// 获取 ControlType
	if result, err := oleutil.GetProperty(element, "CurrentControlType"); err == nil {
		target.ControlType = getControlTypeName(int(result.Val))
	}

	// 获取 AutomationId
	if result, err := oleutil.GetProperty(element, "CurrentAutomationId"); err == nil {
		target.AutomationId = result.ToString()
	}

	// 获取 IsEnabled
	if result, err := oleutil.GetProperty(element, "CurrentIsEnabled"); err == nil {
		target.IsEnabled = result.Value().(bool)
	}

	// 获取 IsOffscreen
	if result, err := oleutil.GetProperty(element, "CurrentIsOffscreen"); err == nil {
		target.IsOffscreen = result.Value().(bool)
	}

	// 获取 ProcessId
	if result, err := oleutil.GetProperty(element, "CurrentProcessId"); err == nil {
		target.ProcessId = uint32(result.Val)
	}

	// 获取 NativeWindowHandle
	if result, err := oleutil.GetProperty(element, "CurrentNativeWindowHandle"); err == nil {
		target.NativeHandle = uintptr(result.Val)
	}

	// 获取 BoundingRectangle
	if result, err := oleutil.GetProperty(element, "CurrentBoundingRectangle"); err == nil {
		// BoundingRectangle 是一个数组 [left, top, width, height]
		if arr, ok := result.Value().([]interface{}); ok && len(arr) >= 4 {
			target.BoundingRect.Left = int32(arr[0].(float64))
			target.BoundingRect.Top = int32(arr[1].(float64))
			width := int32(arr[2].(float64))
			height := int32(arr[3].(float64))
			target.BoundingRect.Right = target.BoundingRect.Left + width
			target.BoundingRect.Bottom = target.BoundingRect.Top + height
		}
	}

	return nil
}

// getChildren 获取元素的所有子元素
func getChildren(automation *ole.IDispatch, element *ole.IDispatch) ([]*ole.IDispatch, error) {
	// 创建 TreeWalker
	result, err := oleutil.GetProperty(automation, "RawViewWalker")
	if err != nil {
		return nil, err
	}
	walker := result.ToIDispatch()
	defer walker.Release()

	var children []*ole.IDispatch

	// 获取第一个子元素
	firstChild, err := oleutil.CallMethod(walker, "GetFirstChildElement", element)
	if err != nil || firstChild.ToIDispatch() == nil {
		return children, nil
	}

	child := firstChild.ToIDispatch()
	children = append(children, child)

	// 获取后续兄弟元素
	for {
		nextSibling, err := oleutil.CallMethod(walker, "GetNextSiblingElement", child)
		if err != nil || nextSibling.ToIDispatch() == nil {
			break
		}
		child = nextSibling.ToIDispatch()
		children = append(children, child)
	}

	return children, nil
}

// getControlTypeName 将控件类型 ID 转换为名称
func getControlTypeName(controlType int) string {
	controlTypes := map[int]string{
		50000: "Button",
		50001: "Calendar",
		50002: "CheckBox",
		50003: "ComboBox",
		50004: "Edit",
		50005: "Hyperlink",
		50006: "Image",
		50007: "ListItem",
		50008: "List",
		50009: "Menu",
		50010: "MenuBar",
		50011: "MenuItem",
		50012: "ProgressBar",
		50013: "RadioButton",
		50014: "ScrollBar",
		50015: "Slider",
		50016: "Spinner",
		50017: "StatusBar",
		50018: "Tab",
		50019: "TabItem",
		50020: "Text",
		50021: "ToolBar",
		50022: "ToolTip",
		50023: "Tree",
		50024: "TreeItem",
		50025: "Custom",
		50026: "Group",
		50027: "Thumb",
		50028: "DataGrid",
		50029: "DataItem",
		50030: "Document",
		50031: "SplitButton",
		50032: "Window",
		50033: "Pane",
		50034: "Header",
		50035: "HeaderItem",
		50036: "Table",
		50037: "TitleBar",
		50038: "Separator",
	}

	if name, ok := controlTypes[controlType]; ok {
		return name
	}
	return fmt.Sprintf("Unknown(%d)", controlType)
}

// printUITree 打印 UI 树结构
func printUITree(element *UIElement, sb *strings.Builder, depth int) {
	indent := strings.Repeat("  ", depth)

	// 打印当前元素
	sb.WriteString(fmt.Sprintf("%s[%s] %s",
		indent,
		element.ControlType,
		element.Name))

	if element.ClassName != "" {
		sb.WriteString(fmt.Sprintf(" (class: %s)", element.ClassName))
	}

	if element.AutomationId != "" {
		sb.WriteString(fmt.Sprintf(" (id: %s)", element.AutomationId))
	}

	if !element.IsEnabled {
		sb.WriteString(" [disabled]")
	}

	if element.IsOffscreen {
		sb.WriteString(" [offscreen]")
	}

	sb.WriteString("\n")

	// 递归打印子元素
	for _, child := range element.Children {
		printUITree(child, sb, depth+1)
	}
}

// FindElementByName 在 UI 树中查找指定名称的元素
func FindElementByName(root *UIElement, name string) *UIElement {
	if root == nil {
		return nil
	}

	if strings.Contains(root.Name, name) {
		return root
	}

	for _, child := range root.Children {
		if result := FindElementByName(child, name); result != nil {
			return result
		}
	}

	return nil
}

// FindElementByClassName 在 UI 树中查找指定类名的元素
func FindElementByClassName(root *UIElement, className string) *UIElement {
	if root == nil {
		return nil
	}

	if strings.Contains(root.ClassName, className) {
		return root
	}

	for _, child := range root.Children {
		if result := FindElementByClassName(child, className); result != nil {
			return result
		}
	}

	return nil
}

// CountElements 统计 UI 树中的元素数量
func CountElements(root *UIElement) int {
	if root == nil {
		return 0
	}

	count := 1
	for _, child := range root.Children {
		count += CountElements(child)
	}

	return count
}

// GetElementPath 获取元素的路径（从根到当前元素）
func GetElementPath(root *UIElement, target *UIElement) []string {
	if root == nil || target == nil {
		return nil
	}

	if root == target {
		return []string{root.Name}
	}

	for _, child := range root.Children {
		if path := GetElementPath(child, target); path != nil {
			return append([]string{root.Name}, path...)
		}
	}

	return nil
}

// FindContactList 查找微信通讯录列表元素
func FindContactList(root *UIElement) *UIElement {
	if root == nil {
		return nil
	}

	// 根据类名和控件类型查找（通讯录列表的特征）
	if root.ClassName == "mmui::StickyHeaderRecyclerListView" &&
	   root.ControlType == "List" &&
	   strings.Contains(root.Name, "通讯录") {
		return root
	}

	// 递归查找子元素
	for _, child := range root.Children {
		if result := FindContactList(child); result != nil {
			return result
		}
	}

	return nil
}

// GetWeChatUITreeWithRetry 获取微信 UI 树（失败时自动解锁重试）
func GetWeChatUITreeWithRetry(options *UITreeOptions) (*UIElement, error) {
	if options == nil {
		options = &UITreeOptions{
			MaxDepth:      10,
			IncludeHidden: false,
		}
	}

	// 第一次尝试：直接获取
	tree, err := GetWeChatUITree(options)
	if err == nil {
		return tree, nil
	}

	// 第一次失败，尝试解锁
	if unlockErr := UnlockWeChatUI(); unlockErr != nil {
		return nil, fmt.Errorf("获取 UI 树失败: %w, 解锁也失败: %v", err, unlockErr)
	}

	// 第二次尝试：解锁后重新获取
	tree, err = GetWeChatUITree(options)
	if err != nil {
		return nil, fmt.Errorf("解锁后仍然获取 UI 树失败: %w", err)
	}

	return tree, nil
}

// GetWeChatContactList 获取微信通讯录列表（仅当前可见的联系人）
// 注意：由于微信使用虚拟滚动，此方法只返回当前可见的联系人
func GetWeChatContactList() ([]*UIElement, error) {
	// 获取 UI 树（失败时自动解锁重试）
	tree, err := GetWeChatUITreeWithRetry(&UITreeOptions{
		MaxDepth:      15,
		IncludeHidden: false,
	})
	if err != nil {
		return nil, fmt.Errorf("获取 UI 树失败: %w", err)
	}

	// 查找通讯录列表
	contactList := FindContactList(tree)
	if contactList == nil {
		return nil, fmt.Errorf("未找到通讯录列表")
	}

	// 返回通讯录列表的子元素（联系人项）
	return contactList.Children, nil
}

// GetWeChatContactListElement 获取微信通讯录列表元素本身
func GetWeChatContactListElement() (*UIElement, error) {
	// 获取 UI 树（失败时自动解锁重试）
	tree, err := GetWeChatUITreeWithRetry(&UITreeOptions{
		MaxDepth:      15,
		IncludeHidden: false,
	})
	if err != nil {
		return nil, fmt.Errorf("获取 UI 树失败: %w", err)
	}

	// 查找通讯录列表
	contactList := FindContactList(tree)
	if contactList == nil {
		return nil, fmt.Errorf("未找到通讯录列表")
	}

	return contactList, nil
}

// FindElementByAutomationId 在 UI 树中查找指定 AutomationId 的元素
func FindElementByAutomationId(root *UIElement, automationId string) *UIElement {
	if root == nil {
		return nil
	}

	if root.AutomationId == automationId {
		return root
	}

	for _, child := range root.Children {
		if result := FindElementByAutomationId(child, automationId); result != nil {
			return result
		}
	}

	return nil
}
