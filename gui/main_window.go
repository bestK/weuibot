package gui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/bestk/weuibot/config"
	"github.com/bestk/weuibot/pkg/logger"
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
	exitNow bool

	// GUI 组件
	mainWindow      *walk.MainWindow
	notifyIcon      *walk.NotifyIcon
	appIcon         *walk.Icon
	trayIcon        *walk.Icon
	statusLabel     *walk.Label
	portEdit        *walk.NumberEdit
	apiKeyEdit      *walk.LineEdit
	apiKeyShowBtn   *walk.PushButton
	showApiKey      bool
	modelEdit       *walk.LineEdit
	baseURLEdit     *walk.LineEdit
	providerCombo   *walk.ComboBox
	modeCombo       *walk.ComboBox
	aiLogCheck      *walk.CheckBox
	startBtn        *walk.PushButton
	stopBtn         *walk.PushButton
	logView         *walk.TextEdit
	testNameEdit    *walk.LineEdit
	testContentEdit *walk.LineEdit
	testSendBtn     *walk.PushButton
	testToggleBtn   *walk.PushButton
	testPanel       *walk.Composite

	// Hook 组件
	hookEnabledCheck *walk.CheckBox
	scriptPathEdit   *walk.LineEdit
	hookStatusLabel  *walk.Label

	logCh   chan string
	logStop chan struct{}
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
	w.app.enqueueLog(text)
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

	app.logCh = make(chan string, 2000)
	app.logStop = make(chan struct{})
	go app.runLogPump()

	// 注册 GUI Writer，必须在 Init 之前
	logger.AddWriter(&logWriter{app: app})
	// 初始化统一日志器
	logger.Init(cfg.Log)
	app.appendLog("日志窗口已就绪\r\n")
	logger.Info().Msg("✅ GUI 日志已初始化")
	if app.testPanel != nil {
		app.testPanel.SetVisible(false)
	}
	if err := app.setupAppIcon(); err != nil {
		logger.Warn().Err(err).Msg("初始化窗口图标失败")
	}
	if err := app.setupNotifyIcon(); err != nil {
		logger.Warn().Err(err).Msg("初始化托盘图标失败")
	}

	app.mainWindow.Closing().Attach(app.onMainWindowClosing)
	app.mainWindow.Run()
	close(app.logStop)
	app.disposeNotifyIcon()
	app.disposeAppIcon()
}

func (app *App) setupAppIcon() error {
	exePath, err := os.Executable()
	if err != nil {
		return err
	}

	icon, err := walk.NewIconExtractedFromFileWithSize(exePath, 0, 32)
	if err != nil {
		return err
	}

	if err := app.mainWindow.SetIcon(icon); err != nil {
		icon.Dispose()
		return err
	}

	app.appIcon = icon
	return nil
}

func (app *App) runLogPump() {
	for {
		select {
		case <-app.logStop:
			return
		case text := <-app.logCh:
			if app.mainWindow == nil {
				continue
			}
			app.mainWindow.Synchronize(func() {
				app.appendLog(text)
			})
		}
	}
}

func (app *App) enqueueLog(text string) {
	select {
	case <-app.logStop:
		return
	default:
	}

	select {
	case app.logCh <- text:
	default:
	}
}

