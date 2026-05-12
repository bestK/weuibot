package model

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