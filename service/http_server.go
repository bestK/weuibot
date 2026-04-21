package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bestk/weuibot/config"
	"github.com/bestk/weuibot/pkg/logger"
	"github.com/bestk/weuibot/pkg/narrator"
	"github.com/bestk/weuibot/utils"

	"github.com/gofiber/fiber/v2"
)

// Server HTTP 服务器
type Server struct {
	app            *fiber.App
	ahkService     *AhkService
	cfg            *config.Config
	webhookHandler *WebhookHandler
	jsHook         *JSHookService
}

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`           // 状态码：200 成功，其他为错误
	Message string      `json:"message"`        // 响应消息
	Data    interface{} `json:"data,omitempty"` // 响应数据
}

// SendMessageRequest 发送消息请求
type SendMessageRequest struct {
	Name     string   `json:"name"`               // 目标联系人/群名称
	Content  string   `json:"content"`            // 消息内容或文件路径/URL
	MsgType  string   `json:"msgType,omitempty"`  // 消息类型: text(默认), file
	AtList   []string `json:"atList,omitempty"`   // @列表（仅文本消息）
	Filename string   `json:"filename,omitempty"` // 文件名（仅文件消息，用于推断扩展名）
}

// NewServer 创建 HTTP 服务器
func NewServer(ahkService *AhkService, cfg *config.Config) *Server {
	app := fiber.New()
	app.Use(logger.FiberMiddleware(cfg.Log.Request.Enabled))

	// 创建 AI 服务
	aiService := NewAIService(cfg.AI.Provider, cfg.AI.APIKey, cfg.AI.Model, cfg.AI.BaseURL, cfg.AI.Mode, cfg.Log.AI.Enabled)

	// 创建 JS Hook 服务 (始终创建，由 Enabled 控制运行时生效)
	jsHook := NewJSHookService(cfg.Hook.ScriptPath, ahkService)
	jsHook.SetEnabled(cfg.Hook.Enabled)
	if cfg.Hook.Enabled {
		if err := jsHook.Load(); err != nil {
			logger.Warn().Err(err).Msg("加载 JS Hook 脚本失败")
		}
	}

	// 创建 Webhook 处理器
	webhookHandler := NewWebhookHandler(ahkService, aiService, jsHook)

	s := &Server{
		app:            app,
		ahkService:     ahkService,
		cfg:            cfg,
		webhookHandler: webhookHandler,
		jsHook:         jsHook,
	}

	s.registerRoutes()
	return s
}

// Start 启动服务器
func (s *Server) Start() error {
	return s.app.Listen(fmt.Sprintf(":%d", s.cfg.Server.Port))
}

// Stop 停止服务器
func (s *Server) Stop() error {
	return s.app.Shutdown()
}

// UpdateHook 实时更新 Hook 配置
func (s *Server) UpdateHook(enabled bool, scriptPath string) {
	if s.jsHook == nil {
		return
	}

	oldEnabled := s.jsHook.IsEnabled()
	oldPath := s.cfg.Hook.ScriptPath

	s.jsHook.SetEnabled(enabled)
	s.jsHook.SetScriptPath(scriptPath)

	if enabled {
		// 如果原本未启用，或者脚本路径变了，尝试加载
		if !oldEnabled || scriptPath != oldPath {
			logger.Info().Str("path", scriptPath).Msg("🔄 正在加载 JS Hook")
			if err := s.jsHook.Load(); err != nil {
				logger.Warn().Err(err).Msg("实时加载 JS Hook 失败")
			}
		} else {
			logger.Info().Msg("✅ JS Hook 已启用 (已在内存中)")
		}
	} else {
		if oldEnabled {
			logger.Info().Msg("⚪ JS Hook 已停用")
		}
	}

	// 最后更新配置对象
	s.cfg.Hook.Enabled = enabled
	s.cfg.Hook.ScriptPath = scriptPath
}

// bearerAuth Bearer Token 认证中间件
func (s *Server) bearerAuth(c *fiber.Ctx) error {
	token := s.cfg.Auth.BearerToken
	if token == "" {
		return c.Next() // 未配置 token，跳过认证
	}

	auth := c.Get("Authorization")
	if auth == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(Response{
			Code:    401,
			Message: "缺少 Authorization 头",
		})
	}

	// 检查 Bearer 前缀
	if !strings.HasPrefix(auth, "Bearer ") {
		return c.Status(fiber.StatusUnauthorized).JSON(Response{
			Code:    401,
			Message: "无效的 Authorization 格式",
		})
	}

	// 验证 token
	if strings.TrimPrefix(auth, "Bearer ") != token {
		return c.Status(fiber.StatusUnauthorized).JSON(Response{
			Code:    401,
			Message: "无效的 Token",
		})
	}

	return c.Next()
}

// registerRoutes 注册路由
func (s *Server) registerRoutes() {
	api := s.app.Group("/api/v1", s.bearerAuth)
	api.Post("/msg", s.handleSendMessage)
	api.Post("/webhook", s.webhookHandler.HandleWebhook)
}

// handleSendMessage 处理发送消息请求
func (s *Server) handleSendMessage(c *fiber.Ctx) error {
	var req SendMessageRequest
	if err := c.BodyParser(&req); err != nil {
		return s.fail(c, fiber.StatusBadRequest, "无效的请求格式")
	}

	if req.Name == "" || req.Content == "" {
		return s.fail(c, fiber.StatusBadRequest, "name 和 content 不能为空")
	}

	switch req.MsgType {
	case "file":
		return s.sendFile(c, &req)
	case "text", "":
		return s.sendText(c, &req)
	default:
		return s.fail(c, fiber.StatusBadRequest, "不支持的 msgType")
	}
}

// sendText 发送文本消息
func (s *Server) sendText(c *fiber.Ctx, req *SendMessageRequest) error {
	content := utils.BuildAtPrefix(req.AtList) + req.Content

	// 使用 narrator 点击会话，然后用 AHK 发送消息
	if err := s.clickSessionAndSend(req.Name, content, ""); err != nil {
		// 如果失败，回退到原来的方式
		logger.Warn().Err(err).Msg("使用 narrator 发送失败，回退到 AHK 方式")
		ret, err := s.ahkService.CallFuncSync("SendText", []interface{}{req.Name, content})
		if err != nil {
			return s.fail(c, fiber.StatusInternalServerError, fmt.Sprintf("AHK 调用失败: %v", err))
		}
		if ret.Code != 200 {
			return s.fail(c, fiber.StatusInternalServerError, ret.Message)
		}
		return s.success(c, ret.Message, ret.Data)
	}

	return s.success(c, "发送成功", nil)
}

// sendFile 发送文件消息
func (s *Server) sendFile(c *fiber.Ctx, req *SendMessageRequest) error {
	filePath := req.Content

	// 处理 URL 下载
	if utils.IsURL(filePath) {
		downloadPath, err := utils.DownloadFile(filePath, req.Filename)
		if err != nil {
			return s.fail(c, fiber.StatusBadRequest, fmt.Sprintf("下载文件失败: %v", err))
		}
		defer os.Remove(downloadPath)
		filePath = downloadPath
	}

	// 验证文件存在
	if !utils.FileExists(filePath) {
		return s.fail(c, fiber.StatusBadRequest, fmt.Sprintf("文件不存在: %s", filePath))
	}

	// 转换为绝对路径
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return s.fail(c, fiber.StatusInternalServerError, fmt.Sprintf("获取绝对路径失败: %v", err))
	}

	ret, err := s.ahkService.CallFuncSync("SendFile", []interface{}{req.Name, absPath})
	if err != nil {
		return s.fail(c, fiber.StatusInternalServerError, fmt.Sprintf("AHK 调用失败: %v", err))
	}
	if ret.Code != 200 {
		return s.fail(c, fiber.StatusInternalServerError, ret.Message)
	}
	return s.success(c, ret.Message, ret.Data)
}

// fail 返回失败响应
func (s *Server) fail(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(Response{
		Code:    status,
		Message: message,
	})
}

// success 返回成功响应
func (s *Server) success(c *fiber.Ctx, message string, data interface{}) error {
	return c.JSON(Response{
		Code:    200,
		Message: message,
		Data:    data,
	})
}

// clickSessionAndSend 使用 narrator 点击会话，然后用 AHK 发送消息
func (s *Server) clickSessionAndSend(sessionName, content, filePath string) error {
	// 使用 narrator 点击会话
	if err := narrator.ClickSessionByName(sessionName); err != nil {
		return fmt.Errorf("点击会话失败: %w", err)
	}

	// 根据消息类型调用不同的 AHK 函数
	var ret *AhkResponse
	var err error

	if filePath != "" {
		// 发送文件
		ret, err = s.ahkService.CallFuncSync("SendFileOnly", []interface{}{filePath})
	} else {
		// 发送文本消息
		ret, err = s.ahkService.CallFuncSync("SendMessageOnly", []interface{}{content})
	}

	if err != nil {
		return fmt.Errorf("AHK 调用失败: %w", err)
	}

	if ret.Code != 200 {
		return fmt.Errorf("发送失败: %s", ret.Message)
	}

	return nil
}
