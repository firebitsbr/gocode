package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/maurorisonho/gocode/internal/config"
)

// MistralProvider implements Mistral AI integration
type MistralProvider struct {
	client  *http.Client
	config  config.ProviderConfig
	baseURL string
}

// NewMistralProvider creates a new Mistral provider
func NewMistralProvider(cfg config.ProviderConfig) (*MistralProvider, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("Mistral API key is required")
	}

	return &MistralProvider{
		client:  &http.Client{},
		config:  cfg,
		baseURL: "https://api.mistral.ai/v1",
	}, nil
}

// mistralChatRequest represents a Mistral chat request
type mistralChatRequest struct {
	Model       string           `json:"model"`
	Messages    []mistralMessage `json:"messages"`
	Temperature *float64         `json:"temperature,omitempty"`
	TopP        *float64         `json:"top_p,omitempty"`
	MaxTokens   *int             `json:"max_tokens,omitempty"`
	Stream      bool             `json:"stream"`
	Tools       []mistralTool    `json:"tools,omitempty"`
}

type mistralMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type mistralTool struct {
	Type     string              `json:"type"`
	Function mistralToolFunction `json:"function"`
}

type mistralToolFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

type mistralChatResponse struct {
	ID      string          `json:"id"`
	Object  string          `json:"object"`
	Created int64           `json:"created"`
	Model   string          `json:"model"`
	Choices []mistralChoice `json:"choices"`
	Usage   mistralUsage    `json:"usage"`
}

type mistralChoice struct {
	Index        int            `json:"index"`
	Message      mistralMessage `json:"message"`
	FinishReason string         `json:"finish_reason"`
}

type mistralUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// Chat sends a chat request to Mistral
func (p *MistralProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	// Convert messages
	messages := make([]mistralMessage, 0, len(req.Messages))

	// Add system message if provided
	if req.SystemPrompt != "" {
		messages = append(messages, mistralMessage{
			Role:    "system",
			Content: req.SystemPrompt,
		})
	}

	// Add user messages
	for _, msg := range req.Messages {
		role := msg.Role
		if role == "" {
			role = "user"
		}
		messages = append(messages, mistralMessage{
			Role:    role,
			Content: msg.Content,
		})
	}

	// Convert tools
	var tools []mistralTool
	if len(req.Tools) > 0 {
		tools = make([]mistralTool, 0, len(req.Tools))
		for _, tool := range req.Tools {
			tools = append(tools, mistralTool{
				Type: "function",
				Function: mistralToolFunction{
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
		model = "mistral-large-latest"
	}

	// Build request
	mistralReq := mistralChatRequest{
		Model:    model,
		Messages: messages,
		Stream:   false,
	}

	if req.Temperature > 0 {
		mistralReq.Temperature = &req.Temperature
	}
	if req.TopP > 0 {
		mistralReq.TopP = &req.TopP
	}
	if req.MaxTokens > 0 {
		mistralReq.MaxTokens = &req.MaxTokens
	}
	if len(tools) > 0 {
		mistralReq.Tools = tools
	}

	// Marshal request
	jsonData, err := json.Marshal(mistralReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/chat/completions", bytes.NewReader(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.config.APIKey)

	// Send request
	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	// Parse response
	var mistralResp mistralChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&mistralResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Convert to ChatResponse
	response := &ChatResponse{
		Usage: Usage{
			InputTokens:  mistralResp.Usage.PromptTokens,
			OutputTokens: mistralResp.Usage.CompletionTokens,
		},
	}

	if len(mistralResp.Choices) > 0 {
		choice := mistralResp.Choices[0]
		response.Content = choice.Message.Content
		response.StopReason = choice.FinishReason
	}

	return response, nil
}

// StreamChat sends a streaming chat request to Mistral
func (p *MistralProvider) StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error) {
	// For now, use non-streaming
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

// GetModels returns available Mistral models
func (p *MistralProvider) GetModels() []ModelInfo {
	return []ModelInfo{
		{
			ProviderID:  "mistral",
			ModelID:     "mistral-large-latest",
			Description: "Mistral Large - Most capable model",
			Cost:        "$3/$9 per 1M tokens",
		},
		{
			ProviderID:  "mistral",
			ModelID:     "mistral-medium-latest",
			Description: "Mistral Medium - Balanced performance",
			Cost:        "$2.7/$8.1 per 1M tokens",
		},
		{
			ProviderID:  "mistral",
			ModelID:     "mistral-small-latest",
			Description: "Mistral Small - Fast and efficient",
			Cost:        "$1/$3 per 1M tokens",
		},
		{
			ProviderID:  "mistral",
			ModelID:     "codestral-latest",
			Description: "Codestral - Specialized for code generation",
			Cost:        "$1/$3 per 1M tokens",
		},
		{
			ProviderID:  "mistral",
			ModelID:     "open-mistral-nemo",
			Description: "Open Mistral Nemo - Open source model",
			Cost:        "$0.3/$0.3 per 1M tokens",
		},
	}
}
