package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/maurorisonho/gocode/internal/session"
	"github.com/spf13/cobra"
)

// NewSessionCommand creates the session command
func NewSessionCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "session",
		Short: "Manage sessions",
		Long:  `List, export, and import sessions.`,
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List all sessions",
		RunE: func(cmd *cobra.Command, args []string) error {
			homeDir, err := os.UserHomeDir()
			if err != nil {
				return fmt.Errorf("failed to get home directory: %w", err)
			}

			sessionsDir := filepath.Join(homeDir, ".gocode", "sessions")

			if _, err := os.Stat(sessionsDir); os.IsNotExist(err) {
				fmt.Println("No sessions found")
				return nil
			}

			entries, err := os.ReadDir(sessionsDir)
			if err != nil {
				return fmt.Errorf("failed to read sessions directory: %w", err)
			}

			if len(entries) == 0 {
				fmt.Println("No sessions found")
				return nil
			}

			fmt.Println("Sessions:")
			fmt.Println()

			for _, entry := range entries {
				if entry.IsDir() {
					continue
				}

				sessionPath := filepath.Join(sessionsDir, entry.Name())
				data, err := os.ReadFile(sessionPath)
				if err != nil {
					continue
				}

				var sess session.Session
				if err := json.Unmarshal(data, &sess); err != nil {
					continue
				}

				fmt.Printf("  ID: %s\n", sess.ID)
				fmt.Printf("  Created: %s\n", sess.CreatedAt.Format(time.RFC3339))
				fmt.Printf("  Messages: %d\n", len(sess.Messages))
				fmt.Println()
			}

			return nil
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "export [sessionID]",
		Short: "Export a session",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sessionID := args[0]

			homeDir, err := os.UserHomeDir()
			if err != nil {
				return fmt.Errorf("failed to get home directory: %w", err)
			}

			sessionPath := filepath.Join(homeDir, ".gocode", "sessions", sessionID+".json")

			data, err := os.ReadFile(sessionPath)
			if err != nil {
				return fmt.Errorf("failed to read session: %w", err)
			}

			outputPath := sessionID + "_export.json"
			if err := os.WriteFile(outputPath, data, 0644); err != nil {
				return fmt.Errorf("failed to write export: %w", err)
			}

			fmt.Printf("Session exported to: %s\n", outputPath)
			return nil
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "import [file]",
		Short: "Import a session",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			importPath := args[0]

			data, err := os.ReadFile(importPath)
			if err != nil {
				return fmt.Errorf("failed to read import file: %w", err)
			}

			var sess session.Session
			if err := json.Unmarshal(data, &sess); err != nil {
				return fmt.Errorf("invalid session file: %w", err)
			}

			homeDir, err := os.UserHomeDir()
			if err != nil {
				return fmt.Errorf("failed to get home directory: %w", err)
			}

			sessionsDir := filepath.Join(homeDir, ".gocode", "sessions")
			if err := os.MkdirAll(sessionsDir, 0755); err != nil {
				return fmt.Errorf("failed to create sessions directory: %w", err)
			}

			sessionPath := filepath.Join(sessionsDir, sess.ID+".json")
			if err := os.WriteFile(sessionPath, data, 0644); err != nil {
				return fmt.Errorf("failed to save session: %w", err)
			}

			fmt.Printf("Session imported: %s\n", sess.ID)
			return nil
		},
	})

	return cmd
}
