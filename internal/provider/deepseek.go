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

// DeepSeekProvider implements DeepSeek AI integration
type DeepSeekProvider struct {
	client  *http.Client
	config  config.ProviderConfig
	baseURL string
}

// NewDeepSeekProvider creates a new DeepSeek provider
func NewDeepSeekProvider(cfg config.ProviderConfig) (*DeepSeekProvider, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("DeepSeek API key is required")
	}

	return &DeepSeekProvider{
		client:  &http.Client{},
		config:  cfg,
		baseURL: "https://api.deepseek.com/v1",
	}, nil
}

// Chat sends a chat request to DeepSeek (OpenAI-compatible API)
func (p *DeepSeekProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	// Convert messages
	messages := make([]map[string]string, 0, len(req.Messages))
	
	if req.SystemPrompt != "" {
		messages = append(messages, map[string]string{
			"role":    "system",
			"content": req.SystemPrompt,
		})
	}
	
	for _, msg := range req.Messages {
		role := msg.Role
		if role == "" {
			role = "user"
		}
		messages = append(messages, map[string]string{
			"role":    role,
			"content": msg.Content,
		})
	}

	// Default model
	model := req.Model
	if model == "" {
		model = p.config.DefaultModel
	}
	if model == "" {
		model = "deepseek-chat"
	}

	// Build request
	reqBody := map[string]any{
		"model":    model,
		"messages": messages,
		"stream":   false,
	}

	if req.Temperature > 0 {
		reqBody["temperature"] = req.Temperature
	}
	if req.TopP > 0 {
		reqBody["top_p"] = req.TopP
	}
	if req.MaxTokens > 0 {
		reqBody["max_tokens"] = req.MaxTokens
	}

	// Marshal request
	jsonData, err := json.Marshal(reqBody)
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

	// Parse response (OpenAI-compatible format)
	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Convert to ChatResponse
	response := &ChatResponse{
		Usage: Usage{
			InputTokens:  result.Usage.PromptTokens,
			OutputTokens: result.Usage.CompletionTokens,
		},
	}

	if len(result.Choices) > 0 {
		response.Content = result.Choices[0].Message.Content
		response.StopReason = result.Choices[0].FinishReason
	}

	return response, nil
}

// StreamChat sends a streaming chat request to DeepSeek
func (p *DeepSeekProvider) StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error) {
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

// GetModels returns available DeepSeek models
func (p *DeepSeekProvider) GetModels() []ModelInfo {
	return []ModelInfo{
		{
			ProviderID:  "deepseek",
			ModelID:     "deepseek-chat",
			Description: "DeepSeek Chat - General purpose chat model",
			Cost:        "$0.14/$0.28 per 1M tokens",
		},
		{
			ProviderID:  "deepseek",
			ModelID:     "deepseek-coder",
			Description: "DeepSeek Coder - Specialized for coding",
			Cost:        "$0.14/$0.28 per 1M tokens",
		},
	}
}
