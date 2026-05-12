package service

import (
	"fmt"
	"strings"

	"github.com/bestk/weuibot/backend/model"
	"github.com/bestk/weuibot/pkg/logger"
)

// WebhookService webhook 消息处理业务逻辑
type WebhookService struct {
	scriptService *ScriptService
	aiService     *AIService
	jsHook        *JSHookService
}

func NewWebhookService(scriptService *ScriptService, aiService *AIService, jsHook *JSHookService) *WebhookService {
	return &WebhookService{
		scriptService: scriptService,
		aiService:     aiService,
		jsHook:        jsHook,
	}
}

func (s *WebhookService) ProcessMessages(req model.WebhookMessage) {
	for _, msg := range req.Messages {
		if msg.IsSelf {
			continue
		}
		if msg.Type != 1 {
			logger.Debug().Int("type", msg.Type).Msg("⛏️ 跳过非文本消息")
			continue
		}
		s.processMessage(msg, req.Talker)
	}
}

func (s *WebhookService) processMessage(msg model.Message, talker string) {
	logger.Info().Str("talker", talker).Str("sender", msg.SenderName).Bool("isChatRoom", msg.IsChatRoom).Str("content", msg.Content).Msg("💬 处理消息")

	target := selectReplyTarget(msg, talker)

	if s.jsHook != nil && s.jsHook.IsEnabled() {
		result, err := s.jsHook.ProcessMessage(msg)
		if err != nil {
			logger.Warn().Err(err).Msg("JS Hook 处理失败")
		} else if result != nil {
			if result.Skip {
				logger.Debug().Msg("⏏️ JS Hook 跳过消息")
				return
			}
			if result.Reply != "" {
				logger.Info().Str("reply", result.Reply).Msg("📜 JS Hook 回复")
				s.sendReply(target, result.Reply)
				return
			}
			if !result.UseAI {
				return
			}
			logger.Info().Msg("🔄 JS Hook 转交 AI 处理")
		}
	}

	reply, err := s.aiService.AnalyzeAndReply(msg.SenderName, msg.Content)
	if err != nil {
		logger.Error().Err(err).Msg("AI 分析失败")
		return
	}

	if msg.IsChatRoom {
		reply = fmt.Sprintf("%s %s", formatAtMention(msg.SenderName), reply)
	}

	logger.Info().Str("reply", reply).Msg("🤖 AI 回复")
	s.sendReply(target, reply)
}

func (s *WebhookService) sendReply(target, reply string) {
	reply = strings.ReplaceAll(reply, "\n", " ")
	reply = strings.ReplaceAll(reply, "\r", "")

	ret, err := s.scriptService.CallFuncSync("SendText", []interface{}{target, reply})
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

func selectReplyTarget(msg model.Message, talker string) string {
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