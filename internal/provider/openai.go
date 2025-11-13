package provider

import (
	"context"
	"errors"
	"fmt"
	"io"

	openai "github.com/sashabaranov/go-openai"
	"github.com/maurorisonho/gocode/internal/config"
)

// OpenAIProvider implements OpenAI GPT integration
type OpenAIProvider struct {
	client *openai.Client
	config config.ProviderConfig
}

// NewOpenAIProvider creates a new OpenAI provider
func NewOpenAIProvider(cfg config.ProviderConfig) (*OpenAIProvider, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("OpenAI API key is required")
	}

	client := openai.NewClient(cfg.APIKey)

	return &OpenAIProvider{
		client: client,
		config: cfg,
	}, nil
}

// Chat sends a chat request to OpenAI
func (p *OpenAIProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	// Convert messages
	messages := make([]openai.ChatCompletionMessage, 0, len(req.Messages))

	// Add system prompt if provided
	if req.SystemPrompt != "" {
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleSystem,
			Content: req.SystemPrompt,
		})
	}

	// Add user messages
	for _, msg := range req.Messages {
		role := openai.ChatMessageRoleUser
		if msg.Role == "assistant" {
			role = openai.ChatMessageRoleAssistant
		}
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    role,
			Content: msg.Content,
		})
	}

	// Convert tools
	var tools []openai.Tool
	if len(req.Tools) > 0 {
		tools = make([]openai.Tool, 0, len(req.Tools))
		for _, tool := range req.Tools {
			tools = append(tools, openai.Tool{
				Type: openai.ToolTypeFunction,
				Function: &openai.FunctionDefinition{
					Name:        tool.Name,
					Description: tool.Description,
					Parameters:  tool.Parameters,
				},
			})
		}
	}

	// Default model if not specified
	model := req.Model
	if model == "" {
		model = p.config.DefaultModel
	}
	if model == "" {
		model = "gpt-4o"
	}

	// Build request
	chatReq := openai.ChatCompletionRequest{
		Model:       model,
		Messages:    messages,
		MaxTokens:   req.MaxTokens,
		Temperature: float32(req.Temperature),
		TopP:        float32(req.TopP),
	}

	if len(tools) > 0 {
		chatReq.Tools = tools
	}

	// Send request
	resp, err := p.client.CreateChatCompletion(ctx, chatReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create chat completion: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, errors.New("no response choices returned")
	}

	// Parse response
	choice := resp.Choices[0]
	response := &ChatResponse{
		Content:    choice.Message.Content,
		StopReason: string(choice.FinishReason),
		Usage: Usage{
			InputTokens:  resp.Usage.PromptTokens,
			OutputTokens: resp.Usage.CompletionTokens,
		},
	}

	// Extract tool calls
	if len(choice.Message.ToolCalls) > 0 {
		response.ToolCalls = make([]ToolCall, 0, len(choice.Message.ToolCalls))
		for _, tc := range choice.Message.ToolCalls {
			// Parse JSON arguments
			var input map[string]any
			if tc.Function.Arguments != "" {
				// Note: In production, parse JSON properly
				input = map[string]any{"raw": tc.Function.Arguments}
			}

			response.ToolCalls = append(response.ToolCalls, ToolCall{
				ID:    tc.ID,
				Name:  tc.Function.Name,
				Input: input,
			})
		}
	}

	return response, nil
}

// StreamChat sends a streaming chat request to OpenAI
func (p *OpenAIProvider) StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error) {
	// Convert messages
	messages := make([]openai.ChatCompletionMessage, 0, len(req.Messages))

	// Add system prompt if provided
	if req.SystemPrompt != "" {
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleSystem,
			Content: req.SystemPrompt,
		})
	}

	// Add user messages
	for _, msg := range req.Messages {
		role := openai.ChatMessageRoleUser
		if msg.Role == "assistant" {
			role = openai.ChatMessageRoleAssistant
		}
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    role,
			Content: msg.Content,
		})
	}

	// Convert tools
	var tools []openai.Tool
	if len(req.Tools) > 0 {
		tools = make([]openai.Tool, 0, len(req.Tools))
		for _, tool := range req.Tools {
			tools = append(tools, openai.Tool{
				Type: openai.ToolTypeFunction,
				Function: &openai.FunctionDefinition{
					Name:        tool.Name,
					Description: tool.Description,
					Parameters:  tool.Parameters,
				},
			})
		}
	}

	// Default model
	model := req.Model
	if model == "" {
		model = p.config.DefaultModel
	}
	if model == "" {
		model = "gpt-4o"
	}

	// Build request
	chatReq := openai.ChatCompletionRequest{
		Model:       model,
		Messages:    messages,
		MaxTokens:   req.MaxTokens,
		Temperature: float32(req.Temperature),
		TopP:        float32(req.TopP),
		Stream:      true,
	}

	if len(tools) > 0 {
		chatReq.Tools = tools
	}

	// Create event channel
	eventChan := make(chan StreamEvent, 10)

	// Start streaming in goroutine
	go func() {
		defer close(eventChan)

		stream, err := p.client.CreateChatCompletionStream(ctx, chatReq)
		if err != nil {
			eventChan <- StreamEvent{
				Type:  "error",
				Error: fmt.Errorf("failed to create stream: %w", err),
			}
			return
		}
		defer stream.Close()

		for {
			response, err := stream.Recv()
			if errors.Is(err, io.EOF) {
				eventChan <- StreamEvent{
					Type: "message_stop",
				}
				break
			}
			if err != nil {
				eventChan <- StreamEvent{
					Type:  "error",
					Error: fmt.Errorf("stream error: %w", err),
				}
				return
			}

			// Extract content delta
			if len(response.Choices) > 0 {
				delta := response.Choices[0].Delta
				if delta.Content != "" {
					eventChan <- StreamEvent{
						Type:    "content_delta",
						Content: delta.Content,
					}
				}

				// Handle tool calls
				if len(delta.ToolCalls) > 0 {
					for _, tc := range delta.ToolCalls {
						var input map[string]any
						if tc.Function.Arguments != "" {
							input = map[string]any{"raw": tc.Function.Arguments}
						}

						eventChan <- StreamEvent{
							Type: "tool_call",
							ToolCall: &ToolCall{
								ID:    tc.ID,
								Name:  tc.Function.Name,
								Input: input,
							},
						}
					}
				}
			}
		}
	}()

	return eventChan, nil
}

// GetModels returns available OpenAI models
func (p *OpenAIProvider) GetModels() []ModelInfo {
	return []ModelInfo{
		{
			ProviderID:  "openai",
			ModelID:     "gpt-4o",
			Description: "GPT-4o - Most capable multimodal model",
			Cost:        "$2.50/$10 per 1M tokens",
		},
		{
			ProviderID:  "openai",
			ModelID:     "gpt-4o-mini",
			Description: "GPT-4o Mini - Fast and affordable",
			Cost:        "$0.15/$0.60 per 1M tokens",
		},
		{
			ProviderID:  "openai",
			ModelID:     "gpt-4-turbo",
			Description: "GPT-4 Turbo - Previous generation flagship",
			Cost:        "$10/$30 per 1M tokens",
		},
		{
			ProviderID:  "openai",
			ModelID:     "o1-preview",
			Description: "o1 Preview - Advanced reasoning model",
			Cost:        "$15/$60 per 1M tokens",
		},
	}
}