func (app *App) setupNotifyIcon() error {
	ni, err := walk.NewNotifyIcon(app.mainWindow)
	if err != nil {
		return err
	}

	icon := app.appIcon
	if icon == nil {
		winIcon := app.mainWindow.Icon()
		typedIcon, ok := winIcon.(*walk.Icon)
		if winIcon != nil && !ok {
			ni.Dispose()
			return fmt.Errorf("窗口图标类型不支持: %T", winIcon)
		}
		icon = typedIcon
	}
	if icon == nil {
		icon, err = walk.NewIconFromSysDLL("shell32", 44)
		if err != nil {
			ni.Dispose()
			return err
		}
		app.trayIcon = icon
	}
	if err := ni.SetIcon(icon); err != nil {
		if app.trayIcon != nil {
			app.trayIcon.Dispose()
			app.trayIcon = nil
		}
		ni.Dispose()
		return err
	}

	if err := ni.SetToolTip("WeUIBot"); err != nil {
		ni.Dispose()
		return err
	}

	showAction := walk.NewAction()
	if err := showAction.SetText("显示主窗口"); err != nil {
		ni.Dispose()
		return err
	}
	showAction.Triggered().Attach(func() {
		app.restoreMainWindow()
	})

	exitAction := walk.NewAction()
	if err := exitAction.SetText("退出"); err != nil {
		ni.Dispose()
		return err
	}
	exitAction.Triggered().Attach(func() {
		app.exitNow = true
		app.mainWindow.Close()
	})

	if err := ni.ContextMenu().Actions().Add(showAction); err != nil {
		ni.Dispose()
		return err
	}
	if err := ni.ContextMenu().Actions().Add(exitAction); err != nil {
		ni.Dispose()
		return err
	}

	ni.MouseDown().Attach(func(x, y int, button walk.MouseButton) {
		if button == walk.LeftButton {
			app.restoreMainWindow()
		}
	})

	if err := ni.SetVisible(true); err != nil {
		ni.Dispose()
		return err
	}

	app.notifyIcon = ni
	return nil
}

func (app *App) disposeNotifyIcon() {
	if app.notifyIcon != nil {
		_ = app.notifyIcon.Dispose()
		app.notifyIcon = nil
	}
	if app.trayIcon != nil {
		app.trayIcon.Dispose()
		app.trayIcon = nil
	}
}

func (app *App) disposeAppIcon() {
	if app.appIcon != nil {
		app.appIcon.Dispose()
		app.appIcon = nil
	}
}

func (app *App) restoreMainWindow() {
	if app.mainWindow == nil {
		return
	}
	app.mainWindow.Synchronize(func() {
		app.mainWindow.Show()
		_ = app.mainWindow.Activate()
	})
}

func (app *App) providerValueFromUI() string {
	if app.providerCombo == nil {
		return "openai"
	}
	s := strings.TrimSpace(strings.ToLower(app.providerCombo.Text()))
	if strings.Contains(s, "claude") {
		return "claude"
	}
	return "openai"
}

