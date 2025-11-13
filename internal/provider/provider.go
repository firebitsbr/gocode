package provider

import (
	"context"
	"fmt"

	"github.com/maurorisonho/gocode/internal/config"
)

// ModelInfo represents information about a model
type ModelInfo struct {
	ProviderID  string
	ModelID     string
	Description string
	Cost        string
}

// ChatMessage represents a chat message
type ChatMessage struct {
	Role    string
	Content string
}

// ChatRequest represents a chat request
type ChatRequest struct {
	Model        string
	Messages     []ChatMessage
	SystemPrompt string
	MaxTokens    int
	Temperature  float64
	TopP         float64
	Tools        []Tool
	Stream       bool
}

// Tool represents a tool definition for the LLM
type Tool struct {
	Name        string
	Description string
	Parameters  map[string]any
}

// ChatResponse represents a chat response
type ChatResponse struct {
	Content    string
	ToolCalls  []ToolCall
	StopReason string
	Usage      Usage
}

// ToolCall represents a tool call from the LLM
type ToolCall struct {
	ID    string
	Name  string
	Input map[string]any
}

// Usage represents token usage
type Usage struct {
	InputTokens  int
	OutputTokens int
}

// StreamEvent represents a streaming event
type StreamEvent struct {
	Type     string
	Content  string
	ToolCall *ToolCall
	Error    error
}

// Provider interface for LLM providers
type Provider interface {
	Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)
	StreamChat(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error)
	GetModels() []ModelInfo
}

// ListModels lists available models
func ListModels(cfg *config.Config, providerFilter string) ([]ModelInfo, error) {
	models := []ModelInfo{
		// Anthropic models
		{
			ProviderID:  "anthropic",
			ModelID:     "claude-3-5-sonnet-20241022",
			Description: "Claude 3.5 Sonnet - Latest version",
			Cost:        "$3/$15 per 1M tokens",
		},
		{
			ProviderID:  "anthropic",
			ModelID:     "claude-3-5-haiku-20241022",
			Description: "Claude 3.5 Haiku - Fastest model",
			Cost:        "$0.80/$4 per 1M tokens",
		},
		// OpenAI models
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
		// Gemini models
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
			Description: "Gemini 2.0 Flash - Experimental next-gen",
			Cost:        "Free tier available",
		},
		// Mistral models
		{
			ProviderID:  "mistral",
			ModelID:     "mistral-large-latest",
			Description: "Mistral Large - Most capable model",
			Cost:        "$3/$9 per 1M tokens",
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
			Description: "Codestral - Code generation specialist",
			Cost:        "$1/$3 per 1M tokens",
		},
		// Cohere models
		{
			ProviderID:  "cohere",
			ModelID:     "command-r-plus",
			Description: "Command R+ - Most capable",
			Cost:        "$3/$15 per 1M tokens",
		},
		{
			ProviderID:  "cohere",
			ModelID:     "command-r",
			Description: "Command R - Balanced performance",
			Cost:        "$0.50/$1.50 per 1M tokens",
		},
		// Perplexity models
		{
			ProviderID:  "perplexity",
			ModelID:     "llama-3.1-sonar-large-128k-online",
			Description: "Sonar Large Online - Real-time web search",
			Cost:        "$1/$1 per 1M tokens",
		},
		{
			ProviderID:  "perplexity",
			ModelID:     "llama-3.1-sonar-small-128k-online",
			Description: "Sonar Small Online - Fast with web search",
			Cost:        "$0.20/$0.20 per 1M tokens",
		},
		// DeepSeek models
		{
			ProviderID:  "deepseek",
			ModelID:     "deepseek-chat",
			Description: "DeepSeek Chat - General purpose",
			Cost:        "$0.14/$0.28 per 1M tokens",
		},
		{
			ProviderID:  "deepseek",
			ModelID:     "deepseek-coder",
			Description: "DeepSeek Coder - Code specialist",
			Cost:        "$0.14/$0.28 per 1M tokens",
		},
		// xAI models
		{
			ProviderID:  "xai",
			ModelID:     "grok-beta",
			Description: "Grok Beta - xAI conversational model",
			Cost:        "$5/$15 per 1M tokens",
		},
		// Groq models
		{
			ProviderID:  "groq",
			ModelID:     "llama-3.3-70b-versatile",
			Description: "Llama 3.3 70B - Ultra-fast inference",
			Cost:        "$0.59/$0.79 per 1M tokens",
		},
		{
			ProviderID:  "groq",
			ModelID:     "llama-3.1-8b-instant",
			Description: "Llama 3.1 8B - Lightning fast",
			Cost:        "$0.05/$0.08 per 1M tokens",
		},
		// Together AI models
		{
			ProviderID:  "together",
			ModelID:     "meta-llama/Meta-Llama-3.1-405B-Instruct-Turbo",
			Description: "Llama 3.1 405B - Most capable open model",
			Cost:        "$3.50/$3.50 per 1M tokens",
		},
		{
			ProviderID:  "together",
			ModelID:     "Qwen/Qwen2.5-Coder-32B-Instruct",
			Description: "Qwen 2.5 Coder 32B - Code specialist",
			Cost:        "$1.20/$1.20 per 1M tokens",
		},
		// Cerebras models
		{
			ProviderID:  "cerebras",
			ModelID:     "llama-3.3-70b",
			Description: "Llama 3.3 70B - Ultra-fast on Cerebras WSE",
			Cost:        "$0.60/$0.60 per 1M tokens",
		},
		// Local models
		{
			ProviderID:  "ollama",
			ModelID:     "llama3.2",
			Description: "Llama 3.2 - Local model via Ollama",
			Cost:        "Free (local)",
		},
		{
			ProviderID:  "lmstudio",
			ModelID:     "local-model",
			Description: "Local model via LM Studio",
			Cost:        "Free (local)",
		},
	}

	return models, nil
}

