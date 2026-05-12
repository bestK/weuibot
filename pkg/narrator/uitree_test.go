//go:build windows

package narrator

import (
	"strings"
	"testing"
	"time"
)

// TestGetWeChatUITree 测试获取微信 UI 树
func TestGetWeChatUITree(t *testing.T) {
	// 检查微信是否运行
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// 先停止讲述人（如果正在运行）
	if IsRunning() {
		t.Log("停止已运行的讲述人...")
		if err := Stop(); err != nil {
			t.Logf("停止讲述人失败: %v", err)
		}
		time.Sleep(2 * time.Second)
	}

	// 解锁微信 UI
	t.Log("解锁微信 UI...")
	if err := UnlockWeChatUI(); err != nil {
		t.Fatalf("解锁失败: %v", err)
	}

	// 等待 UI Automation 完全生效
	time.Sleep(2 * time.Second)

	// 获取 UI 树
	t.Log("获取微信 UI 树...")
	tree, err := GetWeChatUITree(&UITreeOptions{
		MaxDepth:      5,
		IncludeHidden: false,
	})

	if err != nil {
		t.Fatalf("获取 UI 树失败: %v", err)
	}

	if tree == nil {
		t.Fatal("UI 树为空")
	}

	// 验证根元素
	t.Logf("根元素: %s (类型: %s)", tree.Name, tree.ControlType)
	if tree.ClassName == "" && tree.ControlType == "" {
		t.Error("根元素缺少基本属性")
	}

	// 统计元素数量
	count := CountElements(tree)
	t.Logf("UI 树包含 %d 个元素", count)

	if count < 2 {
		t.Error("UI 树元素数量异常少")
	}

	// 验证子元素
	if len(tree.Children) == 0 {
		t.Error("根元素没有子元素")
	}

	t.Logf("✓ 成功获取 UI 树，包含 %d 个子元素", len(tree.Children))
}

// TestGetWeChatUITreeSimple 测试获取简化的 UI 树
func TestGetWeChatUITreeSimple(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// 先停止讲述人（如果正在运行）
	if IsRunning() {
		// t.Log("停止已运行的讲述人...")
		// if err := Stop(); err != nil {
		// 	t.Logf("停止讲述人失败: %v", err)
		// }
		// time.Sleep(2 * time.Second)
	}

	// 解锁微信 UI
	// if err := UnlockWeChatUI(); err != nil {
	// 	t.Fatalf("解锁失败: %v", err)
	// }

	time.Sleep(2 * time.Second)

	// 获取简化的 UI 树
	t.Log("获取简化的 UI 树...")
	treeStr, err := GetWeChatUITreeSimple()
	if err != nil {
		t.Fatalf("获取失败: %v", err)
	}

	if treeStr == "" {
		t.Fatal("UI 树字符串为空")
	}

	// 验证输出格式
	lines := strings.Split(treeStr, "\n")
	t.Logf("UI 树包含 %d 行", len(lines))

	if len(lines) < 5 {
		t.Error("UI 树行数异常少")
	}

	// 打印前 20 行
	t.Log("UI 树结构（前 20 行）:")
	for i, line := range lines {
		if i >= 20 {
			break
		}
		t.Log(line)
	}

	t.Log("✓ 成功获取简化 UI 树")
}

// TestFindElementByName 测试按名称查找元素
func TestFindElementByName(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// 解锁并获取 UI 树
	if err := UnlockWeChatUI(); err != nil {
		t.Fatalf("解锁失败: %v", err)
	}
	time.Sleep(2 * time.Second)

	tree, err := GetWeChatUITree(&UITreeOptions{
		MaxDepth:      8,
		IncludeHidden: false,
	})
	if err != nil {
		t.Fatalf("获取 UI 树失败: %v", err)
	}

	// 查找常见元素（微信窗口标题）
	searchNames := []string{"微信", "WeChat", "聊天", "通讯录", "搜索"}

	for _, name := range searchNames {
		t.Logf("查找元素: %s", name)
		element := FindElementByName(tree, name)
		if element != nil {
			t.Logf("✓ 找到元素: %s (类型: %s, 类名: %s)",
				element.Name, element.ControlType, element.ClassName)
		} else {
			t.Logf("未找到元素: %s", name)
		}
	}
}

