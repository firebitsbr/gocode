package agent

import (
	"github.com/maurorisonho/gocode/internal/config"
	"github.com/maurorisonho/gocode/internal/provider"
)

// Agent represents an AI agent
type Agent struct {
	Name        string
	Description string
	Mode        string // primary, subagent, all
	Config      config.AgentConfig
	BuiltIn     bool
	Provider    provider.Provider
	ProjectDir  string
}

// NewAgent creates a new agent instance
func NewAgent(prov provider.Provider, projectDir string) *Agent {
	return &Agent{
		Name:        "default",
		Description: "Default agent",
		Mode:        "primary",
		BuiltIn:     true,
		Provider:    prov,
		ProjectDir:  projectDir,
	}
}

// Manager manages agents
type Manager struct {
	agents map[string]*Agent
	config *config.Config
}

// NewManager creates a new agent manager
func NewManager(cfg *config.Config) *Manager {
	return &Manager{
		agents: make(map[string]*Agent),
		config: cfg,
	}
}

// LoadAgents loads all agents from configuration
func (m *Manager) LoadAgents() error {
	// Load built-in agents
	m.agents["build"] = &Agent{
		Name:        "build",
		Description: "Full development agent with all tools enabled",
		Mode:        "primary",
		BuiltIn:     true,
	}

	m.agents["plan"] = &Agent{
		Name:        "plan",
		Description: "Planning agent without file modifications",
		Mode:        "primary",
		BuiltIn:     true,
	}

	m.agents["general"] = &Agent{
		Name:        "general",
		Description: "General-purpose subagent for complex tasks",
		Mode:        "subagent",
		BuiltIn:     true,
	}

	// Load custom agents from config
	for name, agentCfg := range m.config.Agents {
		m.agents[name] = &Agent{
			Name:        name,
			Description: agentCfg.Description,
			Mode:        agentCfg.Mode,
			Config:      agentCfg,
			BuiltIn:     false,
		}
	}

	return nil
}

// GetAgent returns an agent by name
func (m *Manager) GetAgent(name string) (*Agent, bool) {
	agent, ok := m.agents[name]
	return agent, ok
}

// ListAgents returns all available agents
func (m *Manager) ListAgents() []*Agent {
	agents := make([]*Agent, 0, len(m.agents))
	for _, agent := range m.agents {
		agents = append(agents, agent)
	}
	return agents
}
