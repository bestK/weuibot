# Narrator Package

Windows 讲述人自动化控制包，用于解锁微信 UI Automation 控件访问。

## 功能

- ✅ 启动/停止 Windows 讲述人
- ✅ 检测讲述人运行状态
- ✅ 自动解锁微信 UI 控件
- ✅ 带重试机制的解锁
- ✅ 后台监控微信启动并自动解锁
- ✅ 获取微信窗口句柄
- ✅ 将微信窗口置于前台

## 原理

Windows 可访问性 API（UI Automation）在讲述人激活时会强制应用程序暴露所有 UI 元素信息。微信在检测到讲述人后会解除控件屏蔽，且此状态会被缓存——频繁执行上述操作后，后续启动微信将不再需要讲述人。

## 使用示例

### 基本用法

```go
package main

import (
    "fmt"
    "github.com/bestk/weuibot/pkg/narrator"
)

func main() {
    // 检查微信是否运行
    if !narrator.IsWeChatRunning() {
        fmt.Println("微信未运行")
        return
    }

    // 解锁微信 UI 控件
    if err := narrator.UnlockWeChatUI(); err != nil {
        fmt.Printf("解锁失败: %v\n", err)
        return
    }

    fmt.Println("微信 UI 解锁成功")
}
```

### 带重试的解锁

```go
import (
    "time"
    "github.com/bestk/weuibot/pkg/narrator"
)

// 最多重试 3 次，每次间隔 5 秒
err := narrator.UnlockWeChatUIWithRetry(3, 5*time.Second)
if err != nil {
    fmt.Printf("解锁失败: %v\n", err)
}
```

### 后台自动监控

```go
import (
    "github.com/bestk/weuibot/pkg/narrator"
)

func main() {
    stopChan := make(chan struct{})
    
    // 启动后台监控
    go narrator.AutoUnlockOnWeChatStart(stopChan)
    
    // 程序运行...
    
    // 停止监控
    close(stopChan)
}
```

### 手动控制讲述人

```go
import (
    "time"
    "github.com/bestk/weuibot/pkg/narrator"
)

// 启动讲述人
if err := narrator.Start(); err != nil {
    fmt.Printf("启动失败: %v\n", err)
    return
}

// 检查运行状态
if narrator.IsRunning() {
    fmt.Println("讲述人正在运行")
}

// 获取进程 ID
pid := narrator.GetNarratorPID()
fmt.Printf("讲述人 PID: %d\n", pid)

// 等待一段时间
time.Sleep(5 * time.Second)

// 停止讲述人
if err := narrator.Stop(); err != nil {
    fmt.Printf("停止失败: %v\n", err)
}
```

### 微信窗口操作

```go
import (
    "github.com/bestk/weuibot/pkg/narrator"
)

// 获取微信窗口句柄
hwnd, err := narrator.GetWeChatWindowHandle()
if err != nil {
    fmt.Printf("获取窗口句柄失败: %v\n", err)
    return
}

// 将微信窗口置于前台
if err := narrator.FocusWeChatWindow(); err != nil {
    fmt.Printf("置于前台失败: %v\n", err)
}
```

## API 文档

### 核心函数

#### `Start() error`
启动 Windows 讲述人。如果讲述人已在运行，返回错误。

#### `Stop() error`
停止 Windows 讲述人。如果讲述人未运行，直接返回 nil。

#### `IsRunning() bool`
检查讲述人是否正在运行。

#### `IsWeChatRunning() bool`
检查微信是否正在运行。

#### `GetNarratorPID() uint32`
获取讲述人进程 ID。如果未运行，返回 0。

### 解锁函数

#### `UnlockWeChatUI() error`
解锁微信 UI 控件。通过启动讲述人触发 UI Automation，等待 5 秒后停止讲述人。

**流程：**
1. 检查微信是否运行
2. 启动讲述人
3. 等待 5 秒（UI Automation 生效）
4. 停止讲述人

#### `UnlockWeChatUIWithRetry(maxRetries int, retryDelay time.Duration) error`
带重试机制的解锁。

**参数：**
- `maxRetries`: 最大重试次数
- `retryDelay`: 重试间隔时间

### 监控函数

#### `AutoUnlockOnWeChatStart(stopChan <-chan struct{})`
后台监控微信启动并自动解锁。每 5 秒检查一次微信运行状态，检测到微信从未运行变为运行时，自动执行解锁操作。

**参数：**
- `stopChan`: 停止信号通道

### 窗口操作函数

#### `GetWeChatWindowHandle() (windows.HWND, error)`
获取微信主窗口句柄。

**查找策略：**
1. 通过窗口类名 `WeChatMainWndForPC` 查找
2. 如果失败，通过窗口标题 `微信` 查找

#### `FocusWeChatWindow() error`
将微信窗口置于前台。如果窗口最小化，会先恢复窗口。

## 测试

运行所有测试：

```bash
go test -v ./pkg/narrator
```

运行特定测试：

```bash
# 测试生命周期
go test -v ./pkg/narrator -run TestNarratorLifecycle

# 测试解锁功能
go test -v ./pkg/narrator -run TestUnlockWeChatUI

# 测试进程 ID 获取
go test -v ./pkg/narrator -run TestGetNarratorPID
```

## 注意事项

1. **权限要求**：需要管理员权限来启动/停止讲述人
2. **微信版本**：适用于 Windows 微信客户端
3. **缓存机制**：解锁状态会被微信缓存，频繁解锁后可能不再需要讲述人
4. **性能影响**：讲述人启动需要 2-3 秒，解锁完整流程约 10 秒
5. **并发安全**：不支持并发调用，建议使用互斥锁保护

## 依赖

- `golang.org/x/sys/windows` - Windows API 调用

## 许可证

MIT
