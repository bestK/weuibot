package service

import (
	"fmt"
	"strings"

	"github.com/bestk/weuibot/pkg/logger"
	"github.com/gofiber/fiber/v2"
)

// WebhookMessage Webhook 消息结构（来自 chatlog）
type WebhookMessage struct {
	Keyword  string    `json:"keyword"`
	LastTime string    `json:"lastTime"`
	Length   int       `json:"length"`
	Messages []Message `json:"messages"`
	Sender   string    `json:"sender"`
	Talker   string    `json:"talker"`
}

// Message 单条消息
type Message struct {
	Seq        int64    `json:"seq"`
	Time       string   `json:"time"`
	Talker     string   `json:"talker"`
	TalkerName string   `json:"talkerName"`
	IsChatRoom bool     `json:"isChatRoom"`
	Sender     string   `json:"sender"`
	SenderName string   `json:"senderName"`
	IsSelf     bool     `json:"isSelf"`
	Type       int      `json:"type"`
	SubType    int      `json:"subType"`
	Content    string   `json:"content"`
	Contents   Contents `json:"contents"`
}

// Contents 消息附加内容
type Contents struct {
	Host string `json:"host"`
}

// WebhookHandler Webhook 处理器
type WebhookHandler struct {
	ahkService *AhkService
	aiService  *AIService
	jsHook     *JSHookService
}

// NewWebhookHandler 创建 Webhook 处理器
func NewWebhookHandler(ahkService *AhkService, aiService *AIService, jsHook *JSHookService) *WebhookHandler {
	return &WebhookHandler{
		ahkService: ahkService,
		aiService:  aiService,
		jsHook:     jsHook,
	}
}

// HandleWebhook 处理 Webhook 请求
func (h *WebhookHandler) HandleWebhook(c *fiber.Ctx) error {
	var req WebhookMessage
	if err := c.BodyParser(&req); err != nil {
		logger.Error().Err(err).Msg("解析 Webhook 请求失败")
		return c.Status(fiber.StatusBadRequest).JSON(Response{
			Code:    400,
			Message: "无效的请求格式",
		})
	}

	logger.Info().Str("talker", req.Talker).Int("length", req.Length).Msg("📨 收到 Webhook")

	// 异步处理消息，避免阻塞 Webhook 响应
	go h.processMessages(req)

	return c.JSON(Response{
		Code:    200,
		Message: "消息已接收",
	})
}

// processMessages 处理消息列表
func (h *WebhookHandler) processMessages(req WebhookMessage) {
	for _, msg := range req.Messages {
		// 跳过自己发送的消息
		if msg.IsSelf {
			continue
		}

		// 只处理文本消息 (type=1)
		if msg.Type != 1 {
			logger.Debug().Int("type", msg.Type).Msg("⛏️ 跳过非文本消息")
			continue
		}

		h.processMessage(msg, req.Talker)
	}
}

// processMessage 处理单条消息
func (h *WebhookHandler) processMessage(msg Message, talker string) {
	logger.Info().Str("talker", talker).Str("sender", msg.SenderName).Bool("isChatRoom", msg.IsChatRoom).Str("content", msg.Content).Msg("💬 处理消息")

	target := selectReplyTarget(msg, talker)

	// 1. 优先使用 JS Hook 处理
	if h.jsHook != nil && h.jsHook.IsEnabled() {
		result, err := h.jsHook.ProcessMessage(msg)
		if err != nil {
			logger.Warn().Err(err).Msg("JS Hook 处理失败")
		} else if result != nil {
			if result.Skip {
				logger.Debug().Msg("⏏️ JS Hook 跳过消息")
				return
			}
			if result.Reply != "" {
				logger.Info().Str("reply", result.Reply).Msg("📜 JS Hook 回复")
				h.sendReply(target, result.Reply)
				return
			}
			if !result.UseAI {
				// 没有明确指定使用 AI，也没有回复内容，跳过
				return
			}
			// result.UseAI == true，继续使用 AI 处理
			logger.Info().Msg("🔄 JS Hook 转交 AI 处理")
		}
	}

	// 2. 使用 AI 分析并生成回复
	reply, err := h.aiService.AnalyzeAndReply(msg.SenderName, msg.Content)
	if err != nil {
		logger.Error().Err(err).Msg("AI 分析失败")
		return
	}

	if msg.IsChatRoom {
		reply = fmt.Sprintf("%s %s", formatAtMention(msg.SenderName), reply)
	}

	logger.Info().Str("reply", reply).Msg("🤖 AI 回复")
	h.sendReply(target, reply)
}

func selectReplyTarget(msg Message, talker string) string {
	talker = strings.TrimSpace(talker)
	senderName := strings.TrimSpace(msg.SenderName)
	sender := strings.TrimSpace(msg.Sender)
	talkerName := strings.TrimSpace(msg.TalkerName)

	if msg.IsChatRoom {
		if talker != "" {
			return talker
		}
		if talkerName != "" {
			return talkerName
		}
		if senderName != "" {
			return senderName
		}
		return sender
	}

	if senderName != "" {
		return senderName
	}
	if talkerName != "" {
		return talkerName
	}
	if talker != "" {
		return talker
	}
	return sender
}

func formatAtMention(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "@"
	}
	if strings.Contains(name, " ") {
		return "@\"" + name + "\""
	}
	return "@" + name
}

// sendReply 发送回复消息
func (h *WebhookHandler) sendReply(target, reply string) {
	// 处理换行符，避免 AHK 脚本执行失败
	reply = strings.ReplaceAll(reply, "\n", " ")
	reply = strings.ReplaceAll(reply, "\r", "")

	// 发送回复
	ret, err := h.ahkService.CallFuncSync("SendText", []interface{}{target, reply})
	if err != nil {
		logger.Error().Err(err).Msg("发送回复失败")
		return
	}

	if ret.Code != 200 {
		logger.Error().Str("message", ret.Message).Msg("发送回复失败")
		return
	}

	logger.Info().Str("target", target).Msg("✅ 回复发送成功")
}
