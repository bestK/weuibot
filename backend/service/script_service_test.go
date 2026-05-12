package service

import (
	"context"
	"fmt"
	"log"
	"testing"
	"time"
)

func TestSendText(t *testing.T) {
	// 初始化 AHK 服务
	s := NewScriptService()

	ctx := context.Background()
	err := s.Startup(ctx)
	if err != nil {
		t.Fatalf("启动 AHK 服务失败: %v", err)
	}
	defer s.Shutdown()

	log.Println("🚀 开始测试 SendText...")

	// 准备参数
	targetContact := "momo"
	message := "这是一条来自 Go 测试类的测试消息"

	// 调用 CallFuncSync
	// 参数顺序对应 main.ahk 中的 SendText(targetContact, message)
	result, err := s.CallFuncSync("SendText", []interface{}{targetContact, message})
	if err != nil {
		t.Errorf("调用 SendText 失败: %v", err)
		return
	}

	fmt.Printf("✅ AHK 返回结果: %+v\n", result)

	// 给一点时间观察（如果需要）
	time.Sleep(1 * time.Second)
}