// TestFindElementByClassName 测试按类名查找元素
func TestFindElementByClassName(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// 解锁并获取 UI 树
	if err := UnlockWeChatUI(); err != nil {
		t.Fatalf("解锁失败: %v", err)
	}
	time.Sleep(2 * time.Second)

	tree, err := GetWeChatUITree(&UITreeOptions{
		MaxDepth:      8,
		IncludeHidden: false,
	})
	if err != nil {
		t.Fatalf("获取 UI 树失败: %v", err)
	}

	// 查找常见类名
	searchClasses := []string{"Button", "Edit", "List", "Text"}

	for _, className := range searchClasses {
		t.Logf("查找类名: %s", className)
		element := FindElementByClassName(tree, className)
		if element != nil {
			t.Logf("✓ 找到元素: %s (类型: %s, 名称: %s)",
				element.ClassName, element.ControlType, element.Name)
		} else {
			t.Logf("未找到类名: %s", className)
		}
	}
}

// TestUITreeWithDifferentDepths 测试不同深度的 UI 树
func TestUITreeWithDifferentDepths(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// 解锁微信 UI
	if err := UnlockWeChatUI(); err != nil {
		t.Fatalf("解锁失败: %v", err)
	}
	time.Sleep(2 * time.Second)

	depths := []int{1, 3, 5, 8}

	for _, depth := range depths {
		t.Logf("测试深度: %d", depth)

		tree, err := GetWeChatUITree(&UITreeOptions{
			MaxDepth:      depth,
			IncludeHidden: false,
		})

		if err != nil {
			t.Errorf("深度 %d 获取失败: %v", depth, err)
			continue
		}

		count := CountElements(tree)
		t.Logf("深度 %d: %d 个元素", depth, count)

		if count == 0 {
			t.Errorf("深度 %d 元素数量为 0", depth)
		}
	}
}

// TestUITreeWithHiddenElements 测试包含隐藏元素的 UI 树
func TestUITreeWithHiddenElements(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// 解锁微信 UI
	if err := UnlockWeChatUI(); err != nil {
		t.Fatalf("解锁失败: %v", err)
	}
	time.Sleep(2 * time.Second)

	// 不包含隐藏元素
	t.Log("获取 UI 树（不包含隐藏元素）...")
	tree1, err := GetWeChatUITree(&UITreeOptions{
		MaxDepth:      5,
		IncludeHidden: false,
	})
	if err != nil {
		t.Fatalf("获取失败: %v", err)
	}
	count1 := CountElements(tree1)

	// 包含隐藏元素
	t.Log("获取 UI 树（包含隐藏元素）...")
	tree2, err := GetWeChatUITree(&UITreeOptions{
		MaxDepth:      5,
		IncludeHidden: true,
	})
	if err != nil {
		t.Fatalf("获取失败: %v", err)
	}
	count2 := CountElements(tree2)

	t.Logf("不包含隐藏元素: %d 个", count1)
	t.Logf("包含隐藏元素: %d 个", count2)

	if count2 < count1 {
		t.Error("包含隐藏元素的数量应该 >= 不包含隐藏元素的数量")
	}
}

// TestCountElements 测试元素计数
func TestCountElements(t *testing.T) {
	// 创建测试树
	root := &UIElement{
		Name: "Root",
		Children: []*UIElement{
			{Name: "Child1"},
			{
				Name: "Child2",
				Children: []*UIElement{
					{Name: "Grandchild1"},
					{Name: "Grandchild2"},
				},
			},
		},
	}

	count := CountElements(root)
	expected := 5 // Root + Child1 + Child2 + Grandchild1 + Grandchild2

	if count != expected {
		t.Errorf("元素计数错误: 期望 %d, 实际 %d", expected, count)
	}

	t.Logf("✓ 元素计数正确: %d", count)
}

// TestGetElementPath 测试获取元素路径
func TestGetElementPath(t *testing.T) {
	// 创建测试树
	grandchild := &UIElement{Name: "Grandchild"}
	child := &UIElement{
		Name:     "Child",
		Children: []*UIElement{grandchild},
	}
	root := &UIElement{
		Name:     "Root",
		Children: []*UIElement{child},
	}

	path := GetElementPath(root, grandchild)
	expected := []string{"Root", "Child", "Grandchild"}

	if len(path) != len(expected) {
		t.Fatalf("路径长度错误: 期望 %d, 实际 %d", len(expected), len(path))
	}

	for i, name := range expected {
		if path[i] != name {
			t.Errorf("路径[%d]错误: 期望 %s, 实际 %s", i, name, path[i])
		}
	}

	t.Logf("✓ 元素路径正确: %v", path)
}

// BenchmarkGetWeChatUITree 性能测试：获取 UI 树
func BenchmarkGetWeChatUITree(b *testing.B) {
	if !IsWeChatRunning() {
		b.Skip("微信未运行，跳过测试")
	}

	// 解锁微信 UI
	UnlockWeChatUI()
	time.Sleep(2 * time.Second)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := GetWeChatUITree(&UITreeOptions{
			MaxDepth:      5,
			IncludeHidden: false,
		})
		if err != nil {
			b.Fatalf("获取失败: %v", err)
		}
	}
}
