package app

import (
	"context"
	"embed"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/bestk/weuibot/backend"
	"github.com/bestk/weuibot/backend/config"
	"github.com/bestk/weuibot/backend/service"
	"github.com/bestk/weuibot/pkg/logger"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// WailsApp Wails 跨平台 GUI 应用
type WailsApp struct {
	ctx           context.Context
	cfg           *config.Config
	scriptService *service.ScriptService
	httpServer    *backend.HTTPServer
	running       bool
	mu            sync.Mutex
	logs          []string
	assets        embed.FS
}

// NewWailsApp 创建 Wails 应用实例
func NewWailsApp() *WailsApp {
	return &WailsApp{
		logs: make([]string, 0, 500),
	}
}

// startup Wails 生命周期回调
func (a *WailsApp) startup(ctx context.Context) {
	a.ctx = ctx

	cfg, err := config.Load("config.yaml")
	if err != nil {
		logger.Error().Err(err).Msg("加载配置失败")
		return
	}
	a.cfg = cfg
	logger.Init(cfg.Log)

	// 注册日志 hook，推送到前端
	logger.AddHook(func(level, msg string) {
		ts := time.Now().Format("15:04:05")
		line := fmt.Sprintf("[%s] [%s] %s", ts, level, msg)
		runtime.EventsEmit(ctx, "log", line)
	})

	logger.Info().Msg("Wails GUI 已启动")
}

// shutdown Wails 生命周期回调
func (a *WailsApp) shutdown(ctx context.Context) {
	a.StopService()
}

// --- 暴露给前端的方法 ---

// StartService 启动后端服务
func (a *WailsApp) StartService() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.running {
		return fmt.Errorf("服务已在运行")
	}

	a.scriptService = service.NewScriptService()
	svcCtx := context.Background()
	if err := a.scriptService.Startup(svcCtx); err != nil {
		return fmt.Errorf("启动脚本服务失败: %v", err)
	}

	a.httpServer = backend.NewHTTPServer(a.scriptService, a.cfg)
	go func() {
		if err := a.httpServer.Start(); err != nil && !strings.Contains(err.Error(), "Server closed") {
			logger.Error().Err(err).Msg("HTTP 服务异常退出")
		}
	}()

	a.running = true
	logger.Info().Int("port", a.cfg.Server.Port).Msg("服务已启动")
	return nil
}

// StopService 停止后端服务
func (a *WailsApp) StopService() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.running {
		return nil
	}

	if a.httpServer != nil {
		a.httpServer.Stop()
	}
	if a.scriptService != nil {
		a.scriptService.Shutdown()
	}

	a.running = false
	logger.Info().Msg("服务已停止")
	return nil
}

// IsRunning 返回服务运行状态
func (a *WailsApp) IsRunning() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.running
}

// GetConfig 获取当前配置
func (a *WailsApp) GetConfig() *config.Config {
	return a.cfg
}

// SaveConfig 保存配置并热重载服务
func (a *WailsApp) SaveConfig(cfg *config.Config) error {
	a.cfg = cfg
	if err := config.Save(cfg, "config.yaml"); err != nil {
		return err
	}

	// 如果服务正在运行，自动重启使新配置生效
	a.mu.Lock()
	wasRunning := a.running
	a.mu.Unlock()

	if wasRunning {
		logger.Info().Msg("配置已更新，正在重启服务...")
		a.StopService()
		if err := a.StartService(); err != nil {
			return fmt.Errorf("重启服务失败: %v", err)
		}
	}

	return nil
}

// GetLogs 获取最近日志
func (a *WailsApp) GetLogs() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	copied := make([]string, len(a.logs))
	copy(copied, a.logs)
	return copied
}

// SendTestMessage 发送测试消息（验证服务是否正常）
func (a *WailsApp) SendTestMessage(name, content string) error {
	a.mu.Lock()
	running := a.running
	a.mu.Unlock()

	if !running {
		return fmt.Errorf("服务未启动")
	}
	if name == "" || content == "" {
		return fmt.Errorf("联系人和内容不能为空")
	}

	_, err := a.scriptService.CallFuncSync("SendText", []interface{}{name, content})
	if err != nil {
		return fmt.Errorf("发送失败: %v", err)
	}
	return nil
}

// Run 启动 Wails 应用
func Run(assets embed.FS) {
	app := NewWailsApp()
	app.assets = assets

	err := wails.Run(&options.App{
		Title:  "WeUIBot - 微信自动化服务",
		Width:  800,
		Height: 600,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}),
		},
		OnStartup:  app.startup,
		OnShutdown: app.shutdown,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		fmt.Printf("启动 Wails 应用失败: %v\n", err)
	}
}