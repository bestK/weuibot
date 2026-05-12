//go:build windows

package narrator

import (
	"testing"
	"time"
)

// TestNarratorLifecycle 测试讲述人的完整生命周期
func TestNarratorLifecycle(t *testing.T) {
	// 1. 检查初始状态
	if IsRunning() {
		t.Log("讲述人已在运行，先停止")
		if err := Stop(); err != nil {
			t.Fatalf("停止讲述人失败: %v", err)
		}
		time.Sleep(2 * time.Second)
	}

	// 2. 启动讲述人
	t.Log("启动讲述人...")
	if err := Start(); err != nil {
		t.Fatalf("启动讲述人失败: %v", err)
	}

	// 3. 等待启动完成
	time.Sleep(3 * time.Second)

	// 4. 验证运行状态
	if !IsRunning() {
		t.Fatal("讲述人应该在运行但检测到未运行")
	}
	t.Log("✓ 讲述人已启动")

	// 5. 等待 UI Automation 生效
	t.Log("等待 UI Automation 生效...")
	time.Sleep(5 * time.Second)

	// 6. 停止讲述人
	t.Log("停止讲述人...")
	if err := Stop(); err != nil {
		t.Fatalf("停止讲述人失败: %v", err)
	}

	// 7. 等待停止完成
	time.Sleep(2 * time.Second)

	// 8. 验证已停止
	if IsRunning() {
		t.Fatal("讲述人应该已停止但检测到仍在运行")
	}
	t.Log("✓ 讲述人已停止")
}

// TestStartNarrator 测试启动讲述人
func TestStartNarrator(t *testing.T) {
	// 如果已运行，先停止
	if IsRunning() {
		Stop()
		time.Sleep(2 * time.Second)
	}

	err := Start()
	if err != nil {
		t.Fatalf("启动讲述人失败: %v", err)
	}

	time.Sleep(3 * time.Second)

	if !IsRunning() {
		t.Fatal("讲述人启动后应该在运行")
	}

	// 清理
	Stop()
}

// TestStopNarrator 测试停止讲述人
func TestStopNarrator(t *testing.T) {
	// 确保讲述人在运行
	if !IsRunning() {
		Start()
		time.Sleep(3 * time.Second)
	}

	err := Stop()
	if err != nil {
		t.Fatalf("停止讲述人失败: %v", err)
	}

	time.Sleep(2 * time.Second)

	if IsRunning() {
		t.Fatal("讲述人停止后不应该在运行")
	}
}

// TestIsRunning 测试运行状态检测
func TestIsRunning(t *testing.T) {
	// 测试停止状态
	if IsRunning() {
		Stop()
		time.Sleep(2 * time.Second)
	}

	if IsRunning() {
		t.Fatal("讲述人未运行时 IsRunning() 应返回 false")
	}

	// 测试运行状态
	Start()
	time.Sleep(3 * time.Second)

	if !IsRunning() {
		t.Fatal("讲述人运行时 IsRunning() 应返回 true")
	}

	// 清理
	Stop()
}

// TestUnlockWeChatUI 测试解锁微信 UI 控件
func TestUnlockWeChatUI(t *testing.T) {
	t.Log("开始解锁微信 UI 控件...")

	// 1. 检查微信是否运行
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// 2. 启动讲述人触发 UI Automation
	err := UnlockWeChatUI()
	if err != nil {
		t.Fatalf("解锁微信 UI 失败: %v", err)
	}

	t.Log("✓ 微信 UI 解锁完成")
}

// TestAutoUnlockWithRetry 测试自动解锁（带重试）
func TestAutoUnlockWithRetry(t *testing.T) {
	if !IsWeChatRunning() {
		t.Skip("微信未运行，跳过测试")
	}

	// 测试带重试的解锁
	err := UnlockWeChatUIWithRetry(3, 5*time.Second)
	if err != nil {
		t.Fatalf("自动解锁失败: %v", err)
	}

	t.Log("✓ 自动解锁成功")
}

// BenchmarkStartStop 性能测试：启动停止讲述人
func BenchmarkStartStop(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Start()
		time.Sleep(2 * time.Second)
		Stop()
		time.Sleep(1 * time.Second)
	}
}

// TestGetNarratorPID 测试获取讲述人进程 ID
func TestGetNarratorPID(t *testing.T) {
	// 确保讲述人未运行
	if IsRunning() {
		Stop()
		time.Sleep(2 * time.Second)
	}

	// 未运行时应返回 0
	pid := GetNarratorPID()
	if pid != 0 {
		t.Fatalf("讲述人未运行时 PID 应为 0，实际为 %d", pid)
	}

	// 启动后应返回有效 PID
	Start()
	time.Sleep(3 * time.Second)

	pid = GetNarratorPID()
	if pid == 0 {
		t.Fatal("讲述人运行时应返回有效 PID")
	}
	t.Logf("讲述人 PID: %d", pid)

	// 清理
	Stop()
}
