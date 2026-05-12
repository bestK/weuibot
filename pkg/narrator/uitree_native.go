//go:build windows

package narrator

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// UI Automation 原生实现（使用 Windows API）

var (
	modOle32   = windows.NewLazySystemDLL("ole32.dll")
	modOleAut32 = windows.NewLazySystemDLL("oleaut32.dll")

	procCoInitializeEx   = modOle32.NewProc("CoInitializeEx")
	procCoUninitialize   = modOle32.NewProc("CoUninitialize")
	procCoCreateInstance = modOle32.NewProc("CoCreateInstance")
	procSysFreeString    = modOleAut32.NewProc("SysFreeString")
)

const (
	COINIT_APARTMENTTHREADED = 0x2
	CLSCTX_INPROC_SERVER     = 0x1
	CLSCTX_LOCAL_SERVER      = 0x4
	CLSCTX_ALL               = CLSCTX_INPROC_SERVER | CLSCTX_LOCAL_SERVER

	S_OK     = 0
	S_FALSE  = 1
	E_NOINTERFACE = 0x80004002
)

// GUID 结构
type GUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

// IUnknown 接口
type IUnknown struct {
	vtbl *IUnknownVtbl
}

type IUnknownVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
}

// IUIAutomation 接口
type IUIAutomation struct {
	vtbl *IUIAutomationVtbl
}

type IUIAutomationVtbl struct {
	QueryInterface                uintptr
	AddRef                        uintptr
	Release                       uintptr
	CompareElements               uintptr
	CompareRuntimeIds             uintptr
	GetRootElement                uintptr
	ElementFromHandle             uintptr
	ElementFromPoint              uintptr
	GetFocusedElement             uintptr
	GetRootElementBuildCache      uintptr
	ElementFromHandleBuildCache   uintptr
	ElementFromPointBuildCache    uintptr
	GetFocusedElementBuildCache   uintptr
	CreateTreeWalker              uintptr
	ControlViewWalker             uintptr
	ContentViewWalker             uintptr
	RawViewWalker                 uintptr
	RawViewCondition              uintptr
	ControlViewCondition          uintptr
	ContentViewCondition          uintptr
	CreateCacheRequest            uintptr
	CreateTrueCondition           uintptr
	CreateFalseCondition          uintptr
	CreatePropertyCondition       uintptr
	CreatePropertyConditionEx     uintptr
	CreateAndCondition            uintptr
	CreateAndConditionFromArray   uintptr
	CreateAndConditionFromNativeArray uintptr
	CreateOrCondition             uintptr
	CreateOrConditionFromArray    uintptr
	CreateOrConditionFromNativeArray uintptr
	CreateNotCondition            uintptr
	AddAutomationEventHandler     uintptr
	RemoveAutomationEventHandler  uintptr
	AddPropertyChangedEventHandler uintptr
	RemovePropertyChangedEventHandler uintptr
	AddStructureChangedEventHandler uintptr
	RemoveStructureChangedEventHandler uintptr
	AddFocusChangedEventHandler   uintptr
	RemoveFocusChangedEventHandler uintptr
	RemoveAllEventHandlers        uintptr
	IntNativeArrayToSafeArray     uintptr
	IntSafeArrayToNativeArray     uintptr
	RectToVariant                 uintptr
	VariantToRect                 uintptr
	SafeArrayToRectNativeArray    uintptr
	CreateProxyFactoryEntry       uintptr
	ProxyFactoryMapping           uintptr
	GetPropertyProgrammaticName   uintptr
	GetPatternProgrammaticName    uintptr
	PollForPotentialSupportedPatterns uintptr
	PollForPotentialSupportedProperties uintptr
	CheckNotSupported             uintptr
	ReservedNotSupportedValue     uintptr
	ReservedMixedAttributeValue   uintptr
	ElementFromIAccessible        uintptr
	ElementFromIAccessibleBuildCache uintptr
}

// IUIAutomationElement 接口
type IUIAutomationElement struct {
	vtbl *IUIAutomationElementVtbl
}

