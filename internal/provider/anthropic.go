package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	anthropic "github.com/liushuangls/go-anthropic/v2"
	"github.com/maurorisonho/gocode/internal/config"
)

// AnthropicProvider implements Anthropic Claude integration
type AnthropicProvider struct {
	client *anthropic.Client
	config config.ProviderConfig
}

// NewAnthropicProvider creates a new Anthropic provider
func NewAnthropicProvider(cfg config.ProviderConfig) (*AnthropicProvider, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("Anthropic API key is required")
	}

	client := anthropic.NewClient(cfg.APIKey)

	return &AnthropicProvider{
		client: client,
		config: cfg,
	}, nil
}

// Chat sends a chat request to Anthropic
func (p *AnthropicProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	// Convert messages
	messages := make([]anthropic.Message, 0, len(req.Messages))
	for _, msg := range req.Messages {
		role := msg.Role
		if role == "" {
			role = "user"
		}
		messages = append(messages, anthropic.NewUserTextMessage(msg.Content))
	}

	// Convert tools
	var tools []anthropic.ToolDefinition
	if len(req.Tools) > 0 {
		tools = make([]anthropic.ToolDefinition, 0, len(req.Tools))
		for _, tool := range req.Tools {
			// Convert parameters to JSON and back to interface{}
			paramsJSON, _ := json.Marshal(tool.Parameters)
			var inputSchema interface{}
			_ = json.Unmarshal(paramsJSON, &inputSchema)

			tools = append(tools, anthropic.ToolDefinition{
				Name:        tool.Name,
				Description: tool.Description,
				InputSchema: inputSchema,
			})
		}
	}

	// Default model
	model := req.Model
	if model == "" {
		model = p.config.DefaultModel
	}
	if model == "" {
		model = "claude-3-5-sonnet-20241022"
	} // Default max tokens
	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = 4096
	}

	// Convert temperature and topP to float32 pointers
	var temp *float32
	var topP *float32
	if req.Temperature > 0 {
		t := float32(req.Temperature)
		temp = &t
	}
	if req.TopP > 0 {
		tp := float32(req.TopP)
		topP = &tp
	}

	// Build request
	chatReq := anthropic.MessagesRequest{
		Model:       anthropic.Model(model),
		Messages:    messages,
		MaxTokens:   maxTokens,
		Temperature: temp,
		TopP:        topP,
	}

	// Add system prompt if provided
	if req.SystemPrompt != "" {
		chatReq.System = req.SystemPrompt
	}

	// Add tools if provided
	if len(tools) > 0 {
		chatReq.Tools = tools
	}

	// Send request
	resp, err := p.client.CreateMessages(ctx, chatReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create messages: %w", err)
	}

	// Parse response
	response := &ChatResponse{
		StopReason: string(resp.StopReason),
		Usage: Usage{
			InputTokens:  resp.Usage.InputTokens,
			OutputTokens: resp.Usage.OutputTokens,
		},
	}

	// Extract content
	for _, content := range resp.Content {
		if content.Type == anthropic.MessagesContentTypeText {
			if content.Text != nil {
				response.Content += *content.Text
			}
		}
	}

	return response, nil
}

// StreamChat sends a streaming chat request to Anthropic
func (p *AnthropicProvider) StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error) {
	// For now, just use non-streaming
	eventChan := make(chan StreamEvent, 1)

	go func() {
		defer close(eventChan)

		resp, err := p.Chat(ctx, req)
		if err != nil {
			eventChan <- StreamEvent{
				Type:  "error",
				Error: err,
			}
			return
		}

		eventChan <- StreamEvent{
			Type:    "content_delta",
			Content: resp.Content,
		}

		eventChan <- StreamEvent{
			Type: "message_stop",
		}
	}()

	return eventChan, nil
}

// GetModels returns available Anthropic models
func (p *AnthropicProvider) GetModels() []ModelInfo {
	return []ModelInfo{
		{
			ProviderID:  "anthropic",
			ModelID:     "claude-3-5-sonnet-20241022",
			Description: "Claude 3.5 Sonnet - Most intelligent model",
			Cost:        "$3/$15 per 1M tokens",
		},
		{
			ProviderID:  "anthropic",
			ModelID:     "claude-3-5-haiku-20241022",
			Description: "Claude 3.5 Haiku - Fastest model",
			Cost:        "$0.80/$4 per 1M tokens",
		},
		{
			ProviderID:  "anthropic",
			ModelID:     "claude-3-opus-20240229",
			Description: "Claude 3 Opus - Most powerful model",
			Cost:        "$15/$75 per 1M tokens",
		},
	}
}
