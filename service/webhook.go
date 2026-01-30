package service

import (
	"log"
	"strings"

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
		log.Printf("❌ 解析 Webhook 请求失败: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(Response{
			Code:    400,
			Message: "无效的请求格式",
		})
	}

	log.Printf("📨 收到 Webhook: talker=%s, length=%d", req.Talker, req.Length)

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
			log.Printf("⏭️ 跳过非文本消息: type=%d", msg.Type)
			continue
		}

		h.processMessage(msg, req.Talker)
	}
}

// processMessage 处理单条消息
func (h *WebhookHandler) processMessage(msg Message, talker string) {
	log.Printf("💬 处理消息: sender=%s, content=%s", msg.SenderName, msg.Content)

	// 确定回复目标
	target := talker
	if target == "" {
		target = msg.SenderName
	}

	// 1. 优先使用 JS Hook 处理
	if h.jsHook != nil && h.jsHook.IsEnabled() {
		result, err := h.jsHook.ProcessMessage(msg)
		if err != nil {
			log.Printf("⚠️ JS Hook 处理失败: %v", err)
		} else if result != nil {
			if result.Skip {
				log.Printf("⏭️ JS Hook 跳过消息")
				return
			}
			if result.Reply != "" {
				log.Printf("📜 JS Hook 回复: %s", result.Reply)
				h.sendReply(target, result.Reply)
				return
			}
			if !result.UseAI {
				// 没有明确指定使用 AI，也没有回复内容，跳过
				return
			}
			// result.UseAI == true，继续使用 AI 处理
			log.Printf("🔄 JS Hook 转交 AI 处理")
		}
	}

	// 2. 使用 AI 分析并生成回复
	reply, err := h.aiService.AnalyzeAndReply(msg.SenderName, msg.Content)
	if err != nil {
		log.Printf("❌ AI 分析失败: %v", err)
		return
	}

	log.Printf("🤖 AI 回复: %s", reply)
	h.sendReply(target, reply)
}

// sendReply 发送回复消息
func (h *WebhookHandler) sendReply(target, reply string) {
	// 处理换行符，避免 AHK 脚本执行失败
	reply = strings.ReplaceAll(reply, "\n", " ")
	reply = strings.ReplaceAll(reply, "\r", "")

	// 发送回复
	ret, err := h.ahkService.CallFuncSync("SendText", []interface{}{target, reply})
	if err != nil {
		log.Printf("❌ 发送回复失败: %v", err)
		return
	}

	if ret.Code != 200 {
		log.Printf("❌ 发送回复失败: %s", ret.Message)
		return
	}

	log.Printf("✅ 回复发送成功: target=%s", target)
}
