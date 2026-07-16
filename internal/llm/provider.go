package llm

import (
	"context"
	"fmt"

	"github.com/codemate/codemate/internal/config"
)

// Message 表示对话中的一轮
type Message struct {
	Role    string // "user" | "assistant"
	Content string
}

// StreamEvent 是流式事件
type StreamEvent struct {
	Text string // 文本增量
	Done bool  // 本轮正常结束
	Err  error // 出错（与 Done 互斥）
}

// Provider 是所有 LLM 后端必须实现的接口
type Provider interface {
	// Name 返回可读的供应商名称（状态栏左侧显示）
	Name() string
	// Model 返回当前使用的模型标识符（状态栏右侧显示）
	Model() string
	// Stream 发起一轮流式对话
	// 通过 channel 吐出文本增量/结束/错误
	// ctx 取消即终止
	Stream(ctx context.Context, msgs []Message) <-chan StreamEvent
}

// New 按 protocol 构造适配器
func New(cfg config.ProviderConfig) (Provider, error) {
	switch cfg.Protocol {
	case "anthropic":
		return newAnthropic(cfg)
	case "openai":
		return newOpenAI(cfg)
	default:
		return nil, fmt.Errorf("不支持的协议: %s", cfg.Protocol)
	}
}
