package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/maurorisonho/gocode/internal/config"
	"github.com/maurorisonho/gocode/internal/provider"
)

// NewModelsCommand creates the models command
func NewModelsCommand() *cobra.Command {
	var (
		providerFilter string
		verbose        bool
	)

	cmd := &cobra.Command{
		Use:   "models [provider]",
		Short: "List available models",
		Long:  `List all available models from configured providers.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			projectDir, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("failed to get current directory: %w", err)
			}

			cfg, err := config.Load("", projectDir)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			if len(args) > 0 {
				providerFilter = args[0]
			}

			models, err := provider.ListModels(cfg, providerFilter)
			if err != nil {
				return fmt.Errorf("failed to list models: %w", err)
			}

			for _, m := range models {
				if verbose {
					fmt.Printf("%s/%s - %s\n", m.ProviderID, m.ModelID, m.Description)
					if m.Cost != "" {
						fmt.Printf("  Cost: %s\n", m.Cost)
					}
				} else {
					fmt.Printf("%s/%s\n", m.ProviderID, m.ModelID)
				}
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&verbose, "verbose", false, "show detailed model information")

	return cmd
}
