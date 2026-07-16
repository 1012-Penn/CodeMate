package llm

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/codemate/codemate/internal/config"
	"github.com/codemate/codemate/internal/prompt"
)

type anthropicProvider struct {
	cfg    config.ProviderConfig
	client anthropic.Client
}

func newAnthropic(cfg config.ProviderConfig) (Provider, error) {
	opts := []option.RequestOption{
		option.WithAPIKey(cfg.APIKey),
	}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	return &anthropicProvider{
		cfg:    cfg,
		client: anthropic.NewClient(opts...),
	}, nil
}

func (p *anthropicProvider) Name() string  { return p.cfg.Name }
func (p *anthropicProvider) Model() string { return p.cfg.Model }

func (p *anthropicProvider) Stream(ctx context.Context, msgs []Message) <-chan StreamEvent {
	eventCh := make(chan StreamEvent, 64)

	go func() {
		defer close(eventCh)

		params := p.buildParams(msgs)
		stream := p.client.Messages.NewStreaming(ctx, params)

		for stream.Next() {
			event := stream.Current()
			select {
			case <-ctx.Done():
				return
			default:
			}

			switch event.Type {
			case "content_block_delta":
				delta := event.AsContentBlockDelta()
				switch delta.Delta.Type {
				case "text_delta":
					select {
					case eventCh <- StreamEvent{Text: delta.Delta.Text}:
					case <-ctx.Done():
						return
					}
				case "thinking_delta":
					// 接收即丢弃（F5）
				}

			case "message_stop":
				select {
				case eventCh <- StreamEvent{Done: true}:
				case <-ctx.Done():
				}
				return

			case "error":
				select {
				case eventCh <- StreamEvent{Err: fmt.Errorf("API 错误: %s", event.Type)}:
				case <-ctx.Done():
				}
				return
			}
		}

		if err := stream.Err(); err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				eventCh <- StreamEvent{Err: fmt.Errorf("流读取错误: %w", err)}
			}
		}
	}()

	return eventCh
}

func (p *anthropicProvider) buildParams(msgs []Message) anthropic.MessageNewParams {
	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(p.cfg.Model),
		MaxTokens: 8192,
		System: []anthropic.TextBlockParam{
			{Text: prompt.SystemPrompt},
		},
	}

	if p.cfg.Thinking {
		params.MaxTokens = 16384
		params.Thinking = anthropic.ThinkingConfigParamUnion{
			OfEnabled: &anthropic.ThinkingConfigEnabledParam{
				BudgetTokens: 16000,
			},
		}
	}

	for _, m := range msgs {
		block := anthropic.NewTextBlock(m.Content)
		var msg anthropic.MessageParam
		switch m.Role {
		case "assistant":
			msg = anthropic.NewAssistantMessage(block)
		default:
			msg = anthropic.NewUserMessage(block)
		}
		params.Messages = append(params.Messages, msg)
	}

	return params
}
