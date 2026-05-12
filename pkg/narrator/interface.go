package narrator

import "errors"

var (
	ErrDriverNotInitialized = errors.New("UI driver 未初始化")
	ErrContactListNotFound  = errors.New("未找到通讯录列表")
)

// UIDriver 定义跨平台 UI 自动化驱动接口。
// 各平台通过 build tags 提供相同签名的顶层函数（如 GetWeChatUITree），
// 此接口作为契约文档和测试 mock 用途。
type UIDriver interface {
	// Init 初始化驱动
	Init() error
	// Close 释放资源
	Close() error

	// FindWeChatWindow 查找微信主窗口，返回平台相关的窗口标识
	FindWeChatWindow() (uintptr, error)
	// FocusWindow 将窗口置于前台
	FocusWindow(handle uintptr) error
	// IsWeChatRunning 检查微信是否在运行
	IsWeChatRunning() bool

	// GetUITree 获取指定窗口的 UI 树
	GetUITree(handle uintptr, options *UITreeOptions) (*UIElement, error)

	// Click 在屏幕坐标点击
	Click(x, y int32) error
	// DoubleClick 在屏幕坐标双击
	DoubleClick(x, y int32) error
	// RightClick 在屏幕坐标右键点击
	RightClick(x, y int32) error
	// MoveMouse 移动鼠标到屏幕坐标
	MoveMouse(x, y int32) error
	// Scroll 在指定位置滚动
	Scroll(x, y int32, direction ScrollDirection, count int) error
	// TypeText 输入文本
	TypeText(text string) error

	// InvokeElement 调用元素的默认操作（如按钮点击）
	InvokeElement(element *UIElement) error
	// GetElementBounds 获取元素的屏幕边界
	GetElementBounds(element *UIElement) (Rect, error)

	// UnlockUI 解锁 UI 控件（Windows 上通过讲述人，macOS 上可能不需要）
	UnlockUI() error
}