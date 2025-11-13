package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	LLM         LLMConfig                 `mapstructure:"llm"`
	Providers   map[string]ProviderConfig `mapstructure:"providers"`
	Agents      map[string]AgentConfig    `mapstructure:"agents"`
	Permissions PermissionConfig          `mapstructure:"permissions"`
	Tools       map[string]bool           `mapstructure:"tools"`
	LSP         map[string]LSPConfig      `mapstructure:"lsp"`
	MCP         []MCPServerConfig         `mapstructure:"mcp"`
}

// LLMConfig represents LLM general configuration
type LLMConfig struct {
	DefaultProvider string `mapstructure:"default_provider"`
	DefaultModel    string `mapstructure:"default_model"`
}

// ProviderConfig represents provider configuration
type ProviderConfig struct {
	APIKey       string `mapstructure:"api_key"`
	BaseURL      string `mapstructure:"base_url"`
	DefaultModel string `mapstructure:"default_model"`
	Enabled      bool   `mapstructure:"enabled"`
}

// AgentConfig represents agent configuration
type AgentConfig struct {
	Description string           `mapstructure:"description"`
	Mode        string           `mapstructure:"mode"` // primary, subagent, all
	Model       string           `mapstructure:"model"`
	Prompt      string           `mapstructure:"prompt"`
	Temperature float64          `mapstructure:"temperature"`
	TopP        float64          `mapstructure:"top_p"`
	Tools       map[string]bool  `mapstructure:"tools"`
	Permissions PermissionConfig `mapstructure:"permissions"`
	Color       string           `mapstructure:"color"`
	Options     map[string]any   `mapstructure:"options"`
}

// PermissionConfig represents permission configuration
type PermissionConfig struct {
	Edit              string            `mapstructure:"edit"`               // ask, allow, deny
	Bash              map[string]string `mapstructure:"bash"`               // pattern -> permission
	WebFetch          string            `mapstructure:"webfetch"`           // ask, allow, deny
	DoomLoop          string            `mapstructure:"doom_loop"`          // ask, allow, deny
	ExternalDirectory string            `mapstructure:"external_directory"` // ask, allow, deny
}

// LSPConfig represents LSP server configuration
type LSPConfig struct {
	Command        []string          `mapstructure:"command"`
	Extensions     []string          `mapstructure:"extensions"`
	Disabled       bool              `mapstructure:"disabled"`
	Env            map[string]string `mapstructure:"env"`
	Initialization map[string]any    `mapstructure:"initialization"`
}

// MCPServerConfig represents MCP server configuration
type MCPServerConfig struct {
	Name        string            `mapstructure:"name"`
	Command     []string          `mapstructure:"command"`
	Environment map[string]string `mapstructure:"environment"`
	Disabled    bool              `mapstructure:"disabled"`
}

// Load loads configuration from file or defaults
func Load(configFile, projectDir string) (*Config, error) {
	v := viper.New()

	// Set defaults
	v.SetDefault("permissions.edit", "ask")
	v.SetDefault("permissions.webfetch", "allow")
	v.SetDefault("permissions.doom_loop", "ask")
	v.SetDefault("permissions.external_directory", "ask")

	// Default bash permissions
	v.SetDefault("permissions.bash", map[string]string{
		"git *":  "allow",
		"ls *":   "allow",
		"cat *":  "allow",
		"grep *": "allow",
		"*":      "ask",
	})

	// Configure viper
	v.SetConfigType("yaml")
	v.SetConfigName("config")

	// Add search paths
	if configFile != "" {
		v.SetConfigFile(configFile)
	} else {
		// Look in project directory
		v.AddConfigPath(filepath.Join(projectDir, ".gocode"))
		// Look in user config directory
		homeDir, err := os.UserHomeDir()
		if err == nil {
			v.AddConfigPath(filepath.Join(homeDir, ".config", "gocode"))
			v.AddConfigPath(filepath.Join(homeDir, ".gocode"))
		}
	}

	// Read environment variables
	v.SetEnvPrefix("GOCODE")
	v.AutomaticEnv()

	// Read config file
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
		// Config file not found, use defaults
	}

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	return &config, nil
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		Providers: map[string]ProviderConfig{},
		Agents: map[string]AgentConfig{
			"build": {
				Description: "Full development agent with all tools enabled",
				Mode:        "primary",
				Tools:       map[string]bool{},
			},
			"plan": {
				Description: "Planning agent without file modifications",
				Mode:        "primary",
				Tools:       map[string]bool{},
				Permissions: PermissionConfig{
					Edit: "deny",
					Bash: map[string]string{
						"git *":  "allow",
						"ls *":   "allow",
						"cat *":  "allow",
						"grep *": "allow",
						"*":      "ask",
					},
				},
			},
		},
		Permissions: PermissionConfig{
			Edit:              "ask",
			WebFetch:          "allow",
			DoomLoop:          "ask",
			ExternalDirectory: "ask",
			Bash: map[string]string{
				"*": "ask",
			},
		},
		Tools: map[string]bool{},
	}
}
