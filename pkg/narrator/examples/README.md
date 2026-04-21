# Narrator UI Tree Examples

微信 UI 树获取和操作示例程序。

## 编译说明

每个 `.go` 文件都是独立的程序，需要单独编译：

```bash
# 编译解锁工具
go build -o unlock_wechat.exe unlock_wechat.go

# 编译自动监控工具
go build -o auto_monitor.exe auto_monitor.go

# 编译 UI 树查看工具
go build -o view_uitree.exe view_uitree.go
```

## 程序说明

### 1. unlock_wechat.exe - 手动解锁工具

手动触发微信 UI 解锁，显示详细步骤。

**功能：**
- 检查微信运行状态
- 启动讲述人
- 等待 UI Automation 生效
- 停止讲述人

**使用：**
```bash
./unlock_wechat.exe
```

### 2. auto_monitor.exe - 自动监控工具

后台监控微信启动，自动解锁 UI 控件。

**功能：**
- 每 5 秒检查微信状态
- 检测到微信启动时自动解锁
- 显示实时日志
- Ctrl+C 停止监控

**使用：**
```bash
./auto_monitor.exe
```

### 3. view_uitree.exe - UI 树查看工具

获取并显示微信的完整 UI 树结构。

**功能：**
- 自动解锁微信 UI
- 获取 UI 树结构（最大深度 8 层）
- 显示元素统计信息
- 保存 UI 树到文件
- 查找常见元素

**使用：**
```bash
./view_uitree.exe
```

**输出文件：**
- `wechat_ui_tree.txt` - 完整的 UI 树结构

## 注意事项

1. **管理员权限**：需要管理员权限运行（启动讲述人需要）
2. **微信状态**：微信必须处于登录状态
3. **窗口状态**：建议微信窗口不要最小化
4. **执行时间**：解锁过程约需 10 秒
5. **COM 初始化**：程序会自动初始化 COM 接口

## 示例输出

### unlock_wechat.exe
```
=== 微信 UI 自动解锁工具 ===

检查微信运行状态... ✓ 微信正在运行
检查讲述人状态... ✓ 讲述人未运行

开始解锁微信 UI 控件...
步骤 1/3: 启动讲述人...
✓ 讲述人已启动
步骤 2/3: 等待 UI Automation 生效 (5秒)...
  5...
  4...
  3...
  2...
  1...
✓ UI Automation 已生效
步骤 3/3: 停止讲述人...
✓ 讲述人已停止

✅ 微信 UI 解锁完成！
```

### view_uitree.exe
```
=== 微信 UI 树查看工具 ===

检查微信运行状态... ✓ 微信正在运行
解锁微信 UI 控件... ✓ 解锁成功

正在获取微信 UI 树结构...

✅ 成功获取 UI 树！
- 总元素数: 245
- 根元素: 微信
- 控件类型: Window
- 类名: WeChatMainWndForPC
- 子元素数: 3

=== UI 树结构 ===
[Window] 微信 (class: WeChatMainWndForPC)
  [Pane]  (class: Chrome_RenderWidgetHostHWND)
    [Button] 聊天
    [Button] 通讯录
    [Button] 发现
    [Button] 我
    [Edit] 搜索 (id: search_input)
    ...

✓ UI 树已保存到: wechat_ui_tree.txt

=== 查找常见元素 ===
✓ 找到 [微信]: 微信 (类型: Window)
✓ 找到 [聊天]: 聊天 (类型: Button)
✓ 找到 [通讯录]: 通讯录 (类型: Button)
✓ 找到 [发现]: 发现 (类型: Button)
✓ 找到 [我]: 我 (类型: Button)
```

## 故障排除

### 问题：程序无法启动
- 确保以管理员权限运行
- 检查是否安装了 Go 运行时依赖

### 问题：获取 UI 树失败
- 确保微信已登录
- 尝试重新解锁：运行 `unlock_wechat.exe`
- 检查微信版本是否支持

### 问题：找不到元素
- 增加 UI 树深度（修改 `MaxDepth` 参数）
- 检查元素名称是否正确
- 尝试使用类名查找

## 开发说明

这些示例程序展示了如何使用 `narrator` 包的核心功能：

```go
// 解锁微信 UI
narrator.UnlockWeChatUI()

// 获取 UI 树
tree, err := narrator.GetWeChatUITree(&narrator.UITreeOptions{
    MaxDepth:      8,
    IncludeHidden: false,
})

// 查找元素
element := narrator.FindElementByName(tree, "聊天")

// 统计元素
count := narrator.CountElements(tree)
```

更多 API 文档请参考 [pkg/narrator/README.md](../README.md)
