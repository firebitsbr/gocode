package cli

import (
	"fmt"

	"github.com/maurorisonho/gocode/internal/agent"
	"github.com/maurorisonho/gocode/internal/config"
	"github.com/spf13/cobra"
)

// NewAgentCommand creates the agent command
func NewAgentCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "agent",
		Short: "Manage agents",
		Long:  `Create, list, and manage agents.`,
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List available agents",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Create default config for listing agents
			cfg := &config.Config{
				Agents: make(map[string]config.AgentConfig),
			}

			mgr := agent.NewManager(cfg)
			if err := mgr.LoadAgents(); err != nil {
				return fmt.Errorf("failed to load agents: %w", err)
			}

			agents := mgr.ListAgents()

			fmt.Println("Available agents:")
			fmt.Println()

			for _, ag := range agents {
				builtInLabel := ""
				if ag.BuiltIn {
					builtInLabel = " (built-in)"
				}

				fmt.Printf("  • %s%s\n", ag.Name, builtInLabel)
				fmt.Printf("    Description: %s\n", ag.Description)
				fmt.Printf("    Mode: %s\n", ag.Mode)
				fmt.Println()
			}

			return nil
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "create [name]",
		Short: "Create a new agent",
		Long:  "Create a new custom agent configuration",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			fmt.Printf("Creating agent: %s\n", name)
			fmt.Println()
			fmt.Println("Add the following to your ~/.gocode/config.yaml:")
			fmt.Println()
			fmt.Printf("agents:\n")
			fmt.Printf("  %s:\n", name)
			fmt.Printf("    description: \"Your agent description\"\n")
			fmt.Printf("    mode: primary  # or subagent\n")
			fmt.Printf("    model: claude-3-5-sonnet-20241022\n")
			fmt.Printf("    temperature: 0.7\n")
			fmt.Printf("    tools:\n")
			fmt.Printf("      read: true\n")
			fmt.Printf("      write: true\n")
			fmt.Printf("      bash: true\n")
			fmt.Printf("      edit: true\n")
			fmt.Printf("      glob: true\n")
			fmt.Printf("      grep: true\n")
			fmt.Printf("      list: true\n")
			fmt.Println()

			return nil
		},
	})

	return cmd
}
