//go:build windows

package narrator

// traverseUIElementNative 遍历 UI 元素树（原生实现）
func traverseUIElementNative(ua *UIAutomationNative, walker *IUIAutomationTreeWalker, element *IUIAutomationElement, parent *UIElement, depth int, options *UITreeOptions) error {
	if element == nil {
		return nil
	}

	// 检查深度限制
	if options.MaxDepth > 0 && depth >= options.MaxDepth {
		return nil
	}

	// 获取元素属性
	parent.Name = ua.GetElementName(element)
	parent.ClassName = ua.GetElementClassName(element)
	controlType := ua.GetElementControlType(element)
	parent.ControlType = GetControlTypeName(int(controlType))
	parent.AutomationId = ua.GetElementAutomationId(element)
	parent.BoundingRect = ua.GetElementBoundingRect(element)
	parent.IsEnabled = ua.GetElementIsEnabled(element)
	parent.IsOffscreen = ua.GetElementIsOffscreen(element)
	parent.ProcessId = ua.GetElementProcessId(element)
	parent.NativeHandle = ua.GetElementNativeWindowHandle(element)

	// 获取第一个子元素
	child, err := ua.GetFirstChild(walker, element)
	if err != nil {
		// 没有子元素不是错误
		return nil
	}

	if child == nil {
		return nil
	}

	// 遍历所有子元素
	currentChild := child
	for currentChild != nil {
		childElement := &UIElement{}

		// 递归遍历子元素
		if err := traverseUIElementNative(ua, walker, currentChild, childElement, depth+1, options); err == nil {
			// 只添加非空的子元素
			if childElement.Name != "" || childElement.ClassName != "" || len(childElement.Children) > 0 {
				parent.Children = append(parent.Children, childElement)
			}
		}

		// 获取下一个兄弟元素
		nextSibling, err := ua.GetNextSibling(walker, currentChild)

		// 释放当前子元素
		ua.ReleaseElement(currentChild)

		if err != nil || nextSibling == nil {
			break
		}

		currentChild = nextSibling
	}

	return nil
}
