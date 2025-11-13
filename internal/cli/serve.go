package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/maurorisonho/gocode/internal/config"
	"github.com/maurorisonho/gocode/internal/server"
)

// NewServeCommand creates the serve command
func NewServeCommand() *cobra.Command {
	var (
		port     int
		hostname string
	)

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start gocode server",
		Long: `Start the gocode server in the background.
This allows you to attach to it from other terminals using 'gocode run --attach'.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			projectDir, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("failed to get current directory: %w", err)
			}

			cfg, err := config.Load("", projectDir)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			opts := server.Options{
				ProjectDir: projectDir,
				Config:     cfg,
				Port:       port,
				Hostname:   hostname,
			}

			fmt.Printf("Starting server on %s:%d\n", hostname, port)
			return server.Start(opts)
		},
	}

	cmd.Flags().IntVar(&port, "port", 4096, "port to listen on")
	cmd.Flags().StringVar(&hostname, "hostname", "127.0.0.1", "hostname to listen on")

	return cmd
}
