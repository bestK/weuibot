package gui

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/bestk/weuibot/config"
	"github.com/bestk/weuibot/service"
	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

// App 应用程序
type App struct {
	// 服务
	cfg        *config.Config
	ahkService *service.AhkService
	httpServer *service.Server

	// 状态
	running bool
	ctx     context.Context
	cancel  context.CancelFunc
	mu      sync.Mutex

	// GUI 组件
	mainWindow    *walk.MainWindow
	statusLabel   *walk.Label
	portEdit      *walk.NumberEdit
	apiKeyEdit    *walk.LineEdit
	apiKeyShowBtn *walk.PushButton
	showApiKey    bool
	modelEdit     *walk.LineEdit
	baseURLEdit   *walk.LineEdit
	startBtn      *walk.PushButton
	stopBtn       *walk.PushButton
	logView       *walk.TextEdit
}

// logWriter 自定义日志写入器
type logWriter struct {
	app *App
}

func (w *logWriter) Write(p []byte) (n int, err error) {
	text := string(p)
	// 确保日志以换行结尾
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	// Windows 换行符
	text = strings.ReplaceAll(text, "\n", "\r\n")
	w.app.appendLog(text)
	return len(p), nil
}

// Run 运行 GUI
func Run() {
	app := &App{}

	// 加载配置
	cfg, err := config.Load("config.yaml")
	if err != nil {
		walk.MsgBox(nil, "错误", fmt.Sprintf("加载配置失败: %v", err), walk.MsgBoxIconError)
		return
	}
	app.cfg = cfg

	// 创建主窗口
	if err := app.createMainWindow(); err != nil {
		walk.MsgBox(nil, "错误", fmt.Sprintf("创建窗口失败: %v", err), walk.MsgBoxIconError)
		return
	}

	// 设置日志输出（在窗口创建后）
	log.SetOutput(&logWriter{app: app})
	log.SetFlags(log.Ltime)

	app.mainWindow.Run()
}

// createMainWindow 创建主窗口
func (app *App) createMainWindow() error {
	return MainWindow{
		AssignTo: &app.mainWindow,
		Title:    "WeUIBot - 微信自动化服务",
		MinSize:  Size{Width: 500, Height: 600},
		Size:     Size{Width: 520, Height: 650},
		Layout:   VBox{Margins: Margins{Left: 10, Top: 10, Right: 10, Bottom: 10}},
		Children: []Widget{
			// 状态栏
			Composite{
				Layout: HBox{MarginsZero: true},
				Children: []Widget{
					Label{Text: "状态:"},
					Label{
						AssignTo:  &app.statusLabel,
						Text:      "● 已停止",
						TextColor: walk.RGB(200, 0, 0),
					},
					HSpacer{},
				},
			},

			// 服务器配置
			GroupBox{
				Title:  "服务器配置",
				Layout: Grid{Columns: 2},
				Children: []Widget{
					Label{Text: "端口:"},
					NumberEdit{
						AssignTo: &app.portEdit,
						Value:    float64(app.cfg.Server.Port),
						MinValue: 1,
						MaxValue: 65535,
					},
				},
			},

			// AI 配置
			GroupBox{
				Title:  "AI 配置",
				Layout: Grid{Columns: 2},
				Children: []Widget{
					Label{Text: "API Key:"},
					Composite{
						Layout: HBox{MarginsZero: true},
						Children: []Widget{
							LineEdit{
								AssignTo:     &app.apiKeyEdit,
								Text:         app.cfg.AI.APIKey,
								PasswordMode: true,
							},
							PushButton{
								AssignTo: &app.apiKeyShowBtn,
								Text:     "👁",
								MaxSize:  Size{Width: 30},
								OnClicked: func() {
									// 保存当前文本
									text := app.apiKeyEdit.Text()
									// 切换显示状态
									app.showApiKey = !app.showApiKey
									// 重新设置密码模式
									app.apiKeyEdit.SetPasswordMode(!app.showApiKey)
									// 恢复文本
									app.apiKeyEdit.SetText(text)
									// 更新按钮文本
									if app.showApiKey {
										app.apiKeyShowBtn.SetText("🙈")
									} else {
										app.apiKeyShowBtn.SetText("👁")
									}
								},
							},
						},
					},
					Label{Text: "模型:"},
					LineEdit{
						AssignTo: &app.modelEdit,
						Text:     app.cfg.AI.Model,
					},
					Label{Text: "API 地址:"},
					LineEdit{
						AssignTo: &app.baseURLEdit,
						Text:     app.cfg.AI.BaseURL,
					},
				},
			},

			// 控制按钮
			Composite{
				Layout: HBox{MarginsZero: true},
				Children: []Widget{
					PushButton{
						AssignTo:  &app.startBtn,
						Text:      "启动服务",
						OnClicked: app.onStartClicked,
					},
					PushButton{
						AssignTo:  &app.stopBtn,
						Text:      "停止服务",
						Enabled:   false,
						OnClicked: app.onStopClicked,
					},
					PushButton{
						Text:      "保存配置",
						OnClicked: app.onSaveClicked,
					},
				},
			},

			// 日志区域
			GroupBox{
				Title:  "日志",
				Layout: VBox{},
				Children: []Widget{
					TextEdit{
						AssignTo: &app.logView,
						ReadOnly: true,
						VScroll:  true,
						MinSize:  Size{Height: 250},
					},
				},
			},
		},
	}.Create()
}

