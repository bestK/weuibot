package main

import (
	"context"
	"embed"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/bestk/weuibot/service"
)

//go:embed plugins/autohotkey/scripts/*
var embedScripts embed.FS

func main() {
	// 初始化 AHK 服务
	ahkSvc := service.NewAhkService(embedScripts)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := ahkSvc.Startup(ctx); err != nil {
		log.Fatalf("启动 AHK 服务失败: %v", err)
	}

	// 启动 HTTP 服务
	httpServer := service.NewHttpServer(ahkSvc, 3000)

	go func() {
		log.Println("正在启动 HTTP 服务 :3000 ...")
		if err := httpServer.Start(); err != nil {
			log.Fatalf("HTTP 服务启动失败: %v", err)
		}
	}()

	// 优雅退出
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("正在关闭服务...")
	// 这里可以添加清理逻辑
}