type IUIAutomationElementVtbl struct {
	QueryInterface                uintptr
	AddRef                        uintptr
	Release                       uintptr
	SetFocus                      uintptr
	GetRuntimeId                  uintptr
	FindFirst                     uintptr
	FindAll                       uintptr
	FindFirstBuildCache           uintptr
	FindAllBuildCache             uintptr
	BuildUpdatedCache             uintptr
	GetCurrentPropertyValue       uintptr
	GetCurrentPropertyValueEx     uintptr
	GetCachedPropertyValue        uintptr
	GetCachedPropertyValueEx      uintptr
	GetCurrentPatternAs           uintptr
	GetCachedPatternAs            uintptr
	GetCurrentPattern             uintptr
	GetCachedPattern              uintptr
	GetCachedParent               uintptr
	GetCachedChildren             uintptr
	CurrentProcessId              uintptr
	CurrentControlType            uintptr
	CurrentLocalizedControlType   uintptr
	CurrentName                   uintptr
	CurrentAcceleratorKey         uintptr
	CurrentAccessKey              uintptr
	CurrentHasKeyboardFocus       uintptr
	CurrentIsKeyboardFocusable    uintptr
	CurrentIsEnabled              uintptr
	CurrentAutomationId           uintptr
	CurrentClassName              uintptr
	CurrentHelpText               uintptr
	CurrentCulture                uintptr
	CurrentIsControlElement       uintptr
	CurrentIsContentElement       uintptr
	CurrentIsPassword             uintptr
	CurrentNativeWindowHandle     uintptr
	CurrentItemType               uintptr
	CurrentIsOffscreen            uintptr
	CurrentOrientation            uintptr
	CurrentFrameworkId            uintptr
	CurrentIsRequiredForForm      uintptr
	CurrentItemStatus             uintptr
	CurrentBoundingRectangle      uintptr
	CurrentLabeledBy              uintptr
	CurrentAriaRole               uintptr
	CurrentAriaProperties         uintptr
	CurrentIsDataValidForForm     uintptr
	CurrentControllerFor          uintptr
	CurrentDescribedBy            uintptr
	CurrentFlowsTo                uintptr
	CurrentProviderDescription    uintptr
}

// IUIAutomationTreeWalker 接口
type IUIAutomationTreeWalker struct {
	vtbl *IUIAutomationTreeWalkerVtbl
}

type IUIAutomationTreeWalkerVtbl struct {
	QueryInterface           uintptr
	AddRef                   uintptr
	Release                  uintptr
	GetParentElement         uintptr
	GetFirstChildElement     uintptr
	GetLastChildElement      uintptr
	GetNextSiblingElement    uintptr
	GetPreviousSiblingElement uintptr
	NormalizeElement         uintptr
	GetParentElementBuildCache uintptr
	GetFirstChildElementBuildCache uintptr
	GetLastChildElementBuildCache uintptr
	GetNextSiblingElementBuildCache uintptr
	GetPreviousSiblingElementBuildCache uintptr
	NormalizeElementBuildCache uintptr
	Condition                uintptr
}

var (
	// CLSID_CUIAutomation = {FF48DBA4-60EF-4201-AA87-54103EEF594E}
	CLSID_CUIAutomation = GUID{
		Data1: 0xFF48DBA4,
		Data2: 0x60EF,
		Data3: 0x4201,
		Data4: [8]byte{0xAA, 0x87, 0x54, 0x10, 0x3E, 0xEF, 0x59, 0x4E},
	}

	// IID_IUIAutomation = {30CBE57D-D9D0-452A-AB13-7AC5AC4825EE}
	IID_IUIAutomation = GUID{
		Data1: 0x30CBE57D,
		Data2: 0xD9D0,
		Data3: 0x452A,
		Data4: [8]byte{0xAB, 0x13, 0x7A, 0xC5, 0xAC, 0x48, 0x25, 0xEE},
	}
)

// UIAutomationNative 原生 UI Automation 实现
type UIAutomationNative struct {
	automation *IUIAutomation
}

// NewUIAutomationNative 创建原生 UI Automation 实例
func NewUIAutomationNative() (*UIAutomationNative, error) {
	// 初始化 COM
	ret, _, _ := procCoInitializeEx.Call(0, COINIT_APARTMENTTHREADED)
	if ret != S_OK && ret != S_FALSE && ret != 0x80010106 { // RPC_E_CHANGED_MODE
		return nil, fmt.Errorf("COM 初始化失败: 0x%X", ret)
	}

	// 创建 UI Automation 实例
	var pAutomation *IUIAutomation
	ret, _, _ = procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&CLSID_CUIAutomation)),
		0,
		CLSCTX_ALL,
		uintptr(unsafe.Pointer(&IID_IUIAutomation)),
		uintptr(unsafe.Pointer(&pAutomation)),
	)

	if ret != S_OK {
		procCoUninitialize.Call()
		return nil, fmt.Errorf("创建 UI Automation 实例失败: 0x%X", ret)
	}

	if pAutomation == nil {
		procCoUninitialize.Call()
		return nil, fmt.Errorf("UI Automation 实例为空")
	}

	return &UIAutomationNative{
		automation: pAutomation,
	}, nil
}