// createMainWindow 创建主窗口
func (app *App) createMainWindow() error {
	providerIndex := 0
	provider := strings.TrimSpace(strings.ToLower(app.cfg.AI.Provider))
	if provider == "claude" || provider == "anthropic" {
		providerIndex = 1
	}

	aiMode := strings.TrimSpace(strings.ToLower(app.cfg.AI.Mode))
	aiModeIndex := 0
	switch aiMode {
	case "chat_completions", "chat-completions", "chat", "chatcompletions":
		aiModeIndex = 1
	case "responses", "response":
		aiModeIndex = 2
	}

	return MainWindow{
		AssignTo: &app.mainWindow,
		Title:    "WeUIBot - 微信自动化服务",
		MinSize:  Size{Width: 620, Height: 600},
		Size:     Size{Width: 760, Height: 650},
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
					Label{Text: "提供商:"},
					ComboBox{
						AssignTo:     &app.providerCombo,
						Model:        []string{"openai兼容", "claude兼容"},
						CurrentIndex: providerIndex,
					},
					Label{Text: "API 地址:"},
					LineEdit{
						AssignTo: &app.baseURLEdit,
						Text:     app.cfg.AI.BaseURL,
					},
					Label{Text: "模式:"},
					ComboBox{
						AssignTo:     &app.modeCombo,
						Model:        []string{"auto", "chat_completions", "responses"},
						CurrentIndex: aiModeIndex,
					},
					Label{Text: "请求日志:"},
					CheckBox{
						AssignTo: &app.aiLogCheck,
						Text:     "输出 Resty debug 日志",
						Checked:  app.cfg.Log.AI.Enabled,
					},
				},
			},

			// 消息处理 (JavaScript Hook)
			GroupBox{
				Title:  "消息处理 (JavaScript Hook)",
				Layout: Grid{Columns: 2},
				Children: []Widget{
					Label{Text: "脚本路径:"},
					Composite{
						Layout: HBox{MarginsZero: true},
						Children: []Widget{
							LineEdit{
								AssignTo: &app.scriptPathEdit,
								Text:     app.cfg.Hook.ScriptPath,
							},
							PushButton{
								Text:    "📝 编辑",
								MaxSize: Size{Width: 60},
								OnClicked: func() {
									app.openScriptInEditor()
								},
							},
						},
					},
					Label{Text: ""},
					Composite{
						Layout: HBox{MarginsZero: true, Spacing: 5},
						Children: []Widget{
							CheckBox{
								AssignTo:         &app.hookEnabledCheck,
								Text:             "Hook",
								Checked:          app.cfg.Hook.Enabled,
								OnCheckedChanged: app.onHookToggled,
							},
							HSpacer{Size: 10},
							Label{
								AssignTo:  &app.hookStatusLabel,
								Text:      "禁用",
								TextColor: walk.RGB(128, 128, 128),
							},
						},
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

			GroupBox{
				Title:  "测试模块",
				Layout: VBox{},
				Children: []Widget{
					Composite{
						Layout: HBox{MarginsZero: true},
						Children: []Widget{
							HSpacer{},
							PushButton{
								AssignTo:  &app.testToggleBtn,
								Text:      "展开",
								OnClicked: app.onToggleTestPanel,
							},
						},
					},
					Composite{
						AssignTo: &app.testPanel,
						Visible:  false,
						Layout:   Grid{Columns: 2},
						Children: []Widget{
							Label{Text: "名称:"},
							LineEdit{AssignTo: &app.testNameEdit},
							Label{Text: "内容:"},
							LineEdit{AssignTo: &app.testContentEdit},
							HSpacer{},
							PushButton{
								AssignTo:  &app.testSendBtn,
								Text:      "测试发送",
								OnClicked: app.onTestSendClicked,
							},
						},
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
	if app.modeCombo != nil {
		app.cfg.AI.Mode = app.modeCombo.Text()
	}
	if app.aiLogCheck != nil {
		app.cfg.Log.AI.Enabled = app.aiLogCheck.Checked()
	}
	app.cfg.Hook.Enabled = app.hookEnabledCheck.Checked()
	app.cfg.Hook.ScriptPath = app.scriptPathEdit.Text()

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
		logger.Error().Err(err).Msg("❌ 启动 AHK 服务失败")
		app.updateStatus(false)
		return
	}
	logger.Info().Msg("✅ AHK 服务已启动")

	// 启动 HTTP 服务
	app.httpServer = service.NewServer(app.ahkService, app.cfg)
	go func() {
		logger.Info().Msgf("🌐 HTTP 服务启动于端口 %d", app.cfg.Server.Port)
		if err := app.httpServer.Start(); err != nil {
			if !strings.Contains(err.Error(), "Server closed") {
				logger.Error().Err(err).Msg("❌ HTTP 服务错误")
			}
		}
	}()

	app.mu.Lock()
	app.running = true
	app.mu.Unlock()

	app.updateStatus(true)
	logger.Info().Msg("🚀 所有服务已启动")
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

func (app *App) onTestSendClicked() {
	name := ""
	content := ""
	if app.testNameEdit != nil {
		name = strings.TrimSpace(app.testNameEdit.Text())
	}
	if app.testContentEdit != nil {
		content = strings.TrimSpace(app.testContentEdit.Text())
	}

	if name == "" || content == "" {
		walk.MsgBox(app.mainWindow, "提示", "名称和内容不能为空", walk.MsgBoxIconInformation)
		return
	}

	app.mu.Lock()
	running := app.running
	port := app.cfg.Server.Port
	token := app.cfg.Auth.BearerToken
	app.mu.Unlock()

	go func() {
		if running {
			payload := map[string]interface{}{
				"name":    name,
				"content": content,
				"msgType": "text",
			}
			b, _ := json.Marshal(payload)
			url := fmt.Sprintf("http://127.0.0.1:%d/api/v1/msg", port)

			req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(b))
			if err != nil {
				logger.Error().Err(err).Msg("测试发送创建请求失败")
				return
			}
			req.Header.Set("Content-Type", "application/json")
			if strings.TrimSpace(token) != "" {
				req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(token))
			}

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				logger.Error().Err(err).Msg("测试发送请求失败")
				return
			}
			defer resp.Body.Close()

			respBody, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != http.StatusOK {
				logger.Warn().Int("status", resp.StatusCode).Str("body", string(respBody)).Msg("测试发送失败")
				return
			}
			logger.Info().Str("name", name).Msg("✅ 测试发送已触发（全链路）")
			return
		}

		logger.Info().Msg("🧪 服务未启动，改用直连 AHK 发送")
		ahk := service.NewAhkService()
		if err := ahk.Startup(context.Background()); err != nil {
			logger.Error().Err(err).Msg("直连 AHK 启动失败")
			return
		}
		defer ahk.Shutdown()

		ret, err := ahk.CallFuncSync("SendText", []interface{}{name, content})
		if err != nil {
			logger.Error().Err(err).Msg("直连 AHK 发送失败")
			return
		}
		if ret.Code != 200 {
			logger.Warn().Str("message", ret.Message).Msg("直连 AHK 发送失败")
			return
		}
		logger.Info().Str("name", name).Msg("✅ 测试发送已触发（直连 AHK）")
	}()
}

func (app *App) onToggleTestPanel() {
	if app.testPanel == nil || app.testToggleBtn == nil {
		return
	}
	visible := !app.testPanel.Visible()
	app.testPanel.SetVisible(visible)
	if visible {
		app.testToggleBtn.SetText("收起")
	} else {
		app.testToggleBtn.SetText("展开")
	}
	if app.mainWindow != nil {
		app.mainWindow.RequestLayout()
	}
}

// stopServices 停止后台服务
func (app *App) stopServices() {
	logger.Info().Msg("⏹️ 正在停止服务...")

	// 停止 HTTP 服务器（释放端口）
	if app.httpServer != nil {
		if err := app.httpServer.Stop(); err != nil {
			logger.Warn().Err(err).Msg("停止 HTTP 服务器失败")
		}
	}

	if app.ahkService != nil {
		app.ahkService.Shutdown()
	}

	app.mu.Lock()
	if app.cancel != nil {
		app.cancel()
	}
	app.running = false
	app.mu.Unlock()

	// 给服务一些时间来清理
	time.Sleep(500 * time.Millisecond)

	app.updateStatus(false)
	logger.Info().Msg("⏹️ 所有服务已停止")
}

func (app *App) stopServicesNoUI() {
	logger.Info().Msg("⏹️ 正在停止服务...")

	if app.httpServer != nil {
		if err := app.httpServer.Stop(); err != nil {
			logger.Warn().Err(err).Msg("停止 HTTP 服务器失败")
		}
	}

	app.mu.Lock()
	if app.cancel != nil {
		app.cancel()
	}
	app.running = false
	app.mu.Unlock()

	if app.ahkService != nil {
		app.ahkService.Shutdown()
	}

	time.Sleep(500 * time.Millisecond)
	logger.Info().Msg("⏹️ 所有服务已停止")
}

func (app *App) onMainWindowClosing(canceled *bool, reason walk.CloseReason) {
	if app.exitNow {
		app.mu.Lock()
		running := app.running
		app.mu.Unlock()
		if running {
			app.stopServicesNoUI()
		}
		return
	}

	app.mu.Lock()
	running := app.running
	app.mu.Unlock()

	msg := "确认退出程序吗？\n\n点击【取消】将最小化到托盘。"
	if running {
		msg = "服务正在运行，退出会停止服务。\n\n确认退出吗？\n\n点击【取消】将最小化到托盘。"
	}

	ret := walk.MsgBox(app.mainWindow, "关闭确认", msg, walk.MsgBoxOKCancel|walk.MsgBoxIconQuestion|walk.MsgBoxDefButton2)
	switch ret {
	case walk.DlgCmdOK:
		if running {
			app.stopServicesNoUI()
		}
		return
	default:
		*canceled = true
		if app.notifyIcon != nil {
			app.mainWindow.Hide()
			return
		}
		walk.MsgBox(app.mainWindow, "提示", "托盘不可用，无法最小化", walk.MsgBoxIconInformation)
		return
	}
}

// onSaveClicked 保存配置
func (app *App) onSaveClicked() {
	logger.Info().Msg("💾 正在保存配置...")

	// 强制同步一次 Hook 状态 (实际上 OnCheckedChanged 已经处理了)
	app.onHookToggled()

	// 更新其他配置对象
	app.cfg.Server.Port = int(app.portEdit.Value())
	app.cfg.AI.APIKey = app.apiKeyEdit.Text()
	app.cfg.AI.Model = app.modelEdit.Text()
	app.cfg.AI.BaseURL = app.baseURLEdit.Text()
	if app.modeCombo != nil {
		app.cfg.AI.Mode = app.modeCombo.Text()
	}
	if app.aiLogCheck != nil {
		app.cfg.Log.AI.Enabled = app.aiLogCheck.Checked()
	}

	// 保存到文件 (Path 已经在 onHookToggled 中更新)
	if err := config.Save(app.cfg, "config.yaml"); err != nil {
		walk.MsgBox(app.mainWindow, "错误", fmt.Sprintf("保存配置失败: %v", err), walk.MsgBoxIconError)
		return
	}

	logger.Info().Msg("✅ 配置已持久化到文件")
	walk.MsgBox(app.mainWindow, "成功", "配置已保存并实时生效", walk.MsgBoxIconInformation)
}

// onHookToggled 处理 Hook 开关状态变化
func (app *App) onHookToggled() {
	enabled := app.hookEnabledCheck.Checked()
	path := app.scriptPathEdit.Text()

	// 同步到内存配置
	app.cfg.Hook.Enabled = enabled
	app.cfg.Hook.ScriptPath = path

	// 实时更新运行中的服务
	if app.running && app.httpServer != nil {
		app.httpServer.UpdateHook(enabled, path)
	}

	// 刷新 UI 标签
	app.updateStatus(app.running)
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

		// 独立的 Hook 状态显示
		if app.cfg.Hook.Enabled {
			if running {
				app.hookStatusLabel.SetText("✅ 已启用")
				app.hookStatusLabel.SetTextColor(walk.RGB(0, 150, 0))
			} else {
				// 服务未启动但配置已开启
				app.hookStatusLabel.SetText("🔵 已开启 (待服务启动)")
				app.hookStatusLabel.SetTextColor(walk.RGB(0, 102, 204))
			}
		} else {
			app.hookStatusLabel.SetText("禁用")
			app.hookStatusLabel.SetTextColor(walk.RGB(128, 128, 128))
		}
	})
}

