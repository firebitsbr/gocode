package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// TogetherProvider implements Together AI's API
type TogetherProvider struct {
	apiKey string
	client *http.Client
}

// NewTogetherProvider creates a new Together AI provider
func NewTogetherProvider(apiKey string) *TogetherProvider {
	return &TogetherProvider{
		apiKey: apiKey,
		client: &http.Client{},
	}
}

// Chat implements the Provider interface for Together AI
func (p *TogetherProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	messages := make([]map[string]any, 0)

	if req.SystemPrompt != "" {
		messages = append(messages, map[string]any{
			"role":    "system",
			"content": req.SystemPrompt,
		})
	}

	for _, msg := range req.Messages {
		messages = append(messages, map[string]any{
			"role":    msg.Role,
			"content": msg.Content,
		})
	}

	payload := map[string]any{
		"model":    req.Model,
		"messages": messages,
		"stream":   false,
	}

	if req.MaxTokens > 0 {
		payload["max_tokens"] = req.MaxTokens
	}
	if req.Temperature > 0 {
		payload["temperature"] = req.Temperature
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", "https://api.together.xyz/v1/chat/completions", bytes.NewReader(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Together AI API error (%d): %s", resp.StatusCode, string(body))
	}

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

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("no response from Together AI")
	}

	return &ChatResponse{
		Content:    result.Choices[0].Message.Content,
		StopReason: result.Choices[0].FinishReason,
		Usage: Usage{
			InputTokens:  result.Usage.PromptTokens,
			OutputTokens: result.Usage.CompletionTokens,
		},
	}, nil
}

// StreamChat implements streaming for Together AI
func (p *TogetherProvider) StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error) {
	events := make(chan StreamEvent)

	messages := make([]map[string]any, 0)

	if req.SystemPrompt != "" {
		messages = append(messages, map[string]any{
			"role":    "system",
			"content": req.SystemPrompt,
		})
	}

	for _, msg := range req.Messages {
		messages = append(messages, map[string]any{
			"role":    msg.Role,
			"content": msg.Content,
		})
	}

	payload := map[string]any{
		"model":    req.Model,
		"messages": messages,
		"stream":   true,
	}

	if req.MaxTokens > 0 {
		payload["max_tokens"] = req.MaxTokens
	}
	if req.Temperature > 0 {
		payload["temperature"] = req.Temperature
	}

	go func() {
		defer close(events)

		jsonData, err := json.Marshal(payload)
		if err != nil {
			events <- StreamEvent{Type: "error", Error: err}
			return
		}

		httpReq, err := http.NewRequestWithContext(ctx, "POST", "https://api.together.xyz/v1/chat/completions", bytes.NewReader(jsonData))
		if err != nil {
			events <- StreamEvent{Type: "error", Error: err}
			return
		}

		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)

		resp, err := p.client.Do(httpReq)
		if err != nil {
			events <- StreamEvent{Type: "error", Error: err}
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			events <- StreamEvent{Type: "error", Error: fmt.Errorf("Together AI API error (%d): %s", resp.StatusCode, string(body))}
			return
		}

		decoder := json.NewDecoder(resp.Body)
		for {
			var line struct {
				Choices []struct {
					Delta struct {
						Content string `json:"content"`
					} `json:"delta"`
				} `json:"choices"`
			}

			if err := decoder.Decode(&line); err != nil {
				if err == io.EOF {
					break
				}
				continue
			}

			if len(line.Choices) > 0 && line.Choices[0].Delta.Content != "" {
				events <- StreamEvent{
					Type:    "content",
					Content: line.Choices[0].Delta.Content,
				}
			}
		}
	}()

	return events, nil
}

// GetModels returns available Together AI models
func (p *TogetherProvider) GetModels() []ModelInfo {
	return []ModelInfo{
		{
			ProviderID:  "together",
			ModelID:     "meta-llama/Meta-Llama-3.1-405B-Instruct-Turbo",
			Description: "Llama 3.1 405B - Most capable open model",
			Cost:        "$3.50/$3.50 per 1M tokens",
		},
		{
			ProviderID:  "together",
			ModelID:     "meta-llama/Meta-Llama-3.1-70B-Instruct-Turbo",
			Description: "Llama 3.1 70B - High performance",
			Cost:        "$0.88/$0.88 per 1M tokens",
		},
		{
			ProviderID:  "together",
			ModelID:     "Qwen/Qwen2.5-Coder-32B-Instruct",
			Description: "Qwen 2.5 Coder 32B - Code specialist",
			Cost:        "$1.20/$1.20 per 1M tokens",
		},
		{
			ProviderID:  "together",
			ModelID:     "deepseek-ai/DeepSeek-V3",
			Description: "DeepSeek V3 - Advanced reasoning",
			Cost:        "$2.70/$2.70 per 1M tokens",
		},
	}
}

