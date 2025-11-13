package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/maurorisonho/gocode/internal/config"
	"github.com/maurorisonho/gocode/internal/runner"
)

// NewRunCommand creates the run command
func NewRunCommand() *cobra.Command {
	var (
		model           string
		agent           string
		sessionID       string
		continueSession bool
		share           bool
		attach          string
	)

	cmd := &cobra.Command{
		Use:   "run [message...]",
		Short: "Run gocode with a message in non-interactive mode",
		Long: `Run gocode by passing a prompt directly without launching the full TUI.
This is useful for scripting, automation, or when you want a quick answer.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			projectDir, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("failed to get current directory: %w", err)
			}

			cfg, err := config.Load("", projectDir)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			message := ""
			if len(args) > 0 {
				for i, arg := range args {
					if i > 0 {
						message += " "
					}
					message += arg
				}
			}

			// Read from stdin if available
			stat, _ := os.Stdin.Stat()
			if (stat.Mode() & os.ModeCharDevice) == 0 {
				stdin, err := os.ReadFile("/dev/stdin")
				if err == nil && len(stdin) > 0 {
					message += "\n" + string(stdin)
				}
			}

			if message == "" {
				return fmt.Errorf("you must provide a message")
			}

			opts := runner.Options{
				ProjectDir:      projectDir,
				Config:          cfg,
				Message:         message,
				Model:           model,
				Agent:           agent,
				SessionID:       sessionID,
				ContinueSession: continueSession,
				Share:           share,
				AttachURL:       attach,
			}

			return runner.Run(opts)
		},
	}

	cmd.Flags().StringVarP(&model, "model", "m", "", "model to use (format: provider/model)")
	cmd.Flags().StringVar(&agent, "agent", "", "agent to use")
	cmd.Flags().StringVarP(&sessionID, "session", "s", "", "session ID to continue")
	cmd.Flags().BoolVarP(&continueSession, "continue", "c", false, "continue the last session")
	cmd.Flags().BoolVar(&share, "share", false, "share the session")
	cmd.Flags().StringVar(&attach, "attach", "", "attach to running server (e.g., http://localhost:4096)")

	return cmd
}
