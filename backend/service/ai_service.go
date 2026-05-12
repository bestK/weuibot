package service

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/bestk/weuibot/pkg/logger"
	"github.com/go-resty/resty/v2"
)

type restyUnifiedLogger struct {
	debugToInfo bool
}

func (l *restyUnifiedLogger) Errorf(format string, v ...interface{}) {
	logger.Errorf(format, v...)
}

func (l *restyUnifiedLogger) Warnf(format string, v ...interface{}) {
	logger.Warnf(format, v...)
}

func (l *restyUnifiedLogger) Debugf(format string, v ...interface{}) {
	if l.debugToInfo {
		logger.Infof(format, v...)
		return
	}
	logger.Debugf(format, v...)
}

// OpenAIConfig OpenAI 配置
type OpenAIConfig struct {
	Provider string
	APIKey   string
	Model    string
	BaseURL  string
}

type AIProvider string

const (
	AIProviderOpenAI AIProvider = "openai"
	AIProviderClaude AIProvider = "claude"
)

type CompletionMode string

const (
	CompletionModeAuto      CompletionMode = "auto"
	CompletionModeChat      CompletionMode = "chat_completions"
	CompletionModeResponses CompletionMode = "responses"
)

// AIService AI 服务
type AIService struct {
	config     OpenAIConfig
	client     *resty.Client
	provider   AIProvider
	mode       CompletionMode
	known      atomic.Value
	logRequest bool
}

// ChatMessage OpenAI 聊天消息
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest OpenAI 聊天请求
type ChatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Temperature float64       `json:"temperature,omitempty"`
}

// ChatResponse OpenAI 聊天响应
type ChatResponse struct {
	ID      string `json:"id"`
	Choices []struct {
		Message ChatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}
type OpenAIHTTPError struct {
	StatusCode int
	Status     string
	Body       string
}

func (e *OpenAIHTTPError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("OpenAI 请求失败: %s", e.Status)
	}
	return fmt.Sprintf("OpenAI 请求失败: %s, body=%s", e.Status, e.Body)
}

type ResponsesRequest struct {
	Model           string                  `json:"model"`
	Input           []ResponsesInputMessage `json:"input"`
	MaxOutputTokens int                     `json:"max_output_tokens,omitempty"`
	Temperature     float64                 `json:"temperature,omitempty"`
}

type ResponsesInputMessage struct {
	Role    string                 `json:"role"`
	Content []ResponsesContentItem `json:"content"`
}

type ResponsesContentItem struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

type ResponsesResponse struct {
	OutputText string `json:"output_text,omitempty"`
	Output     []struct {
		Type    string `json:"type"`
		Role    string `json:"role"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text,omitempty"`
		} `json:"content"`
	} `json:"output"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type ClaudeMessagesRequest struct {
	Model       string          `json:"model"`
	System      string          `json:"system,omitempty"`
	Messages    []ClaudeMessage `json:"messages"`
	MaxTokens   int             `json:"max_tokens"`
	Temperature float64         `json:"temperature,omitempty"`
}

type ClaudeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ClaudeMessagesResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text,omitempty"`
	} `json:"content"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// NewAIService 创建 AI 服务
func NewAIService(provider, apiKey, model, baseURL, mode string, debugLog bool) *AIService {
	if model == "" {
		model = "gpt-3.5-turbo"
	}
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	parsedMode := parseCompletionMode(mode)
	parsedProvider := parseAIProvider(provider)

	client := resty.New().
		SetBaseURL(baseURL).
		SetHeader("Content-Type", "application/json").
		SetHeader("Authorization", "Bearer "+apiKey).
		SetLogger(&restyUnifiedLogger{debugToInfo: debugLog}).
		SetDebug(debugLog)
	if parsedProvider == AIProviderClaude {
		client.SetHeader("anthropic-version", "2023-06-01")
	}

	return &AIService{
		config: OpenAIConfig{
			Provider: provider,
			APIKey:   apiKey,
			Model:    model,
			BaseURL:  baseURL,
		},
		client:     client,
		provider:   parsedProvider,
		mode:       parsedMode,
		logRequest: debugLog,
	}
}

// AnalyzeAndReply 分析消息意图并生成回复
func (s *AIService) AnalyzeAndReply(senderName, content string) (string, error) {
	if s.config.APIKey == "" {
		return "", fmt.Errorf("AI API Key 未配置")
	}

	systemPrompt := `你是一个真实的微信用户。请根据收到的消息进行自然、口语化的回复。
