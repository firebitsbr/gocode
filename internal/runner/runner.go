package runner

import (
	"context"
	"fmt"

	"github.com/maurorisonho/gocode/internal/agent"
	"github.com/maurorisonho/gocode/internal/config"
	"github.com/maurorisonho/gocode/internal/provider"
	"github.com/maurorisonho/gocode/internal/session"
)

// Options contains options for running in non-interactive mode
type Options struct {
	ProjectDir      string
	Config          *config.Config
	Message         string
	Model           string
	Agent           string
	SessionID       string
	ContinueSession bool
	Share           bool
	AttachURL       string
}

// Run executes a prompt in non-interactive mode
func Run(opts Options) error {
	// Get provider name
	providerName := opts.Config.LLM.DefaultProvider
	if providerName == "" {
		providerName = "anthropic"
	}

	// Get model
	model := opts.Model
	if model == "" {
		model = opts.Config.LLM.DefaultModel
		if model == "" {
			model = "claude-3-5-sonnet-20241022"
		}
	}

	// Initialize provider
	prov, err := provider.NewProvider(providerName, opts.Config)
	if err != nil {
		return fmt.Errorf("failed to initialize provider: %w", err)
	}

	// Initialize agent
	ag := agent.NewAgent(prov, opts.ProjectDir)

	// Initialize session
	sess := session.NewSession(opts.ProjectDir, model, opts.Agent)

	fmt.Printf("🤖 Running with %s (%s)\n", providerName, model)
	fmt.Printf("📝 Prompt: %s\n\n", opts.Message)

	// Create chat request
	ctx := context.Background()
	req := provider.ChatRequest{
		Model: model,
		Messages: []provider.ChatMessage{
			{
				Role:    "user",
				Content: opts.Message,
			},
		},
		MaxTokens:   4096,
		Temperature: 0.7,
	}

	// Execute chat
	fmt.Println("🔄 Processing...")
	response, err := prov.Chat(ctx, req)
	if err != nil {
		return fmt.Errorf("chat failed: %w", err)
	}

	// Display response
	fmt.Println("\n📤 Response:")
	fmt.Println("─────────────────────────────────────────")
	fmt.Println(response.Content)
	fmt.Println("─────────────────────────────────────────")

	// Show usage statistics
	if response.Usage.InputTokens > 0 || response.Usage.OutputTokens > 0 {
		fmt.Printf("\n📊 Token usage: %d input, %d output (total: %d)\n",
			response.Usage.InputTokens,
			response.Usage.OutputTokens,
			response.Usage.InputTokens+response.Usage.OutputTokens)
	}

	// Add to session
	sess.Messages = append(sess.Messages, session.Message{
		Role:      "user",
		Content:   opts.Message,
		Timestamp: sess.CreatedAt,
	})
	sess.Messages = append(sess.Messages, session.Message{
		Role:      "assistant",
		Content:   response.Content,
		Timestamp: sess.UpdatedAt,
	})

	// Print session info
	if opts.SessionID != "" {
		fmt.Printf("\n💾 Session ID: %s\n", sess.ID)
	}

	// Unused variables (for future implementation)
	_ = ag

	return nil
}