// Close 释放资源
func (ua *UIAutomationNative) Close() {
	if ua.automation != nil {
		ua.release((*IUnknown)(unsafe.Pointer(ua.automation)))
		ua.automation = nil
	}
	procCoUninitialize.Call()
}

// GetRootElement 获取桌面根元素
func (ua *UIAutomationNative) GetRootElement() (*IUIAutomationElement, error) {
	var pElement *IUIAutomationElement

	ret, _, _ := syscall.Syscall(
		ua.automation.vtbl.GetRootElement,
		2,
		uintptr(unsafe.Pointer(ua.automation)),
		uintptr(unsafe.Pointer(&pElement)),
		0,
	)

	if ret != S_OK {
		return nil, fmt.Errorf("GetRootElement 失败: 0x%X", ret)
	}

	if pElement == nil {
		return nil, fmt.Errorf("根元素为空")
	}

	return pElement, nil
}

// ElementFromHandle 从窗口句柄获取元素
func (ua *UIAutomationNative) ElementFromHandle(hwnd windows.HWND) (*IUIAutomationElement, error) {
	var pElement *IUIAutomationElement

	ret, _, _ := syscall.Syscall(
		ua.automation.vtbl.ElementFromHandle,
		3,
		uintptr(unsafe.Pointer(ua.automation)),
		uintptr(hwnd),
		uintptr(unsafe.Pointer(&pElement)),
	)

	if ret != S_OK {
		return nil, fmt.Errorf("ElementFromHandle 失败: 0x%X", ret)
	}

	if pElement == nil {
		return nil, fmt.Errorf("元素为空")
	}

	return pElement, nil
}

// GetRawViewWalker 获取原始视图遍历器
func (ua *UIAutomationNative) GetRawViewWalker() (*IUIAutomationTreeWalker, error) {
	var pWalker *IUIAutomationTreeWalker

	ret, _, _ := syscall.Syscall(
		ua.automation.vtbl.RawViewWalker,
		2,
		uintptr(unsafe.Pointer(ua.automation)),
		uintptr(unsafe.Pointer(&pWalker)),
		0,
	)

	if ret != S_OK {
		return nil, fmt.Errorf("GetRawViewWalker 失败: 0x%X", ret)
	}

	if pWalker == nil {
		return nil, fmt.Errorf("遍历器为空")
	}

	return pWalker, nil
}

// GetElementName 获取元素名称
func (ua *UIAutomationNative) GetElementName(element *IUIAutomationElement) string {
	var bstr *uint16

	ret, _, _ := syscall.Syscall(
		element.vtbl.CurrentName,
		2,
		uintptr(unsafe.Pointer(element)),
		uintptr(unsafe.Pointer(&bstr)),
		0,
	)

	if ret != S_OK || bstr == nil {
		return ""
	}

	defer procSysFreeString.Call(uintptr(unsafe.Pointer(bstr)))
	return windows.UTF16PtrToString(bstr)
}

// GetElementClassName 获取元素类名
func (ua *UIAutomationNative) GetElementClassName(element *IUIAutomationElement) string {
	var bstr *uint16

	ret, _, _ := syscall.Syscall(
		element.vtbl.CurrentClassName,
		2,
		uintptr(unsafe.Pointer(element)),
		uintptr(unsafe.Pointer(&bstr)),
		0,
	)

	if ret != S_OK || bstr == nil {
		return ""
	}

	defer procSysFreeString.Call(uintptr(unsafe.Pointer(bstr)))
	return windows.UTF16PtrToString(bstr)
}

// GetElementControlType 获取元素控件类型
func (ua *UIAutomationNative) GetElementControlType(element *IUIAutomationElement) int32 {
	var controlType int32

	ret, _, _ := syscall.Syscall(
		element.vtbl.CurrentControlType,
		2,
		uintptr(unsafe.Pointer(element)),
		uintptr(unsafe.Pointer(&controlType)),
		0,
	)

	if ret != S_OK {
		return 0
	}

	return controlType
}

