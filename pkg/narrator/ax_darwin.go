//go:build darwin

package narrator

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework ApplicationServices -framework CoreFoundation -framework AppKit

#include <ApplicationServices/ApplicationServices.h>
#include <CoreFoundation/CoreFoundation.h>
#include <AppKit/AppKit.h>

// 查找微信进程 PID
static pid_t findWeChatPID() {
    NSArray *apps = [[NSWorkspace sharedWorkspace] runningApplications];
    for (NSRunningApplication *app in apps) {
        if ([[app bundleIdentifier] isEqualToString:@"com.tencent.xinWeChat"] ||
            [[app localizedName] isEqualToString:@"微信"] ||
            [[app localizedName] isEqualToString:@"WeChat"]) {
            return [app processIdentifier];
        }
    }
    return 0;
}

// 激活微信窗口
static int activateWeChat(pid_t pid) {
    NSRunningApplication *app = [NSRunningApplication runningApplicationWithProcessIdentifier:pid];
    if (app == nil) return 0;
    [app activateWithOptions:NSApplicationActivateIgnoringOtherApps];
    return 1;
}

// 鼠标点击
static void mouseClick(float x, float y) {
    CGPoint point = CGPointMake(x, y);
    CGEventRef mouseDown = CGEventCreateMouseEvent(NULL, kCGEventLeftMouseDown, point, kCGMouseButtonLeft);
    CGEventRef mouseUp = CGEventCreateMouseEvent(NULL, kCGEventLeftMouseUp, point, kCGMouseButtonLeft);
    CGEventPost(kCGHIDEventTap, mouseDown);
    usleep(50000); // 50ms
    CGEventPost(kCGHIDEventTap, mouseUp);
    CFRelease(mouseDown);
    CFRelease(mouseUp);
}

// 获取 AX 属性字符串值
static CFStringRef getAXStringAttribute(AXUIElementRef element, CFStringRef attribute) {
    CFTypeRef value = NULL;
    AXError err = AXUIElementCopyAttributeValue(element, attribute, &value);
    if (err != kAXErrorSuccess || value == NULL) return NULL;
    if (CFGetTypeID(value) != CFStringGetTypeID()) {
        CFRelease(value);
        return NULL;
    }
    return (CFStringRef)value;
}

// 获取 AX 子元素
static CFArrayRef getAXChildren(AXUIElementRef element) {
    CFTypeRef value = NULL;
    AXError err = AXUIElementCopyAttributeValue(element, kAXChildrenAttribute, &value);
    if (err != kAXErrorSuccess || value == NULL) return NULL;
    if (CFGetTypeID(value) != CFArrayGetTypeID()) {
        CFRelease(value);
        return NULL;
    }
    return (CFArrayRef)value;
}

// 获取 AX 元素位置和大小
static int getAXFrame(AXUIElementRef element, float *x, float *y, float *w, float *h) {
    CFTypeRef posValue = NULL;
    CFTypeRef sizeValue = NULL;

    AXError err = AXUIElementCopyAttributeValue(element, kAXPositionAttribute, &posValue);
    if (err != kAXErrorSuccess || posValue == NULL) return 0;

    err = AXUIElementCopyAttributeValue(element, kAXSizeAttribute, &sizeValue);
    if (err != kAXErrorSuccess || sizeValue == NULL) {
        CFRelease(posValue);
        return 0;
    }

    CGPoint pos;
    CGSize size;
    AXValueGetValue(posValue, kAXValueCGPointType, &pos);
    AXValueGetValue(sizeValue, kAXValueCGSizeType, &size);

    *x = pos.x;
    *y = pos.y;
    *w = size.width;
    *h = size.height;

    CFRelease(posValue);
    CFRelease(sizeValue);
    return 1;
}

// 获取 AX 角色
static CFStringRef getAXRole(AXUIElementRef element) {
    return getAXStringAttribute(element, kAXRoleAttribute);
}

// 获取 AX 标题
static CFStringRef getAXTitle(AXUIElementRef element) {
    return getAXStringAttribute(element, kAXTitleAttribute);
}

// 获取 AX 值
static CFStringRef getAXValue(AXUIElementRef element) {
    CFTypeRef value = NULL;
    AXError err = AXUIElementCopyAttributeValue(element, kAXValueAttribute, &value);
    if (err != kAXErrorSuccess || value == NULL) return NULL;
    if (CFGetTypeID(value) == CFStringGetTypeID()) {
        return (CFStringRef)value;
    }
    CFRelease(value);
    return NULL;
}

