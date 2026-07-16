package conversation

import "github.com/codemate/codemate/internal/llm"

// Conversation 管理多轮对话历史
type Conversation struct {
	Messages []llm.Message
}

// New 创建新的对话
func New() *Conversation {
	return &Conversation{
		Messages: make([]llm.Message, 0),
	}
}

// AddUser 添加用户消息
func (c *Conversation) AddUser(content string) {
	c.Messages = append(c.Messages, llm.Message{Role: "user", Content: content})
}

// AddAssistant 添加助手消息（流结束后调用）
func (c *Conversation) AddAssistant(content string) {
	c.Messages = append(c.Messages, llm.Message{Role: "assistant", Content: content})
}

// GetMessages 返回当前对话历史
func (c *Conversation) GetMessages() []llm.Message {
	return c.Messages
}