// GetElementAutomationId 获取元素 AutomationId
func (ua *UIAutomationNative) GetElementAutomationId(element *IUIAutomationElement) string {
	var bstr *uint16

	ret, _, _ := syscall.Syscall(
		element.vtbl.CurrentAutomationId,
		2,
		uintptr(unsafe.Pointer(element)),
		uintptr(unsafe.Pointer(&bstr)),
		0,
	)

	if ret != S_OK || bstr == nil {
		return ""
	}

	defer procSysFreeString.Call(uintptr(unsafe.Pointer(bstr)))
	return windows.UTF16PtrToString(bstr)
}

// GetElementBoundingRect 获取元素边界矩形
func (ua *UIAutomationNative) GetElementBoundingRect(element *IUIAutomationElement) Rect {
	// 使用 GetCurrentPropertyValue 获取 BoundingRectangle 属性
	const UIA_BoundingRectanglePropertyId = 30001

	// VARIANT 结构
	type VARIANT struct {
		VT   uint16
		_    [6]byte
		Val1 uintptr
		Val2 uintptr
	}

	var variant VARIANT

	// 调用 GetCurrentPropertyValue
	ret, _, _ := syscall.Syscall(
		element.vtbl.GetCurrentPropertyValue,
		3,
		uintptr(unsafe.Pointer(element)),
		uintptr(UIA_BoundingRectanglePropertyId),
		uintptr(unsafe.Pointer(&variant)),
	)

	if ret != S_OK {
		return Rect{}
	}

	// VT_R8 | VT_ARRAY = 0x2000 | 0x0005 = 0x2005
	// BoundingRectangle 是一个 double[4] 数组
	if variant.VT != 0x2005 {
		return Rect{}
	}

	// SAFEARRAY 结构
	type SAFEARRAY struct {
		cDims      uint16
		fFeatures  uint16
		cbElements uint32
		cLocks     uint32
		pvData     uintptr
		rgsabound  [1]struct {
			cElements uint32
			lLbound   int32
		}
	}

	// 获取 SAFEARRAY 指针
	psa := (*SAFEARRAY)(unsafe.Pointer(variant.Val1))
	if psa == nil || psa.pvData == 0 {
		return Rect{}
	}

	// 读取数据：[left, top, width, height]
	rectData := (*[4]float64)(unsafe.Pointer(psa.pvData))

	return Rect{
		Left:   int32(rectData[0]),
		Top:    int32(rectData[1]),
		Right:  int32(rectData[0] + rectData[2]),
		Bottom: int32(rectData[1] + rectData[3]),
	}
}

// GetElementIsEnabled 获取元素是否启用
func (ua *UIAutomationNative) GetElementIsEnabled(element *IUIAutomationElement) bool {
	var isEnabled int32

	ret, _, _ := syscall.Syscall(
		element.vtbl.CurrentIsEnabled,
		2,
		uintptr(unsafe.Pointer(element)),
		uintptr(unsafe.Pointer(&isEnabled)),
		0,
	)

	if ret != S_OK {
		return false
	}

	return isEnabled != 0
}

// GetElementIsOffscreen 获取元素是否离屏
func (ua *UIAutomationNative) GetElementIsOffscreen(element *IUIAutomationElement) bool {
	var isOffscreen int32

	ret, _, _ := syscall.Syscall(
		element.vtbl.CurrentIsOffscreen,
		2,
		uintptr(unsafe.Pointer(element)),
		uintptr(unsafe.Pointer(&isOffscreen)),
		0,
	)

	if ret != S_OK {
		return false
	}

	return isOffscreen != 0
}

// GetElementProcessId 获取元素进程 ID
func (ua *UIAutomationNative) GetElementProcessId(element *IUIAutomationElement) uint32 {
	var processId uint32

	ret, _, _ := syscall.Syscall(
		element.vtbl.CurrentProcessId,
		2,
		uintptr(unsafe.Pointer(element)),
		uintptr(unsafe.Pointer(&processId)),
		0,
	)

	if ret != S_OK {
		return 0
	}

	return processId
}

// GetElementNativeWindowHandle 获取元素窗口句柄
func (ua *UIAutomationNative) GetElementNativeWindowHandle(element *IUIAutomationElement) uintptr {
	var hwnd uintptr

	ret, _, _ := syscall.Syscall(
		element.vtbl.CurrentNativeWindowHandle,
		2,
		uintptr(unsafe.Pointer(element)),
		uintptr(unsafe.Pointer(&hwnd)),
		0,
	)

	if ret != S_OK {
		return 0
	}

	return hwnd
}

