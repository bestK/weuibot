package service

import (
	"fmt"

	"github.com/go-resty/resty/v2"
)

// OpenAIConfig OpenAI 配置
type OpenAIConfig struct {
	APIKey  string
	Model   string
	BaseURL string
}

// AIService AI 服务
type AIService struct {
	config OpenAIConfig
	client *resty.Client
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

// NewAIService 创建 AI 服务
func NewAIService(apiKey, model, baseURL string) *AIService {
	if model == "" {
		model = "gpt-3.5-turbo"
	}
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	client := resty.New().
		SetBaseURL(baseURL).
		SetHeader("Content-Type", "application/json").
		SetHeader("Authorization", "Bearer "+apiKey)

	return &AIService{
		config: OpenAIConfig{
			APIKey:  apiKey,
			Model:   model,
			BaseURL: baseURL,
		},
		client: client,
	}
}

// AnalyzeAndReply 分析消息意图并生成回复
func (s *AIService) AnalyzeAndReply(senderName, content string) (string, error) {
	if s.config.APIKey == "" {
		return "", fmt.Errorf("OpenAI API Key 未配置")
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

	reply, err := s.chatCompletion(req)
	if err != nil {
		return "", err
	}

	return reply, nil
}

// chatCompletion 调用 OpenAI Chat Completion API
func (s *AIService) chatCompletion(req ChatRequest) (string, error) {
	var chatResp ChatResponse

	resp, err := s.client.R().
		SetBody(req).
		SetResult(&chatResp).
		Post("/chat/completions")

	if err != nil {
		return "", fmt.Errorf("请求 OpenAI 失败: %w", err)
	}

	if !resp.IsSuccess() {
		return "", fmt.Errorf("OpenAI 请求失败: %s", resp.Status())
	}

	if chatResp.Error != nil {
		return "", fmt.Errorf("OpenAI 错误: %s", chatResp.Error.Message)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("OpenAI 返回空响应")
	}

	return chatResp.Choices[0].Message.Content, nil
}