// NewProvider creates a new provider instance by name
func NewProvider(name string, cfg *config.Config) (Provider, error) {
	providerCfg, ok := cfg.Providers[name]
	if !ok {
		return nil, fmt.Errorf("provider %s not configured", name)
	}

	if !providerCfg.Enabled {
		return nil, fmt.Errorf("provider %s is disabled", name)
	}

	ctx := context.Background()

	switch name {
	case "anthropic":
		return NewAnthropicProvider(providerCfg)
	case "openai":
		return NewOpenAIProvider(providerCfg)
	case "gemini":
		return NewGeminiProvider(ctx, providerCfg)
	case "mistral":
		return NewMistralProvider(providerCfg)
	case "cohere":
		return NewCohereProvider(providerCfg)
	case "perplexity":
		return NewPerplexityProvider(providerCfg)
	case "deepseek":
		return NewDeepSeekProvider(providerCfg)
	case "xai":
		return NewXAIProvider(providerCfg)
	// New providers
	case "groq":
		return NewGroqProvider(providerCfg.APIKey), nil
	case "together":
		return NewTogetherProvider(providerCfg.APIKey), nil
	case "cerebras":
		return NewCerebrasProvider(providerCfg.APIKey), nil
	// Local models
	case "ollama":
		baseURL := providerCfg.BaseURL
		if baseURL == "" {
			baseURL = "http://localhost:11434/v1"
		}
		return NewLocalProvider("Ollama", baseURL, providerCfg.APIKey), nil
	case "lmstudio":
		baseURL := providerCfg.BaseURL
		if baseURL == "" {
			baseURL = "http://localhost:1234/v1"
		}
		return NewLocalProvider("LM Studio", baseURL, providerCfg.APIKey), nil
	default:
		// Try to create a custom OpenAI-compatible provider
		if providerCfg.BaseURL != "" {
			return NewLocalProvider(name, providerCfg.BaseURL, providerCfg.APIKey), nil
		}
		return nil, fmt.Errorf("unknown provider: %s", name)
	}
}

// Message is an alias for ChatMessage for convenience
type Message = ChatMessage