// GetFirstChild 获取第一个子元素
func (ua *UIAutomationNative) GetFirstChild(walker *IUIAutomationTreeWalker, element *IUIAutomationElement) (*IUIAutomationElement, error) {
	var pChild *IUIAutomationElement

	ret, _, _ := syscall.Syscall(
		walker.vtbl.GetFirstChildElement,
		3,
		uintptr(unsafe.Pointer(walker)),
		uintptr(unsafe.Pointer(element)),
		uintptr(unsafe.Pointer(&pChild)),
	)

	if ret != S_OK {
		// 返回值不是 S_OK 可能表示没有子元素，这不是错误
		return nil, nil
	}

	return pChild, nil
}

// GetNextSibling 获取下一个兄弟元素
func (ua *UIAutomationNative) GetNextSibling(walker *IUIAutomationTreeWalker, element *IUIAutomationElement) (*IUIAutomationElement, error) {
	var pSibling *IUIAutomationElement

	ret, _, _ := syscall.Syscall(
		walker.vtbl.GetNextSiblingElement,
		3,
		uintptr(unsafe.Pointer(walker)),
		uintptr(unsafe.Pointer(element)),
		uintptr(unsafe.Pointer(&pSibling)),
	)

	if ret != S_OK {
		// 返回值不是 S_OK 可能表示没有更多兄弟元素，这不是错误
		return nil, nil
	}

	return pSibling, nil
}

// ReleaseElement 释放元素
func (ua *UIAutomationNative) ReleaseElement(element *IUIAutomationElement) {
	if element != nil {
		ua.release((*IUnknown)(unsafe.Pointer(element)))
	}
}

// ReleaseWalker 释放遍历器
func (ua *UIAutomationNative) ReleaseWalker(walker *IUIAutomationTreeWalker) {
	if walker != nil {
		ua.release((*IUnknown)(unsafe.Pointer(walker)))
	}
}

// release 释放 COM 对象
func (ua *UIAutomationNative) release(obj *IUnknown) {
	if obj != nil && obj.vtbl != nil {
		syscall.Syscall(
			obj.vtbl.Release,
			1,
			uintptr(unsafe.Pointer(obj)),
			0,
			0,
		)
	}
}

// InvokeElement 调用元素的 Invoke 模式（模拟点击）
func (ua *UIAutomationNative) InvokeElement(element *IUIAutomationElement) error {
	// IUIAutomationInvokePattern GUID
	// {FB377FBE-8EA6-46D5-9C73-6499642D3059}
	var IID_IUIAutomationInvokePattern = GUID{
		Data1: 0xFB377FBE,
		Data2: 0x8EA6,
		Data3: 0x46D5,
		Data4: [8]byte{0x9C, 0x73, 0x64, 0x99, 0x64, 0x2D, 0x30, 0x59},
	}

	const UIA_InvokePatternId = 10000

	// IUIAutomationInvokePattern 接口
	type IUIAutomationInvokePattern struct {
		vtbl *struct {
			QueryInterface uintptr
			AddRef         uintptr
			Release        uintptr
			Invoke         uintptr
		}
	}

	var pPattern *IUIAutomationInvokePattern

	// 获取 Invoke Pattern
	ret, _, _ := syscall.Syscall6(
		element.vtbl.GetCurrentPatternAs,
		4,
		uintptr(unsafe.Pointer(element)),
		uintptr(UIA_InvokePatternId),
		uintptr(unsafe.Pointer(&IID_IUIAutomationInvokePattern)),
		uintptr(unsafe.Pointer(&pPattern)),
		0,
		0,
	)

	if ret != S_OK || pPattern == nil {
		return fmt.Errorf("元素不支持 Invoke 模式")
	}

	defer ua.release((*IUnknown)(unsafe.Pointer(pPattern)))

	// 调用 Invoke 方法
	ret, _, _ = syscall.Syscall(
		pPattern.vtbl.Invoke,
		1,
		uintptr(unsafe.Pointer(pPattern)),
		0,
		0,
	)

	if ret != S_OK {
		return fmt.Errorf("Invoke 调用失败: 0x%X", ret)
	}

	return nil
}