// 检查辅助功能权限
static int checkAccessibilityPermission() {
    return AXIsProcessTrusted();
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

// isWeChatRunningDarwin 检查微信是否在运行
func isWeChatRunningDarwin() bool {
	pid := C.findWeChatPID()
	return pid != 0
}

// findWeChatWindowDarwin 查找微信窗口（返回 PID 作为标识）
func findWeChatWindowDarwin() (uintptr, error) {
	pid := C.findWeChatPID()
	if pid == 0 {
		return 0, fmt.Errorf("未找到微信进程")
	}
	return uintptr(pid), nil
}

// focusWeChatWindowDarwin 激活微信窗口
func focusWeChatWindowDarwin() error {
	pid := C.findWeChatPID()
	if pid == 0 {
		return fmt.Errorf("未找到微信进程")
	}
	ret := C.activateWeChat(pid)
	if ret == 0 {
		return fmt.Errorf("激活微信窗口失败")
	}
	return nil
}

// clickElementDarwin 点击元素
func clickElementDarwin(element *UIElement) error {
	if element == nil {
		return fmt.Errorf("元素为空")
	}
	rect := element.BoundingRect
	centerX := float32(rect.Left+rect.Right) / 2
	centerY := float32(rect.Top+rect.Bottom) / 2
	C.mouseClick(C.float(centerX), C.float(centerY))
	return nil
}

// clickSessionByNameDarwin 通过名称点击会话
func clickSessionByNameDarwin(sessionName string) error {
	if !C.checkAccessibilityPermission() {
		return fmt.Errorf("需要辅助功能权限：请在 系统设置 -> 隐私与安全性 -> 辅助功能 中授权本应用")
	}

	pid := C.findWeChatPID()
	if pid == 0 {
		return fmt.Errorf("未找到微信进程")
	}

	// 激活微信
	C.activateWeChat(pid)

	// 获取 UI 树并查找会话
	tree, err := getUITreeDarwin(&UITreeOptions{MaxDepth: 10})
	if err != nil {
		return fmt.Errorf("获取 UI 树失败: %w", err)
	}

	target := FindElementByName(tree, sessionName)
	if target == nil {
		return fmt.Errorf("未找到会话: %s", sessionName)
	}

	return clickElementDarwin(target)
}

// getUITreeDarwin 获取微信 UI 树
func getUITreeDarwin(options *UITreeOptions) (*UIElement, error) {
	if options == nil {
		options = &UITreeOptions{MaxDepth: 10}
	}

	if !C.checkAccessibilityPermission() {
		return nil, fmt.Errorf("需要辅助功能权限")
	}

	pid := C.findWeChatPID()
	if pid == 0 {
		return nil, fmt.Errorf("未找到微信进程")
	}

	app := C.AXUIElementCreateApplication(pid)
	if app == nil {
		return nil, fmt.Errorf("无法创建 AXUIElement")
	}
	defer C.CFRelease(C.CFTypeRef(app))

	root := &UIElement{}
	traverseAXElement(app, root, 0, options.MaxDepth)
	return root, nil
}

// traverseAXElement 递归遍历 AX 元素树
func traverseAXElement(element C.AXUIElementRef, parent *UIElement, depth, maxDepth int) {
	if depth >= maxDepth {
		return
	}

	// 获取角色
	role := C.getAXRole(element)
	if role != nil {
		parent.ControlType = cfStringToGo(role)
		C.CFRelease(C.CFTypeRef(role))
	}

	// 获取标题
	title := C.getAXTitle(element)
	if title != nil {
		parent.Name = cfStringToGo(title)
		C.CFRelease(C.CFTypeRef(title))
	}

	// 获取值（作为备用名称）
	if parent.Name == "" {
		val := C.getAXValue(element)
		if val != nil {
			parent.Name = cfStringToGo(val)
			C.CFRelease(C.CFTypeRef(val))
		}
	}

	// 获取位置和大小
	var x, y, w, h C.float
	if C.getAXFrame(element, &x, &y, &w, &h) != 0 {
		parent.BoundingRect = Rect{
			Left:   int32(x),
			Top:    int32(y),
			Right:  int32(x + w),
			Bottom: int32(y + h),
		}
	}

	parent.IsEnabled = true

	// 获取子元素
	children := C.getAXChildren(element)
	if children == nil {
		return
	}
	defer C.CFRelease(C.CFTypeRef(children))

	count := C.CFArrayGetCount(children)
	for i := C.CFIndex(0); i < count; i++ {
		childRef := C.CFArrayGetValueAtIndex(children, i)
		child := C.AXUIElementRef(childRef)

		childElement := &UIElement{}
		traverseAXElement(child, childElement, depth+1, maxDepth)

		if childElement.Name != "" || childElement.ControlType != "" || len(childElement.Children) > 0 {
			parent.Children = append(parent.Children, childElement)
		}
	}
}

// cfStringToGo 将 CFStringRef 转换为 Go string
func cfStringToGo(ref C.CFStringRef) string {
	if ref == nil {
		return ""
	}
	cstr := C.CFStringGetCStringPtr(ref, C.kCFStringEncodingUTF8)
	if cstr != nil {
		return C.GoString(cstr)
	}
	// fallback: 使用缓冲区
	length := C.CFStringGetLength(ref)
	maxSize := C.CFStringGetMaximumSizeForEncoding(length, C.kCFStringEncodingUTF8) + 1
	buf := C.malloc(C.size_t(maxSize))
	defer C.free(buf)
	if C.CFStringGetCString(ref, (*C.char)(buf), maxSize, C.kCFStringEncodingUTF8) != 0 {
		return C.GoString((*C.char)(buf))
	}
	return ""
}

// CheckAccessibilityPermission 检查辅助功能权限（供外部调用）
func CheckAccessibilityPermission() bool {
	return C.checkAccessibilityPermission() != 0
}

// 确保 unsafe 被使用
var _ = unsafe.Pointer(nil)