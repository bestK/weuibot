package backend

import (
	"fmt"
	"strings"

	"github.com/bestk/weuibot/backend/config"
	"github.com/bestk/weuibot/backend/handler"
	"github.com/bestk/weuibot/backend/service"
	"github.com/bestk/weuibot/pkg/logger"
	"github.com/gofiber/fiber/v2"
)

// HTTPServer HTTP 服务器
type HTTPServer struct {
	app    *fiber.App
	cfg    *config.Config
	jsHook *service.JSHookService
}

// NewHTTPServer 创建并启动 HTTP 服务器
func NewHTTPServer(scriptService *service.ScriptService, cfg *config.Config) *HTTPServer {
	app := fiber.New()
	app.Use(logger.FiberMiddleware(cfg.Log.Request.Enabled))

	aiService := service.NewAIService(cfg.AI.Provider, cfg.AI.APIKey, cfg.AI.Model, cfg.AI.BaseURL, cfg.AI.Mode, cfg.Log.AI.Enabled)

	jsHook := service.NewJSHookService(cfg.Hook.ScriptPath, scriptService)
	jsHook.SetEnabled(cfg.Hook.Enabled)
	if cfg.Hook.Enabled {
		if err := jsHook.Load(); err != nil {
			logger.Warn().Err(err).Msg("加载 JS Hook 脚本失败")
		}
	}

	webhookService := service.NewWebhookService(scriptService, aiService, jsHook)

	msgHandler := handler.NewMsgHandler(scriptService)
	webhookHandler := handler.NewWebhookHandler(webhookService)

	s := &HTTPServer{
		app:    app,
		cfg:    cfg,
		jsHook: jsHook,
	}

	s.registerRoutes(msgHandler, webhookHandler)
	return s
}

func (s *HTTPServer) registerRoutes(msgHandler *handler.MsgHandler, webhookHandler *handler.WebhookHandler) {
	api := s.app.Group("/api/v1", s.bearerAuth)
	api.Post("/msg", msgHandler.HandleSendMessage)
	api.Post("/webhook", webhookHandler.HandleWebhook)
}

func (s *HTTPServer) Start() error {
	return s.app.Listen(fmt.Sprintf(":%d", s.cfg.Server.Port))
}

func (s *HTTPServer) Stop() error {
	return s.app.Shutdown()
}

// UpdateHook 实时更新 Hook 配置
func (s *HTTPServer) UpdateHook(enabled bool, scriptPath string) {
	if s.jsHook == nil {
		return
	}

	oldEnabled := s.jsHook.IsEnabled()
	oldPath := s.cfg.Hook.ScriptPath

	s.jsHook.SetEnabled(enabled)
	s.jsHook.SetScriptPath(scriptPath)

	if enabled {
		if !oldEnabled || scriptPath != oldPath {
			logger.Info().Str("path", scriptPath).Msg("🔄 正在加载 JS Hook")
			if err := s.jsHook.Load(); err != nil {
				logger.Warn().Err(err).Msg("实时加载 JS Hook 失败")
			}
		}
	} else {
		if oldEnabled {
			logger.Info().Msg("⚪ JS Hook 已停用")
		}
	}

	s.cfg.Hook.Enabled = enabled
	s.cfg.Hook.ScriptPath = scriptPath
}

func (s *HTTPServer) bearerAuth(c *fiber.Ctx) error {
	token := s.cfg.Auth.BearerToken
	if token == "" {
		return c.Next()
	}

	auth := c.Get("Authorization")
	if auth == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"code": 401, "message": "缺少 Authorization 头"})
	}
	if !strings.HasPrefix(auth, "Bearer ") {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"code": 401, "message": "无效的 Authorization 格式"})
	}
	if strings.TrimPrefix(auth, "Bearer ") != token {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"code": 401, "message": "无效的 Token"})
	}

	return c.Next()
}