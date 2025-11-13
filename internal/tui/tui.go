package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/maurorisonho/gocode/internal/agent"
	"github.com/maurorisonho/gocode/internal/config"
	"github.com/maurorisonho/gocode/internal/provider"
	"github.com/maurorisonho/gocode/internal/session"
)

// Options contains options for the TUI
type Options struct {
	ProjectDir      string
	Config          *config.Config
	ContinueSession bool
	SessionID       string
	InitialPrompt   string
	Model           string
	Agent           string
	Port            int
	Hostname        string
}

// Start starts the TUI
func Start(opts Options) error {
	m := NewModel(opts)

	p := tea.NewProgram(
		m,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("error running TUI: %w", err)
	}

	return nil
}

// Message types
type responseMsg struct {
	content string
}

type errorMsg struct {
	err error
}

type toolExecutionMsg struct {
	tool   string
	status string
}

// Model represents the TUI model
type Model struct {
	opts   Options
	width  int
	height int
	ready  bool
	err    error

	// Components
	viewport viewport.Model
	textarea textarea.Model
	spinner  spinner.Model

	// State
	messages     []Message
	isProcessing bool
	session      *session.Session
	agent        *agent.Agent
	provider     provider.Provider

	// Styles
	userStyle      lipgloss.Style
	assistantStyle lipgloss.Style
	systemStyle    lipgloss.Style
	toolStyle      lipgloss.Style
	errorStyle     lipgloss.Style
}

// Message represents a chat message
type Message struct {
	Role      string
	Content   string
	Timestamp time.Time
	ToolCalls []ToolCall
}

// ToolCall represents a tool execution
type ToolCall struct {
	Name   string
	Status string
	Result string
}

// NewModel creates a new TUI model
func NewModel(opts Options) Model {
	ta := textarea.New()
	ta.Placeholder = "Digite sua mensagem... (Ctrl+S para enviar, Ctrl+C para sair)"
	ta.Focus()
	ta.Prompt = "│ "
	ta.CharLimit = 4000
	ta.SetWidth(80)
	ta.SetHeight(3)
	ta.ShowLineNumbers = false
	ta.KeyMap.InsertNewline.SetEnabled(true)

	vp := viewport.New(80, 20)
	vp.SetContent("")

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	m := Model{
		opts:           opts,
		textarea:       ta,
		viewport:       vp,
		spinner:        sp,
		messages:       make([]Message, 0),
		isProcessing:   false,
		userStyle:      lipgloss.NewStyle().Foreground(lipgloss.Color("86")),
		assistantStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("212")),
		systemStyle:    lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Italic(true),
		toolStyle:      lipgloss.NewStyle().Foreground(lipgloss.Color("214")),
		errorStyle:     lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true),
	}

	// Initialize session
	m.session = session.NewSession(opts.ProjectDir, opts.Model, opts.Agent)

	// Initialize provider
	providerName := opts.Config.LLM.DefaultProvider
	if providerName == "" {
		providerName = "anthropic"
	}

	var err error
	m.provider, err = provider.NewProvider(providerName, opts.Config)
	if err != nil {
		m.err = fmt.Errorf("failed to initialize provider: %w", err)
	}

	// Initialize agent
	m.agent = agent.NewAgent(m.provider, opts.ProjectDir)

	// Add initial prompt if provided
	if opts.InitialPrompt != "" {
		m.messages = append(m.messages, Message{
			Role:      "user",
			Content:   opts.InitialPrompt,
			Timestamp: time.Now(),
		})
	}

	return m
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		textarea.Blink,
		m.spinner.Tick,
	)
}

// Update updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		tiCmd tea.Cmd
		vpCmd tea.Cmd
		spCmd tea.Cmd
	)

	m.textarea, tiCmd = m.textarea.Update(msg)
	m.viewport, vpCmd = m.viewport.Update(msg)
	m.spinner, spCmd = m.spinner.Update(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "ctrl+s":
			if !m.isProcessing && m.textarea.Value() != "" {
				return m, m.sendMessage()
			}

		case "esc":
			if m.textarea.Focused() {
				m.textarea.Blur()
			} else {
				m.textarea.Focus()
				return m, textarea.Blink
			}

		case "ctrl+l":
			m.messages = make([]Message, 0)
			m.updateViewport()
		}

	case tea.WindowSizeMsg:
		headerHeight := 3
		footerHeight := 5
		verticalMarginHeight := headerHeight + footerHeight

		if !m.ready {
			m.viewport = viewport.New(msg.Width, msg.Height-verticalMarginHeight)
			m.viewport.YPosition = headerHeight
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height - verticalMarginHeight
		}

		m.textarea.SetWidth(msg.Width - 4)
		m.width = msg.Width
		m.height = msg.Height

	case responseMsg:
		m.messages = append(m.messages, Message{
			Role:      "assistant",
			Content:   msg.content,
			Timestamp: time.Now(),
		})
		m.isProcessing = false
		m.updateViewport()

	case errorMsg:
		m.err = msg.err
		m.isProcessing = false

	case toolExecutionMsg:
		// Update the last message with tool execution info
		if len(m.messages) > 0 {
			lastIdx := len(m.messages) - 1
			m.messages[lastIdx].ToolCalls = append(m.messages[lastIdx].ToolCalls, ToolCall{
				Name:   msg.tool,
				Status: msg.status,
			})
		}
		m.updateViewport()

	case spinner.TickMsg:
		if m.isProcessing {
			return m, spCmd
		}
	}

	return m, tea.Batch(tiCmd, vpCmd, spCmd)
}

