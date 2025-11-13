package session

import (
	"time"

	"github.com/maurorisonho/gocode/internal/agent"
)

// Session represents a chat session
type Session struct {
	ID         string
	ProjectDir string
	Agent      *agent.Agent
	Messages   []Message
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Metadata   map[string]any
}

// Message represents a message in a session
type Message struct {
	ID        string
	Role      string // user, assistant, system
	Content   string
	Timestamp time.Time
	ToolCalls []ToolCall
	Metadata  map[string]any
}

// ToolCall represents a tool invocation
type ToolCall struct {
	ID       string
	ToolName string
	Input    map[string]any
	Output   string
	Error    string
	Metadata map[string]any
}

// Manager manages sessions
type Manager struct {
	sessions map[string]*Session
}

// NewManager creates a new session manager
func NewManager() *Manager {
	return &Manager{
		sessions: make(map[string]*Session),
	}
}

// CreateSession creates a new session
func (m *Manager) CreateSession(projectDir string, agent *agent.Agent) *Session {
	session := &Session{
		ID:         generateID(),
		ProjectDir: projectDir,
		Agent:      agent,
		Messages:   []Message{},
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
		Metadata:   make(map[string]any),
	}

	m.sessions[session.ID] = session
	return session
}

// NewSession creates a new session directly (convenience function)
func NewSession(projectDir, model, agentName string) *Session {
	return &Session{
		ID:         generateID(),
		ProjectDir: projectDir,
		Messages:   []Message{},
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
		Metadata: map[string]any{
			"model": model,
			"agent": agentName,
		},
	}
}

// GetSession returns a session by ID
func (m *Manager) GetSession(id string) (*Session, bool) {
	session, ok := m.sessions[id]
	return session, ok
}

// ListSessions returns all sessions
func (m *Manager) ListSessions() []*Session {
	sessions := make([]*Session, 0, len(m.sessions))
	for _, session := range m.sessions {
		sessions = append(sessions, session)
	}
	return sessions
}

// generateID generates a unique session ID
func generateID() string {
	// TODO: Implement proper ID generation
	return "session_" + time.Now().Format("20060102_150405")
}