// appendLog 追加日志
func (app *App) appendLog(text string) {
	if app.logView == nil {
		return
	}
	app.logView.AppendText(text)
}

// openScriptInEditor 使用编辑器打开脚本
func (app *App) openScriptInEditor() {
	scriptPath := app.scriptPathEdit.Text()
	if scriptPath == "" {
		walk.MsgBox(app.mainWindow, "错误", "请先输入脚本路径", walk.MsgBoxIconError)
		return
	}

	// 获取绝对路径
	absPath, err := filepath.Abs(scriptPath)
	if err != nil {
		absPath = scriptPath
	}

	// 按优先级尝试打开编辑器: VSCode -> Notepad++ -> Notepad
	editors := []struct {
		name string
		cmd  string
		args []string
	}{
		{"VSCode", "code", []string{absPath}},
		{"Notepad++", "notepad++", []string{absPath}},
		{"Notepad", "notepad", []string{absPath}},
	}

	for _, editor := range editors {
		cmd := exec.Command(editor.cmd, editor.args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := cmd.Start(); err == nil {
			logger.Info().Msgf("📝 使用 %s 打开脚本: %s", editor.name, absPath)
			return
		}
	}

	walk.MsgBox(app.mainWindow, "错误", "无法打开编辑器，请手动编辑脚本文件:\n"+absPath, walk.MsgBoxIconError)
}
