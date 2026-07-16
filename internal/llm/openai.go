package llm

import (
	"context"
	"fmt"

	"github.com/codemate/codemate/internal/config"
	"github.com/codemate/codemate/internal/prompt"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/shared"
)

type openAIProvider struct {
	cfg    config.ProviderConfig
	client openai.Client
}

func newOpenAI(cfg config.ProviderConfig) (Provider, error) {
	opts := []option.RequestOption{
		option.WithAPIKey(cfg.APIKey),
	}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	// 阻止 SDK 从环境变量读取默认值
	opts = append(opts, option.WithEnvironmentProduction())
	return &openAIProvider{
		cfg:    cfg,
		client: openai.NewClient(opts...),
	}, nil
}

func (p *openAIProvider) Name() string  { return p.cfg.Name }
func (p *openAIProvider) Model() string { return p.cfg.Model }

func (p *openAIProvider) Stream(ctx context.Context, msgs []Message) <-chan StreamEvent {
	eventCh := make(chan StreamEvent, 64)

	go func() {
		defer close(eventCh)

		params := p.buildParams(msgs)
		stream := p.client.Chat.Completions.NewStreaming(ctx, params)

		for stream.Next() {
			chunk := stream.Current()
			select {
			case <-ctx.Done():
				return
			default:
			}

			for _, choice := range chunk.Choices {
				if choice.Delta.Content != "" {
					select {
					case eventCh <- StreamEvent{Text: choice.Delta.Content}:
					case <-ctx.Done():
						return
					}
				}
			}
		}

		if err := stream.Err(); err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				eventCh <- StreamEvent{Err: fmt.Errorf("流读取错误: %w", err)}
			}
		} else {
			eventCh <- StreamEvent{Done: true}
		}
	}()

	return eventCh
}

func (p *openAIProvider) buildParams(msgs []Message) openai.ChatCompletionNewParams {
	params := openai.ChatCompletionNewParams{
		Model: shared.ChatModel(p.cfg.Model),
	}

	// system prompt
	params.Messages = append(params.Messages, openai.ChatCompletionMessageParamUnion{
		OfSystem: &openai.ChatCompletionSystemMessageParam{
			Content: openai.ChatCompletionSystemMessageParamContentUnion{
				OfString: openai.String(prompt.SystemPrompt),
			},
		},
	})

	for _, m := range msgs {
		switch m.Role {
		case "assistant":
			params.Messages = append(params.Messages, openai.ChatCompletionMessageParamUnion{
				OfAssistant: &openai.ChatCompletionAssistantMessageParam{
					Content: openai.ChatCompletionAssistantMessageParamContentUnion{
						OfString: openai.String(m.Content),
					},
				},
			})
		default:
			params.Messages = append(params.Messages, openai.ChatCompletionMessageParamUnion{
				OfUser: &openai.ChatCompletionUserMessageParam{
					Content: openai.ChatCompletionUserMessageParamContentUnion{
						OfString: openai.String(m.Content),
					},
				},
			})
		}
	}

	return params
}
