package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/generative-ai-go/genai"
	"github.com/maurorisonho/gocode/internal/config"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

// GeminiProvider implements Google Gemini integration
type GeminiProvider struct {
	client *genai.Client
	config config.ProviderConfig
}

// NewGeminiProvider creates a new Gemini provider
func NewGeminiProvider(ctx context.Context, cfg config.ProviderConfig) (*GeminiProvider, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("Gemini API key is required")
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(cfg.APIKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	return &GeminiProvider{
		client: client,
		config: cfg,
	}, nil
}

// Close closes the Gemini client
func (p *GeminiProvider) Close() error {
	return p.client.Close()
}

// Chat sends a chat request to Gemini
func (p *GeminiProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	// Default model
	modelName := req.Model
	if modelName == "" {
		modelName = p.config.DefaultModel
	}
	if modelName == "" {
		modelName = "gemini-1.5-pro"
	}

	// Get model
	model := p.client.GenerativeModel(modelName)

	// Configure model parameters
	if req.Temperature > 0 {
		temp := float32(req.Temperature)
		model.Temperature = &temp
	}
	if req.TopP > 0 {
		topP := float32(req.TopP)
		model.TopP = &topP
	}
	if req.MaxTokens > 0 {
		maxTokens := int32(req.MaxTokens)
		model.MaxOutputTokens = &maxTokens
	}

	// Set system instruction if provided
	if req.SystemPrompt != "" {
		model.SystemInstruction = &genai.Content{
			Parts: []genai.Part{genai.Text(req.SystemPrompt)},
		}
	}

	// Add tools if provided
	if len(req.Tools) > 0 {
		tools := make([]*genai.Tool, 0, len(req.Tools))
		for _, tool := range req.Tools {
			// Convert parameters to Gemini schema
			schema, err := convertToGeminiSchema(tool.Parameters)
			if err != nil {
				return nil, fmt.Errorf("failed to convert tool parameters: %w", err)
			}

			tools = append(tools, &genai.Tool{
				FunctionDeclarations: []*genai.FunctionDeclaration{
					{
						Name:        tool.Name,
						Description: tool.Description,
						Parameters:  schema,
					},
				},
			})
		}
		model.Tools = tools
	}

	// Start chat session
	session := model.StartChat()

	// Convert messages to Gemini format
	for _, msg := range req.Messages {
		role := msg.Role
		if role == "assistant" {
			role = "model"
		} else if role == "" {
			role = "user"
		}

		session.History = append(session.History, &genai.Content{
			Role:  role,
			Parts: []genai.Part{genai.Text(msg.Content)},
		})
	}

	// Send the last message
	var lastMessage string
	if len(req.Messages) > 0 {
		lastMessage = req.Messages[len(req.Messages)-1].Content
	}

	resp, err := session.SendMessage(ctx, genai.Text(lastMessage))
	if err != nil {
		return nil, fmt.Errorf("failed to send message: %w", err)
	}

	// Parse response
	response := &ChatResponse{
		Usage: Usage{
			InputTokens:  int(resp.UsageMetadata.PromptTokenCount),
			OutputTokens: int(resp.UsageMetadata.CandidatesTokenCount),
		},
	}

	// Extract content and tool calls
	if len(resp.Candidates) > 0 {
		candidate := resp.Candidates[0]

		// Set stop reason
		response.StopReason = string(candidate.FinishReason)

		// Extract parts
		if candidate.Content != nil {
			for _, part := range candidate.Content.Parts {
				switch v := part.(type) {
				case genai.Text:
					response.Content += string(v)
				case genai.FunctionCall:
					// Convert function call to tool call
					input := make(map[string]any)
					for k, val := range v.Args {
						input[k] = val
					}
					response.ToolCalls = append(response.ToolCalls, ToolCall{
						ID:    v.Name, // Gemini doesn't provide separate ID
						Name:  v.Name,
						Input: input,
					})
				}
			}
		}
	}

	return response, nil
}

// StreamChat sends a streaming chat request to Gemini
func (p *GeminiProvider) StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error) {
	// Default model
	modelName := req.Model
	if modelName == "" {
		modelName = p.config.DefaultModel
	}
	if modelName == "" {
		modelName = "gemini-1.5-pro"
	}

	// Get model
	model := p.client.GenerativeModel(modelName)

	// Configure model parameters
	if req.Temperature > 0 {
		temp := float32(req.Temperature)
		model.Temperature = &temp
	}
	if req.TopP > 0 {
		topP := float32(req.TopP)
		model.TopP = &topP
	}
	if req.MaxTokens > 0 {
		maxTokens := int32(req.MaxTokens)
		model.MaxOutputTokens = &maxTokens
	}

	// Set system instruction
	if req.SystemPrompt != "" {
		model.SystemInstruction = &genai.Content{
			Parts: []genai.Part{genai.Text(req.SystemPrompt)},
		}
	}

	// Add tools if provided
	if len(req.Tools) > 0 {
		tools := make([]*genai.Tool, 0, len(req.Tools))
		for _, tool := range req.Tools {
			schema, err := convertToGeminiSchema(tool.Parameters)
			if err != nil {
				return nil, fmt.Errorf("failed to convert tool parameters: %w", err)
			}

			tools = append(tools, &genai.Tool{
				FunctionDeclarations: []*genai.FunctionDeclaration{
					{
						Name:        tool.Name,
						Description: tool.Description,
						Parameters:  schema,
					},
				},
			})
		}
		model.Tools = tools
	}

	// Start chat session
	session := model.StartChat()

	// Convert messages to Gemini format
	for _, msg := range req.Messages {
		role := msg.Role
		if role == "assistant" {
			role = "model"
		} else if role == "" {
			role = "user"
		}

		session.History = append(session.History, &genai.Content{
			Role:  role,
			Parts: []genai.Part{genai.Text(msg.Content)},
		})
	}

	// Get last message
	var lastMessage string
	if len(req.Messages) > 0 {
		lastMessage = req.Messages[len(req.Messages)-1].Content
	}

	// Create event channel
	eventChan := make(chan StreamEvent, 10)

	// Start streaming in goroutine
	go func() {
		defer close(eventChan)

		iter := session.SendMessageStream(ctx, genai.Text(lastMessage))
		for {
			resp, err := iter.Next()
			if err == iterator.Done {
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

			// Extract content from response
			if len(resp.Candidates) > 0 {
				candidate := resp.Candidates[0]
				if candidate.Content != nil {
					for _, part := range candidate.Content.Parts {
						switch v := part.(type) {
						case genai.Text:
							eventChan <- StreamEvent{
								Type:    "content_delta",
								Content: string(v),
							}
						case genai.FunctionCall:
							// Convert function call
							input := make(map[string]any)
							for k, val := range v.Args {
								input[k] = val
							}
							eventChan <- StreamEvent{
								Type: "tool_call",
								ToolCall: &ToolCall{
									ID:    v.Name,
									Name:  v.Name,
									Input: input,
								},
							}
						}
					}
				}
			}
		}
	}()

	return eventChan, nil
}

// GetModels returns available Gemini models
func (p *GeminiProvider) GetModels() []ModelInfo {
	return []ModelInfo{
		{
			ProviderID:  "gemini",
			ModelID:     "gemini-1.5-pro",
			Description: "Gemini 1.5 Pro - Most capable model",
			Cost:        "Free tier available, $7/$21 per 1M tokens",
		},
		{
			ProviderID:  "gemini",
			ModelID:     "gemini-1.5-flash",
			Description: "Gemini 1.5 Flash - Fastest model",
			Cost:        "Free tier available, $0.075/$0.30 per 1M tokens",
		},
		{
			ProviderID:  "gemini",
			ModelID:     "gemini-2.0-flash-exp",
			Description: "Gemini 2.0 Flash - Experimental next-gen model",
			Cost:        "Free tier available",
		},
		{
			ProviderID:  "gemini",
			ModelID:     "gemini-1.0-pro",
			Description: "Gemini 1.0 Pro - Previous generation",
			Cost:        "Free tier available, $0.50/$1.50 per 1M tokens",
		},
	}
}

// convertToGeminiSchema converts a map to Gemini schema format
func convertToGeminiSchema(params map[string]any) (*genai.Schema, error) {
	// Convert to JSON and back to handle nested structures
	jsonData, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}

	var schema genai.Schema
	if err := json.Unmarshal(jsonData, &schema); err != nil {
		return nil, err
	}

	// Set default type if not specified
	if schema.Type == genai.TypeUnspecified {
		schema.Type = genai.TypeObject
	}

	return &schema, nil
}
