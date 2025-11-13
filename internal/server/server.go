package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/maurorisonho/gocode/internal/agent"
	"github.com/maurorisonho/gocode/internal/config"
	"github.com/maurorisonho/gocode/internal/provider"
	"github.com/maurorisonho/gocode/internal/session"
)

// Options contains options for the server
type Options struct {
	ProjectDir string
	Config     *config.Config
	Port       int
	Hostname   string
}

// Server represents the HTTP server
type Server struct {
	opts           Options
	router         *gin.Engine
	sessionManager *session.Manager
	agentManager   *agent.Manager
}

// Start starts the HTTP server
func Start(opts Options) error {
	server := &Server{
		opts:           opts,
		sessionManager: session.NewManager(),
		agentManager:   agent.NewManager(opts.Config),
	}

	if err := server.agentManager.LoadAgents(); err != nil {
		return fmt.Errorf("failed to load agents: %w", err)
	}

	// Set Gin mode
	if opts.Config != nil {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create router
	server.router = gin.Default()

	// Setup routes
	server.setupRoutes()

	// Start server
	addr := fmt.Sprintf("%s:%d", opts.Hostname, opts.Port)
	fmt.Printf("🚀 Server starting on http://%s\n", addr)
	fmt.Println("📚 API endpoints:")
	fmt.Println("  POST /api/chat - Send a chat message")
	fmt.Println("  GET  /api/sessions - List all sessions")
	fmt.Println("  GET  /api/sessions/:id - Get session by ID")
	fmt.Println("  POST /api/sessions - Create new session")
	fmt.Println("  GET  /api/agents - List all agents")
	fmt.Println("  GET  /api/models - List all models")
	fmt.Println("  GET  /health - Health check")

	return server.router.Run(addr)
}

func (s *Server) setupRoutes() {
	// Health check
	s.router.GET("/health", s.healthHandler)

	// API routes
	api := s.router.Group("/api")
	{
		// Chat
		api.POST("/chat", s.chatHandler)

		// Sessions
		api.GET("/sessions", s.listSessionsHandler)
		api.GET("/sessions/:id", s.getSessionHandler)
		api.POST("/sessions", s.createSessionHandler)

		// Agents
		api.GET("/agents", s.listAgentsHandler)

		// Models
		api.GET("/models", s.listModelsHandler)
	}
}

// Health check handler
func (s *Server) healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"version": "1.0.0",
	})
}

// Chat request/response types
type ChatRequest struct {
	SessionID string `json:"session_id,omitempty"`
	Message   string `json:"message" binding:"required"`
	Model     string `json:"model,omitempty"`
	Provider  string `json:"provider,omitempty"`
}

type ChatResponse struct {
	SessionID string `json:"session_id"`
	Response  string `json:"response"`
	Usage     Usage  `json:"usage,omitempty"`
}

type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// Chat handler
func (s *Server) chatHandler(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get or create session
	var sess *session.Session
	if req.SessionID != "" {
		var ok bool
		sess, ok = s.sessionManager.GetSession(req.SessionID)
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
			return
		}
	}

	// Determine provider
	providerName := req.Provider
	if providerName == "" {
		providerName = s.opts.Config.LLM.DefaultProvider
		if providerName == "" {
			providerName = "anthropic"
		}
	}

	// Determine model
	model := req.Model
	if model == "" {
		model = s.opts.Config.LLM.DefaultModel
		if model == "" {
			model = "claude-3-5-sonnet-20241022"
		}
	}

	// Create provider
	prov, err := provider.NewProvider(providerName, s.opts.Config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create messages
	messages := []provider.ChatMessage{{
		Role:    "user",
		Content: req.Message,
	}}

	// If session exists, add history
	if sess != nil {
		for _, msg := range sess.Messages {
			messages = append([]provider.ChatMessage{{
				Role:    msg.Role,
				Content: msg.Content,
			}}, messages...)
		}
	}

	// Call provider
	ctx := context.Background()
	response, err := prov.Chat(ctx, provider.ChatRequest{
		Model:    model,
		Messages: messages,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create session if needed
	if sess == nil {
		ag := agent.NewAgent(prov, s.opts.ProjectDir)
		sess = s.sessionManager.CreateSession(s.opts.ProjectDir, ag)
	}

	// Add messages to session
	sess.Messages = append(sess.Messages, session.Message{
		Role:    "user",
		Content: req.Message,
	})
	sess.Messages = append(sess.Messages, session.Message{
		Role:    "assistant",
		Content: response.Content,
	})

	// Return response
	c.JSON(http.StatusOK, ChatResponse{
		SessionID: sess.ID,
		Response:  response.Content,
		Usage: Usage{
			InputTokens:  response.Usage.InputTokens,
			OutputTokens: response.Usage.OutputTokens,
		},
	})
}

// List sessions handler
func (s *Server) listSessionsHandler(c *gin.Context) {
	sessions := s.sessionManager.ListSessions()
	c.JSON(http.StatusOK, sessions)
}

// Get session handler
func (s *Server) getSessionHandler(c *gin.Context) {
	sessionID := c.Param("id")
	sess, ok := s.sessionManager.GetSession(sessionID)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}
	c.JSON(http.StatusOK, sess)
}

// Create session handler
func (s *Server) createSessionHandler(c *gin.Context) {
	// Get default provider
	providerName := s.opts.Config.LLM.DefaultProvider
	if providerName == "" {
		providerName = "anthropic"
	}

	prov, err := provider.NewProvider(providerName, s.opts.Config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ag := agent.NewAgent(prov, s.opts.ProjectDir)
	sess := s.sessionManager.CreateSession(s.opts.ProjectDir, ag)

	c.JSON(http.StatusCreated, sess)
}

// List agents handler
func (s *Server) listAgentsHandler(c *gin.Context) {
	agents := s.agentManager.ListAgents()
	c.JSON(http.StatusOK, agents)
}

// List models handler
func (s *Server) listModelsHandler(c *gin.Context) {
	models, err := provider.ListModels(s.opts.Config, "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, models)
}
