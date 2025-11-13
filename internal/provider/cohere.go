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

// CohereProvider implements Cohere integration
type CohereProvider struct {
	client  *http.Client
	config  config.ProviderConfig
	baseURL string
}

// NewCohereProvider creates a new Cohere provider
func NewCohereProvider(cfg config.ProviderConfig) (*CohereProvider, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("Cohere API key is required")
	}

	return &CohereProvider{
		client:  &http.Client{},
		config:  cfg,
		baseURL: "https://api.cohere.ai/v1",
	}, nil
}

// cohereChatRequest represents a Cohere chat request
type cohereChatRequest struct {
	Model       string          `json:"model"`
	Message     string          `json:"message"`
	ChatHistory []cohereMessage `json:"chat_history,omitempty"`
	Preamble    string          `json:"preamble,omitempty"`
	Temperature *float64        `json:"temperature,omitempty"`
	MaxTokens   *int            `json:"max_tokens,omitempty"`
	P           *float64        `json:"p,omitempty"`
	Tools       []cohereTool    `json:"tools,omitempty"`
}

type cohereMessage struct {
	Role    string `json:"role"`
	Message string `json:"message"`
}

type cohereTool struct {
	Name                 string                 `json:"name"`
	Description          string                 `json:"description"`
	ParameterDefinitions map[string]cohereParam `json:"parameter_definitions"`
}

type cohereParam struct {
	Description string `json:"description"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
}

type cohereChatResponse struct {
	Text         string           `json:"text"`
	GenerationID string           `json:"generation_id"`
	FinishReason string           `json:"finish_reason"`
	Meta         cohereMeta       `json:"meta"`
	ToolCalls    []cohereToolCall `json:"tool_calls,omitempty"`
}

type cohereMeta struct {
	APIVersion struct {
		Version string `json:"version"`
	} `json:"api_version"`
	BilledUnits struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"billed_units"`
}

type cohereToolCall struct {
	Name       string                 `json:"name"`
	Parameters map[string]interface{} `json:"parameters"`
}

// Chat sends a chat request to Cohere
func (p *CohereProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	// Convert messages
	var chatHistory []cohereMessage
	var lastMessage string

	for i, msg := range req.Messages {
		role := msg.Role
		if role == "assistant" {
			role = "CHATBOT"
		} else {
			role = "USER"
		}

		// Last message is sent separately
		if i == len(req.Messages)-1 {
			lastMessage = msg.Content
		} else {
			chatHistory = append(chatHistory, cohereMessage{
				Role:    role,
				Message: msg.Content,
			})
		}
	}

	// Convert tools
	var tools []cohereTool
	if len(req.Tools) > 0 {
		tools = make([]cohereTool, 0, len(req.Tools))
		for _, tool := range req.Tools {
			paramDefs := make(map[string]cohereParam)

			// Extract parameters from map
			if props, ok := tool.Parameters["properties"].(map[string]any); ok {
				for name, prop := range props {
					if propMap, ok := prop.(map[string]any); ok {
						paramType := "string"
						if t, ok := propMap["type"].(string); ok {
							paramType = t
						}

						desc := ""
						if d, ok := propMap["description"].(string); ok {
							desc = d
						}

						paramDefs[name] = cohereParam{
							Type:        paramType,
							Description: desc,
							Required:    false,
						}
					}
				}
			}

			tools = append(tools, cohereTool{
				Name:                 tool.Name,
				Description:          tool.Description,
				ParameterDefinitions: paramDefs,
			})
		}
	}

	// Default model
	model := req.Model
	if model == "" {
		model = p.config.DefaultModel
	}
	if model == "" {
		model = "command-r-plus"
	}

	// Build request
	cohereReq := cohereChatRequest{
		Model:       model,
		Message:     lastMessage,
		ChatHistory: chatHistory,
	}

	if req.SystemPrompt != "" {
		cohereReq.Preamble = req.SystemPrompt
	}
	if req.Temperature > 0 {
		cohereReq.Temperature = &req.Temperature
	}
	if req.TopP > 0 {
		cohereReq.P = &req.TopP
	}
	if req.MaxTokens > 0 {
		cohereReq.MaxTokens = &req.MaxTokens
	}
	if len(tools) > 0 {
		cohereReq.Tools = tools
	}

	// Marshal request
	jsonData, err := json.Marshal(cohereReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/chat", bytes.NewReader(jsonData))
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
	var cohereResp cohereChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&cohereResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Convert to ChatResponse
	response := &ChatResponse{
		Content:    cohereResp.Text,
		StopReason: cohereResp.FinishReason,
		Usage: Usage{
			InputTokens:  cohereResp.Meta.BilledUnits.InputTokens,
			OutputTokens: cohereResp.Meta.BilledUnits.OutputTokens,
		},
	}

	// Convert tool calls
	if len(cohereResp.ToolCalls) > 0 {
		response.ToolCalls = make([]ToolCall, 0, len(cohereResp.ToolCalls))
		for _, tc := range cohereResp.ToolCalls {
			response.ToolCalls = append(response.ToolCalls, ToolCall{
				ID:    tc.Name,
				Name:  tc.Name,
				Input: tc.Parameters,
			})
		}
	}

	return response, nil
}

// StreamChat sends a streaming chat request to Cohere
func (p *CohereProvider) StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error) {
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

// GetModels returns available Cohere models
func (p *CohereProvider) GetModels() []ModelInfo {
	return []ModelInfo{
		{
			ProviderID:  "cohere",
			ModelID:     "command-r-plus",
			Description: "Command R+ - Most capable for complex tasks",
			Cost:        "$3/$15 per 1M tokens",
		},
		{
			ProviderID:  "cohere",
			ModelID:     "command-r",
			Description: "Command R - Balanced performance",
			Cost:        "$0.50/$1.50 per 1M tokens",
		},
		{
			ProviderID:  "cohere",
			ModelID:     "command",
			Description: "Command - Fast generation",
			Cost:        "$1/$2 per 1M tokens",
		},
		{
			ProviderID:  "cohere",
			ModelID:     "command-light",
			Description: "Command Light - Fastest and cheapest",
			Cost:        "$0.30/$0.60 per 1M tokens",
		},
	}
}