// View renders the model
func (m Model) View() string {
	if !m.ready {
		return "\n  Initializing GoCode TUI..."
	}

	var b strings.Builder

	// Header
	header := m.renderHeader()
	b.WriteString(header)
	b.WriteString("\n")

	// Chat viewport
	b.WriteString(m.viewport.View())
	b.WriteString("\n\n")

	// Input area
	b.WriteString(m.textarea.View())
	b.WriteString("\n")

	// Footer
	footer := m.renderFooter()
	b.WriteString(footer)

	return b.String()
}

func (m *Model) renderHeader() string {
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86")).
		Render("🤖 GoCode Chat")

	model := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Render(fmt.Sprintf("Model: %s", m.opts.Model))

	provider := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Render(fmt.Sprintf("Provider: %s", m.opts.Config.LLM.DefaultProvider))

	return fmt.Sprintf("%s │ %s │ %s", title, model, provider)
}

func (m *Model) renderFooter() string {
	var status string
	if m.isProcessing {
		status = fmt.Sprintf("%s Processing...", m.spinner.View())
	} else {
		status = "Ready"
	}

	help := "Ctrl+S: Send │ Ctrl+L: Clear │ Ctrl+C: Quit"

	statusStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))

	if m.err != nil {
		return m.errorStyle.Render(fmt.Sprintf("Error: %v", m.err))
	}

	return fmt.Sprintf("%s\n%s", statusStyle.Render(status), statusStyle.Render(help))
}

func (m *Model) sendMessage() tea.Cmd {
	userMsg := strings.TrimSpace(m.textarea.Value())
	if userMsg == "" {
		return nil
	}

	// Add user message
	m.messages = append(m.messages, Message{
		Role:      "user",
		Content:   userMsg,
		Timestamp: time.Now(),
	})

	// Clear textarea
	m.textarea.Reset()
	m.isProcessing = true
	m.updateViewport()

	// Get response from agent
	return func() tea.Msg {
		ctx := context.Background()

		// Convert messages to provider format
		providerMessages := make([]provider.Message, len(m.messages))
		for i, msg := range m.messages {
			providerMessages[i] = provider.Message{
				Role:    msg.Role,
				Content: msg.Content,
			}
		}

		// Call provider
		response, err := m.provider.Chat(ctx, provider.ChatRequest{
			Messages: providerMessages,
			Model:    m.opts.Model,
		})

		if err != nil {
			return errorMsg{err: err}
		}

		return responseMsg{content: response.Content}
	}
}

func (m *Model) updateViewport() {
	var content strings.Builder

	for _, msg := range m.messages {
		timestamp := msg.Timestamp.Format("15:04:05")

		switch msg.Role {
		case "user":
			content.WriteString(m.userStyle.Render(fmt.Sprintf("[%s] You: ", timestamp)))
			content.WriteString(msg.Content)
			content.WriteString("\n\n")

		case "assistant":
			content.WriteString(m.assistantStyle.Render(fmt.Sprintf("[%s] Assistant: ", timestamp)))
			content.WriteString(msg.Content)
			content.WriteString("\n")

			// Show tool calls if any
			if len(msg.ToolCalls) > 0 {
				content.WriteString(m.toolStyle.Render("  Tools executed:\n"))
				for _, tool := range msg.ToolCalls {
					content.WriteString(m.toolStyle.Render(fmt.Sprintf("    • %s: %s\n", tool.Name, tool.Status)))
				}
			}
			content.WriteString("\n")

		case "system":
			content.WriteString(m.systemStyle.Render(fmt.Sprintf("[%s] System: %s", timestamp, msg.Content)))
			content.WriteString("\n\n")
		}
	}

	m.viewport.SetContent(content.String())
	m.viewport.GotoBottom()
}