// CerebrasProvider implements Cerebras ultra-fast inference
type CerebrasProvider struct {
	apiKey string
	client *http.Client
}

// NewCerebrasProvider creates a new Cerebras provider
func NewCerebrasProvider(apiKey string) *CerebrasProvider {
	return &CerebrasProvider{
		apiKey: apiKey,
		client: &http.Client{},
	}
}

// Chat implements the Provider interface for Cerebras
func (p *CerebrasProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	messages := make([]map[string]any, 0)

	if req.SystemPrompt != "" {
		messages = append(messages, map[string]any{
			"role":    "system",
			"content": req.SystemPrompt,
		})
	}

	for _, msg := range req.Messages {
		messages = append(messages, map[string]any{
			"role":    msg.Role,
			"content": msg.Content,
		})
	}

	payload := map[string]any{
		"model":    req.Model,
		"messages": messages,
		"stream":   false,
	}

	if req.MaxTokens > 0 {
		payload["max_tokens"] = req.MaxTokens
	}
	if req.Temperature > 0 {
		payload["temperature"] = req.Temperature
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", "https://api.cerebras.ai/v1/chat/completions", bytes.NewReader(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Cerebras API error (%d): %s", resp.StatusCode, string(body))
	}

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

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("no response from Cerebras")
	}

	return &ChatResponse{
		Content:    result.Choices[0].Message.Content,
		StopReason: result.Choices[0].FinishReason,
		Usage: Usage{
			InputTokens:  result.Usage.PromptTokens,
			OutputTokens: result.Usage.CompletionTokens,
		},
	}, nil
}

// StreamChat implements streaming for Cerebras
func (p *CerebrasProvider) StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error) {
	events := make(chan StreamEvent)

	messages := make([]map[string]any, 0)

	if req.SystemPrompt != "" {
		messages = append(messages, map[string]any{
			"role":    "system",
			"content": req.SystemPrompt,
		})
	}

	for _, msg := range req.Messages {
		messages = append(messages, map[string]any{
			"role":    msg.Role,
			"content": msg.Content,
		})
	}

	payload := map[string]any{
		"model":    req.Model,
		"messages": messages,
		"stream":   true,
	}

	if req.MaxTokens > 0 {
		payload["max_tokens"] = req.MaxTokens
	}

	go func() {
		defer close(events)

		jsonData, err := json.Marshal(payload)
		if err != nil {
			events <- StreamEvent{Type: "error", Error: err}
			return
		}

		httpReq, err := http.NewRequestWithContext(ctx, "POST", "https://api.cerebras.ai/v1/chat/completions", bytes.NewReader(jsonData))
		if err != nil {
			events <- StreamEvent{Type: "error", Error: err}
			return
		}

		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)

		resp, err := p.client.Do(httpReq)
		if err != nil {
			events <- StreamEvent{Type: "error", Error: err}
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			events <- StreamEvent{Type: "error", Error: fmt.Errorf("Cerebras API error (%d): %s", resp.StatusCode, string(body))}
			return
		}

		decoder := json.NewDecoder(resp.Body)
		for {
			var line struct {
				Choices []struct {
					Delta struct {
						Content string `json:"content"`
					} `json:"delta"`
				} `json:"choices"`
			}

			if err := decoder.Decode(&line); err != nil {
				if err == io.EOF {
					break
				}
				continue
			}

			if len(line.Choices) > 0 && line.Choices[0].Delta.Content != "" {
				events <- StreamEvent{
					Type:    "content",
					Content: line.Choices[0].Delta.Content,
				}
			}
		}
	}()

	return events, nil
}

// GetModels returns available Cerebras models
func (p *CerebrasProvider) GetModels() []ModelInfo {
	return []ModelInfo{
		{
			ProviderID:  "cerebras",
			ModelID:     "llama-3.3-70b",
			Description: "Llama 3.3 70B - Ultra-fast on Cerebras WSE",
			Cost:        "$0.60/$0.60 per 1M tokens",
		},
		{
			ProviderID:  "cerebras",
			ModelID:     "llama-3.1-8b",
			Description: "Llama 3.1 8B - Lightning fast",
			Cost:        "$0.10/$0.10 per 1M tokens",
		},
	}
}