回复要求：
1. 像真人一样聊天：语气自然、随和，不要太刻板或像个机器人。
2. 简洁明快：微信聊天通常比较简短，避免长篇大论。
3. 适当使用表情：可以适度使用微信常用的表情符号（如 [开心]、[握手]、[抱拳] 等，或者 emoji）。
4. 意图识别：如果是简单的打招呼，就回个语气词或同样的问候；如果是提问，就简洁地帮对方解决。
5. 纯文本回复：直接给出回复内容，不要包含"回复："或"AI："等前缀。
6. 社交礼仪：表现得像个有礼貌的朋友。`

	userPrompt := fmt.Sprintf("来自 %s 的消息：%s", senderName, content)

	req := ChatRequest{
		Model: s.config.Model,
		Messages: []ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		MaxTokens:   500,
		Temperature: 0.7,
	}

	reply, err := s.complete(req)
	if err != nil {
		return "", err
	}

	return reply, nil
}

func (s *AIService) complete(req ChatRequest) (string, error) {
	if s.provider == AIProviderClaude {
		return s.claudeMessagesCompletion(req)
	}

	mode := s.mode
	if mode == CompletionModeAuto {
		if known := s.known.Load(); known != nil {
			mode = known.(CompletionMode)
		}
	}

	switch mode {
	case CompletionModeChat:
		reply, err := s.chatCompletion(req)
		if err != nil {
			return "", err
		}
		return reply, nil
	case CompletionModeResponses:
		reply, err := s.responsesCompletion(req)
		if err != nil {
			return "", err
		}
		return reply, nil
	default:
		reply, err := s.chatCompletion(req)
		if err == nil {
			s.known.Store(CompletionModeChat)
			return reply, nil
		}
		if !shouldFallbackToResponses(err) {
			return "", err
		}

		respReply, respErr := s.responsesCompletion(req)
		if respErr == nil {
			s.known.Store(CompletionModeResponses)
			return respReply, nil
		}

		return "", fmt.Errorf("Chat Completions 失败（%v），Responses 也失败: %w", err, respErr)
	}
}

func parseAIProvider(provider string) AIProvider {
	p := strings.TrimSpace(strings.ToLower(provider))
	switch p {
	case "claude", "anthropic", "claude_compatible", "claude-compatible":
		return AIProviderClaude
	default:
		return AIProviderOpenAI
	}
}

func parseCompletionMode(mode string) CompletionMode {
	m := strings.TrimSpace(strings.ToLower(mode))
	switch m {
	case "", "auto":
		return CompletionModeAuto
	case "chat", "chat_completions", "chat-completions", "chatcompletions":
		return CompletionModeChat
	case "responses", "response":
		return CompletionModeResponses
	default:
		return CompletionModeAuto
	}
}

// chatCompletion 调用 OpenAI Chat Completion API
func (s *AIService) chatCompletion(req ChatRequest) (string, error) {
	var chatResp ChatResponse
	start := time.Now()

	resp, err := s.client.R().
		SetBody(req).
		SetResult(&chatResp).
		Post("/chat/completions")

	if err != nil {
		if s.logRequest {
			logger.Info().Str("endpoint", "/chat/completions").Dur("latency", time.Since(start)).Msg("AI 请求失败")
		}
		return "", fmt.Errorf("请求 OpenAI 失败: %w", err)
	}

	if !resp.IsSuccess() {
		if s.logRequest {
			logger.Info().Str("endpoint", "/chat/completions").Int("status", resp.StatusCode()).Dur("latency", time.Since(start)).Msg("AI 响应失败")
		}
		return "", &OpenAIHTTPError{StatusCode: resp.StatusCode(), Status: resp.Status(), Body: resp.String()}
	}
	if s.logRequest {
		logger.Info().Str("endpoint", "/chat/completions").Int("status", resp.StatusCode()).Dur("latency", time.Since(start)).Msg("AI 请求")
	}

	if chatResp.Error != nil {
		return "", fmt.Errorf("OpenAI 错误: %s", chatResp.Error.Message)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("OpenAI 返回空响应")
	}

	return chatResp.Choices[0].Message.Content, nil
}

func (s *AIService) responsesCompletion(chatReq ChatRequest) (string, error) {
	respReq := chatToResponsesRequest(chatReq)
	var respResp ResponsesResponse
	start := time.Now()

	resp, err := s.client.R().
		SetBody(respReq).
		SetResult(&respResp).
		Post("/responses")
	if err != nil {
		if s.logRequest {
			logger.Info().Str("endpoint", "/responses").Dur("latency", time.Since(start)).Msg("AI 请求失败")
		}
		return "", fmt.Errorf("请求 OpenAI Responses 失败: %w", err)
	}
	if !resp.IsSuccess() {
		if s.logRequest {
			logger.Info().Str("endpoint", "/responses").Int("status", resp.StatusCode()).Dur("latency", time.Since(start)).Msg("AI 响应失败")
		}
		return "", &OpenAIHTTPError{StatusCode: resp.StatusCode(), Status: resp.Status(), Body: resp.String()}
	}
	if s.logRequest {
		logger.Info().Str("endpoint", "/responses").Int("status", resp.StatusCode()).Dur("latency", time.Since(start)).Msg("AI 请求")
	}
	if respResp.Error != nil {
		return "", fmt.Errorf("OpenAI Responses 错误: %s", respResp.Error.Message)
	}

	text := extractResponsesText(respResp)
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("OpenAI Responses 返回空响应")
	}
	return text, nil
}

func (s *AIService) claudeMessagesCompletion(chatReq ChatRequest) (string, error) {
	claudeReq := chatToClaudeMessagesRequest(chatReq)
	var claudeResp ClaudeMessagesResponse
	start := time.Now()

	resp, err := s.client.R().
		SetBody(claudeReq).
		SetResult(&claudeResp).
		Post("/messages")
	if err != nil {
		if s.logRequest {
			logger.Info().Str("endpoint", "/messages").Dur("latency", time.Since(start)).Msg("AI 请求失败")
		}
		return "", fmt.Errorf("请求 Claude Messages 失败: %w", err)
	}
	if !resp.IsSuccess() {
		if s.logRequest {
			logger.Info().Str("endpoint", "/messages").Int("status", resp.StatusCode()).Dur("latency", time.Since(start)).Msg("AI 响应失败")
		}
		return "", &OpenAIHTTPError{StatusCode: resp.StatusCode(), Status: resp.Status(), Body: resp.String()}
	}
	if s.logRequest {
		logger.Info().Str("endpoint", "/messages").Int("status", resp.StatusCode()).Dur("latency", time.Since(start)).Msg("AI 请求")
	}
	if claudeResp.Error != nil {
		return "", fmt.Errorf("Claude Messages 错误: %s", claudeResp.Error.Message)
	}

	for _, item := range claudeResp.Content {
		if item.Type == "text" && strings.TrimSpace(item.Text) != "" {
			return item.Text, nil
		}
	}

	return "", fmt.Errorf("Claude Messages 返回空响应")
}

func chatToClaudeMessagesRequest(chatReq ChatRequest) ClaudeMessagesRequest {
	claudeMessages := make([]ClaudeMessage, 0, len(chatReq.Messages))
	systems := make([]string, 0, 1)
	for _, m := range chatReq.Messages {
		if m.Role == "system" {
			systems = append(systems, m.Content)
			continue
		}
		role := m.Role
		if role != "assistant" {
			role = "user"
		}
		claudeMessages = append(claudeMessages, ClaudeMessage{Role: role, Content: m.Content})
	}

	return ClaudeMessagesRequest{
		Model:       chatReq.Model,
		System:      strings.Join(systems, "\n"),
		Messages:    claudeMessages,
		MaxTokens:   chatReq.MaxTokens,
		Temperature: chatReq.Temperature,
	}
}

func chatToResponsesRequest(chatReq ChatRequest) ResponsesRequest {
	input := make([]ResponsesInputMessage, 0, len(chatReq.Messages))
	for _, m := range chatReq.Messages {
		input = append(input, ResponsesInputMessage{
			Role: m.Role,
			Content: []ResponsesContentItem{{
				Type: "input_text",
				Text: m.Content,
			}},
		})
	}

	return ResponsesRequest{
		Model:           chatReq.Model,
		Input:           input,
		MaxOutputTokens: chatReq.MaxTokens,
		Temperature:     chatReq.Temperature,
	}
}

func extractResponsesText(resp ResponsesResponse) string {
	if strings.TrimSpace(resp.OutputText) != "" {
		return resp.OutputText
	}

	for _, out := range resp.Output {
		for _, c := range out.Content {
			if c.Text == "" {
				continue
			}
			switch c.Type {
			case "output_text", "text":
				return c.Text
			}
		}
	}

	return ""
}

func shouldFallbackToResponses(err error) bool {
	var httpErr *OpenAIHTTPError
	if !errors.As(err, &httpErr) {
		return false
	}

	switch httpErr.StatusCode {
	case 404, 405, 415, 501:
		return true
	case 400:
		body := strings.ToLower(httpErr.Body)
		if strings.Contains(body, "responses") {
			return true
		}
		if strings.Contains(body, "messages") && (strings.Contains(body, "unknown") || strings.Contains(body, "unrecognized") || strings.Contains(body, "unexpected") || strings.Contains(body, "not allowed")) {
			return true
		}
		if strings.Contains(body, "input") && strings.Contains(body, "required") {
			return true
		}
	}

	return false
}
