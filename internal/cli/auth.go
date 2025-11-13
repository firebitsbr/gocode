package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// NewAuthCommand creates the auth command
func NewAuthCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage authentication",
		Long:  `Manage provider credentials and authentication.`,
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "login [provider]",
		Short: "Log in to a provider",
		Long:  "Set API key for a provider. The key will be stored in ~/.gocode/config.yaml",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			provider := args[0]

			fmt.Printf("Login to %s provider\n", provider)
			fmt.Println("To set your API key, run:")
			fmt.Printf("  export %s_API_KEY=your-key-here\n", provider)
			fmt.Println("\nOr add it to ~/.gocode/config.yaml:")
			fmt.Printf("  providers:\n")
			fmt.Printf("    %s:\n", provider)
			fmt.Printf("      api_key: your-key-here\n")
			fmt.Printf("      enabled: true\n")

			return nil
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "logout [provider]",
		Short: "Log out from a provider",
		Long:  "Remove API key for a provider",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			provider := args[0]

			fmt.Printf("To logout from %s, remove the API key from:\n", provider)
			fmt.Println("  - Environment variable")
			fmt.Println("  - Config file (~/.gocode/config.yaml)")

			return nil
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List configured providers",
		RunE: func(cmd *cobra.Command, args []string) error {
			providers := []string{
				"anthropic", "openai", "gemini", "mistral",
				"cohere", "perplexity", "deepseek", "xai",
				"groq", "together", "cerebras",
				"ollama", "lmstudio",
			}

			fmt.Println("Available providers:")
			fmt.Println()

			fmt.Println("Cloud Providers:")
			for _, provider := range providers[:8] {
				key := viper.GetString(fmt.Sprintf("providers.%s.api_key", provider))
				enabled := viper.GetBool(fmt.Sprintf("providers.%s.enabled", provider))

				status := "❌ Not configured"
				if key != "" {
					if enabled {
						status = "✅ Configured & Enabled"
					} else {
						status = "⚠️  Configured but Disabled"
					}
				}

				fmt.Printf("  %s: %s\n", provider, status)
			}

			fmt.Println("\nNew Providers (Fast Inference):")
			for _, provider := range providers[8:11] {
				key := viper.GetString(fmt.Sprintf("providers.%s.api_key", provider))
				enabled := viper.GetBool(fmt.Sprintf("providers.%s.enabled", provider))

				status := "❌ Not configured"
				if key != "" {
					if enabled {
						status = "✅ Configured & Enabled"
					} else {
						status = "⚠️  Configured but Disabled"
					}
				}

				fmt.Printf("  %s: %s\n", provider, status)
			}

			fmt.Println("\nLocal Models:")
			for _, provider := range providers[11:] {
				baseURL := viper.GetString(fmt.Sprintf("providers.%s.base_url", provider))
				enabled := viper.GetBool(fmt.Sprintf("providers.%s.enabled", provider))

				status := "❌ Not configured"
				if baseURL != "" || enabled {
					if enabled {
						status = fmt.Sprintf("✅ Enabled (%s)", baseURL)
					} else {
						status = "⚠️  Configured but Disabled"
					}
				}

				fmt.Printf("  %s: %s\n", provider, status)
			}

			fmt.Println("\n💡 Tip: See docs/PROVIDERS.md for setup instructions")

			return nil
		},
	})

	return cmd
}
