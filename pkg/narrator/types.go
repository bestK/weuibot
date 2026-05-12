package narrator

import (
	"fmt"
	"strings"
)

// UIElement 表示 UI 自动化元素
type UIElement struct {
	Name         string
	ClassName    string
	ControlType  string
	AutomationId string
	IsEnabled    bool
	IsOffscreen  bool
	BoundingRect Rect
	Children     []*UIElement
	ProcessId    uint32
	NativeHandle uintptr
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
	MaxDepth      int    // 最大遍历深度，0 表示无限制
	IncludeHidden bool   // 是否包含隐藏元素
	FilterByClass string // 按类名过滤
}

// ScrollDirection 滚动方向
type ScrollDirection int

const (
	ScrollUp   ScrollDirection = iota // 向上滚动
	ScrollDown                        // 向下滚动
)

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

	if root.ClassName == "mmui::StickyHeaderRecyclerListView" &&
		root.ControlType == "List" &&
		strings.Contains(root.Name, "通讯录") {
		return root
	}

	for _, child := range root.Children {
		if result := FindContactList(child); result != nil {
			return result
		}
	}

	return nil
}

// PrintUITree 格式化打印 UI 树结构
func PrintUITree(element *UIElement, sb *strings.Builder, depth int) {
	indent := strings.Repeat("  ", depth)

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

	for _, child := range element.Children {
		PrintUITree(child, sb, depth+1)
	}
}

// GetControlTypeName 将控件类型 ID 转换为名称
func GetControlTypeName(controlType int) string {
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