// onStartClicked 启动服务
func (app *App) onStartClicked() {
	app.mu.Lock()
	if app.running {
		app.mu.Unlock()
		return
	}
	app.mu.Unlock()

	// 更新配置
	app.cfg.Server.Port = int(app.portEdit.Value())
	app.cfg.AI.APIKey = app.apiKeyEdit.Text()
	app.cfg.AI.Model = app.modelEdit.Text()
	app.cfg.AI.BaseURL = app.baseURLEdit.Text()

	go app.startServices()
}

// startServices 启动后台服务
func (app *App) startServices() {
	app.mu.Lock()
	app.ctx, app.cancel = context.WithCancel(context.Background())
	app.mu.Unlock()

	// 初始化 AHK 服务
	app.ahkService = service.NewAhkService()
	if err := app.ahkService.Startup(app.ctx); err != nil {
		log.Printf("❌ 启动 AHK 服务失败: %v", err)
		app.updateStatus(false)
		return
	}
	log.Println("✅ AHK 服务已启动")

	// 启动 HTTP 服务
	app.httpServer = service.NewServer(app.ahkService, app.cfg)
	go func() {
		log.Printf("🌐 HTTP 服务启动于端口 %d", app.cfg.Server.Port)
		if err := app.httpServer.Start(); err != nil {
			if !strings.Contains(err.Error(), "Server closed") {
				log.Printf("❌ HTTP 服务错误: %v", err)
			}
		}
	}()

	app.mu.Lock()
	app.running = true
	app.mu.Unlock()

	app.updateStatus(true)
	log.Println("🚀 所有服务已启动")
}

// onStopClicked 停止服务
func (app *App) onStopClicked() {
	app.mu.Lock()
	if !app.running {
		app.mu.Unlock()
		return
	}
	app.mu.Unlock()

	go app.stopServices()
}

// stopServices 停止后台服务
func (app *App) stopServices() {
	log.Println("⏹️ 正在停止服务...")

	app.mu.Lock()
	if app.cancel != nil {
		app.cancel()
	}
	app.running = false
	app.mu.Unlock()

	// 给服务一些时间来清理
	time.Sleep(500 * time.Millisecond)

	app.updateStatus(false)
	log.Println("⏹️ 所有服务已停止")
}

// onSaveClicked 保存配置
func (app *App) onSaveClicked() {
	app.cfg.Server.Port = int(app.portEdit.Value())
	app.cfg.AI.APIKey = app.apiKeyEdit.Text()
	app.cfg.AI.Model = app.modelEdit.Text()
	app.cfg.AI.BaseURL = app.baseURLEdit.Text()

	if err := config.Save(app.cfg, "config.yaml"); err != nil {
		walk.MsgBox(app.mainWindow, "错误", fmt.Sprintf("保存配置失败: %v", err), walk.MsgBoxIconError)
		return
	}
	walk.MsgBox(app.mainWindow, "成功", "配置已保存", walk.MsgBoxIconInformation)
}

// updateStatus 更新状态显示
func (app *App) updateStatus(running bool) {
	app.mainWindow.Synchronize(func() {
		if running {
			app.statusLabel.SetText("● 运行中")
			app.statusLabel.SetTextColor(walk.RGB(0, 150, 0))
			app.startBtn.SetEnabled(false)
			app.stopBtn.SetEnabled(true)
		} else {
			app.statusLabel.SetText("● 已停止")
			app.statusLabel.SetTextColor(walk.RGB(200, 0, 0))
			app.startBtn.SetEnabled(true)
			app.stopBtn.SetEnabled(false)
		}
	})
}

// appendLog 追加日志
func (app *App) appendLog(text string) {
	if app.mainWindow == nil || app.logView == nil {
		return
	}
	app.mainWindow.Synchronize(func() {
		app.logView.AppendText(text)
	})
}
