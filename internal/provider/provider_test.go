package provider

import (
	"testing"

	"github.com/maurorisonho/gocode/internal/config"
)

func TestNewProvider(t *testing.T) {
	tests := []struct {
		name        string
		providerID  string
		config      *config.Config
		wantErr     bool
		errContains string
	}{
		{
			name:       "anthropic provider",
			providerID: "anthropic",
			config: &config.Config{
				Providers: map[string]config.ProviderConfig{
					"anthropic": {
						APIKey:  "test-key",
						Enabled: true,
					},
				},
			},
			wantErr: false,
		},
		{
			name:       "groq provider",
			providerID: "groq",
			config: &config.Config{
				Providers: map[string]config.ProviderConfig{
					"groq": {
						APIKey:  "test-key",
						Enabled: true,
					},
				},
			},
			wantErr: false,
		},
		{
			name:       "ollama provider with default URL",
			providerID: "ollama",
			config: &config.Config{
				Providers: map[string]config.ProviderConfig{
					"ollama": {
						Enabled: true,
					},
				},
			},
			wantErr: false,
		},
		{
			name:       "ollama provider with custom URL",
			providerID: "ollama",
			config: &config.Config{
				Providers: map[string]config.ProviderConfig{
					"ollama": {
						BaseURL: "http://custom:11434/v1",
						Enabled: true,
					},
				},
			},
			wantErr: false,
		},
		{
			name:       "unknown provider",
			providerID: "unknown",
			config: &config.Config{
				Providers: map[string]config.ProviderConfig{},
			},
			wantErr:     true,
			errContains: "not configured",
		},
		{
			name:       "disabled provider",
			providerID: "anthropic",
			config: &config.Config{
				Providers: map[string]config.ProviderConfig{
					"anthropic": {
						APIKey:  "test-key",
						Enabled: false,
					},
				},
			},
			wantErr:     true,
			errContains: "disabled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewProvider(tt.providerID, tt.config)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewProvider() expected error but got nil")
				} else if tt.errContains != "" && !contains(err.Error(), tt.errContains) {
					t.Errorf("NewProvider() error = %v, want error containing %q", err, tt.errContains)
				}
				return
			}

			if err != nil {
				t.Errorf("NewProvider() unexpected error = %v", err)
				return
			}

			if provider == nil {
				t.Errorf("NewProvider() returned nil provider")
			}
		})
	}
}

func TestListModels(t *testing.T) {
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{},
	}

	models, err := ListModels(cfg, "")
	if err != nil {
		t.Fatalf("ListModels() error = %v", err)
	}

	if len(models) == 0 {
		t.Error("ListModels() returned empty list")
	}

	// Check for expected providers
	providersSeen := make(map[string]bool)
	for _, model := range models {
		providersSeen[model.ProviderID] = true
	}

	expectedProviders := []string{
		"anthropic", "openai", "gemini", "mistral",
		"groq", "together", "cerebras", "ollama",
	}

	for _, expected := range expectedProviders {
		if !providersSeen[expected] {
			t.Errorf("ListModels() missing provider %s", expected)
		}
	}
}

func TestListModelsWithFilter(t *testing.T) {
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{},
	}

	models, err := ListModels(cfg, "groq")
	if err != nil {
		t.Fatalf("ListModels() error = %v", err)
	}

	// All models should be from groq provider
	for _, model := range models {
		if model.ProviderID != "groq" {
			t.Errorf("ListModels() with filter 'groq' returned model from %s", model.ProviderID)
		}
	}
}

func TestChatMessage(t *testing.T) {
	msg := ChatMessage{
		Role:    "user",
		Content: "Hello",
	}

	if msg.Role != "user" {
		t.Errorf("ChatMessage.Role = %s, want 'user'", msg.Role)
	}
	if msg.Content != "Hello" {
		t.Errorf("ChatMessage.Content = %s, want 'Hello'", msg.Content)
	}
}

func TestChatRequest(t *testing.T) {
	req := ChatRequest{
		Model: "test-model",
		Messages: []ChatMessage{
			{Role: "user", Content: "test"},
		},
		SystemPrompt: "You are a helpful assistant",
		MaxTokens:    1000,
		Temperature:  0.7,
	}

	if req.Model != "test-model" {
		t.Errorf("ChatRequest.Model = %s, want 'test-model'", req.Model)
	}
	if len(req.Messages) != 1 {
		t.Errorf("ChatRequest.Messages length = %d, want 1", len(req.Messages))
	}
	if req.MaxTokens != 1000 {
		t.Errorf("ChatRequest.MaxTokens = %d, want 1000", req.MaxTokens)
	}
}

func TestModelInfo(t *testing.T) {
	model := ModelInfo{
		ProviderID:  "groq",
		ModelID:     "llama-3.3-70b-versatile",
		Description: "Test model",
		Cost:        "$0.59/1M",
	}

	if model.ProviderID != "groq" {
		t.Errorf("ModelInfo.ProviderID = %s, want 'groq'", model.ProviderID)
	}
	if model.ModelID != "llama-3.3-70b-versatile" {
		t.Errorf("ModelInfo.ModelID = %s, want 'llama-3.3-70b-versatile'", model.ModelID)
	}
}

func TestProviderInterface(t *testing.T) {
	// Test that our providers implement the Provider interface
	var _ Provider = (*LocalProvider)(nil)
	var _ Provider = (*GroqProvider)(nil)
	var _ Provider = (*TogetherProvider)(nil)
	var _ Provider = (*CerebrasProvider)(nil)
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsAny(s, substr))
}

func containsAny(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Benchmark tests
func BenchmarkNewProvider(b *testing.B) {
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{
			"groq": {
				APIKey:  "test-key",
				Enabled: true,
			},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = NewProvider("groq", cfg)
	}
}

func BenchmarkListModels(b *testing.B) {
	cfg := &config.Config{
		Providers: map[string]config.ProviderConfig{},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ListModels(cfg, "")
	}
}
