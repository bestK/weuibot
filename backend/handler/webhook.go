package handler

import (
	"github.com/bestk/weuibot/backend/model"
	"github.com/bestk/weuibot/backend/service"
	"github.com/bestk/weuibot/pkg/logger"
	"github.com/gofiber/fiber/v2"
)

// WebhookHandler webhook 请求处理
type WebhookHandler struct {
	webhookService *service.WebhookService
}

func NewWebhookHandler(webhookService *service.WebhookService) *WebhookHandler {
	return &WebhookHandler{webhookService: webhookService}
}

func (h *WebhookHandler) HandleWebhook(c *fiber.Ctx) error {
	var req model.WebhookMessage
	if err := c.BodyParser(&req); err != nil {
		logger.Error().Err(err).Msg("解析 Webhook 请求失败")
		return fail(c, fiber.StatusBadRequest, "无效的请求格式")
	}

	logger.Info().Str("talker", req.Talker).Int("length", req.Length).Msg("📨 收到 Webhook")
	go h.webhookService.ProcessMessages(req)

	return success(c, "消息已接收", nil)
}