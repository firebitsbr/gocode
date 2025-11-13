package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/maurorisonho/gocode/internal/config"
	"github.com/maurorisonho/gocode/internal/tui"
)

// NewRootCommand creates the root command
func NewRootCommand(version, commit, date string) *cobra.Command {
	var (
		cfgFile         string
		projectDir      string
		continueSession bool
		sessionID       string
		prompt          string
		model           string
		agent           string
		port            int
		hostname        string
	)

	rootCmd := &cobra.Command{
		Use:   "gocode [project]",
		Short: "AI coding agent built for the terminal",
		Long: `GoCode is an AI-powered coding agent that runs in your terminal.
It provides a native TUI for interacting with LLMs to help with coding tasks.`,
		Version: fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date),
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Get project directory
			if len(args) > 0 {
				projectDir = args[0]
			} else {
				var err error
				projectDir, err = os.Getwd()
				if err != nil {
					return fmt.Errorf("failed to get current directory: %w", err)
				}
			}

			// Load configuration
			cfg, err := config.Load(cfgFile, projectDir)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			// Start TUI
			opts := tui.Options{
				ProjectDir:      projectDir,
				Config:          cfg,
				ContinueSession: continueSession,
				SessionID:       sessionID,
				InitialPrompt:   prompt,
				Model:           model,
				Agent:           agent,
				Port:            port,
				Hostname:        hostname,
			}

			return tui.Start(opts)
		},
	}

	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is .gocode/config.yaml)")

	// TUI flags
	rootCmd.Flags().BoolVarP(&continueSession, "continue", "c", false, "continue the last session")
	rootCmd.Flags().StringVarP(&sessionID, "session", "s", "", "session ID to continue")
	rootCmd.Flags().StringVarP(&prompt, "prompt", "p", "", "initial prompt")
	rootCmd.Flags().StringVarP(&model, "model", "m", "", "model to use (format: provider/model)")
	rootCmd.Flags().StringVar(&agent, "agent", "", "agent to use")
	rootCmd.Flags().IntVar(&port, "port", 4096, "port to listen on")
	rootCmd.Flags().StringVar(&hostname, "hostname", "127.0.0.1", "hostname to listen on")

	// Add subcommands
	rootCmd.AddCommand(NewRunCommand())
	rootCmd.AddCommand(NewServeCommand())
	rootCmd.AddCommand(NewModelsCommand())
	rootCmd.AddCommand(NewAgentCommand())
	rootCmd.AddCommand(NewAuthCommand())
	rootCmd.AddCommand(NewSessionCommand())

	return rootCmd
}
