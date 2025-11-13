# Architecture Documentation

## Project Structure

```
gocode/
├── cmd/
│   └── gocode/          # Main application entry point
│       └── main.go
├── internal/            # Private application code
│   ├── agent/          # Agent management
│   │   └── agent.go
│   ├── cli/            # CLI commands
│   │   ├── root.go
│   │   ├── run.go
│   │   ├── serve.go
│   │   ├── models.go
│   │   ├── agent.go
│   │   ├── auth.go
│   │   └── session.go
│   ├── config/         # Configuration management
│   │   └── config.go
│   ├── provider/       # LLM provider integrations
│   │   └── provider.go
│   ├── runner/         # Non-interactive mode runner
│   │   └── runner.go
│   ├── server/         # HTTP API server
│   │   └── server.go
│   ├── session/        # Session management
│   │   └── session.go
│   ├── tool/           # Tool implementations
│   │   ├── tool.go     # Tool interface and registry
│   │   ├── read.go     # File reading
│   │   ├── write.go    # File writing
│   │   ├── bash.go     # Command execution
│   │   ├── edit.go     # File editing
│   │   ├── glob.go     # File pattern matching
│   │   ├── grep.go     # Text search
│   │   └── list.go     # Directory listing
│   └── tui/            # Terminal UI
│       └── tui.go
├── pkg/                # Public libraries (if needed)
├── go.mod
├── go.sum
├── Makefile
├── README.md
└── config.example.yaml
```

## Core Components

### 1. CLI Layer (`internal/cli/`)

The CLI layer handles command-line interactions using Cobra:

- **root.go**: Main command and TUI launcher
- **run.go**: Non-interactive mode for running single prompts
- **serve.go**: Background server mode
- **models.go**: List available models
- **agent.go**: Agent management commands
- **auth.go**: Provider authentication
- **session.go**: Session management

### 2. Configuration (`internal/config/`)

Manages application configuration using Viper:

- Reads from `.gocode/config.yaml` or `~/.config/gocode/config.yaml`
- Supports environment variable expansion
- Hierarchical configuration (global → project → agent)

### 3. Agent System (`internal/agent/`)

Manages AI agents with different capabilities:

- **Built-in agents**: build, plan, general
- **Custom agents**: Defined in configuration
- **Permission system**: Control tool access per agent
- **Mode system**: primary, subagent, or all

### 4. Tool System (`internal/tool/`)

Extensible tool framework for agent capabilities:

- **Tool interface**: Standardized tool definition
- **Registry**: Manages available tools
- **Built-in tools**:
  - `read`: Read file contents
  - `write`: Write to files
  - `bash`: Execute shell commands
  - `edit`: Edit files with patches
  - `glob`: Find files by pattern
  - `grep`: Search file contents
  - `list`: List directory contents

### 5. Session Management (`internal/session/`)

Tracks conversation state:

- **Session**: Contains messages and metadata
- **Message**: User/assistant messages with tool calls
- **Persistence**: Save/load sessions
- **History**: Navigate through past sessions

### 6. Provider Integration (`internal/provider/`)

Integrates with LLM providers:

- **Anthropic**: Claude models
- **OpenAI**: GPT models
- **Model registry**: Available models and pricing
- **Credential management**: API key storage

### 7. Terminal UI (`internal/tui/`)

Interactive terminal interface using Bubble Tea:

- **Prompt input**: Chat interface
- **Message display**: Formatted output
- **Tool visualization**: Show tool executions
- **Navigation**: Keyboard shortcuts
- **Theme support**: Customizable colors

### 8. HTTP Server (`internal/server/`)

REST API for programmatic access:

- **Session endpoints**: Create, list, manage sessions
- **Chat endpoints**: Send messages, stream responses
- **Tool endpoints**: Execute tools directly
- **Agent endpoints**: List and configure agents

### 9. Runner (`internal/runner/`)

Non-interactive execution mode:

- Execute single prompts
- Stream responses to stdout
- Attach to running server
- JSON output format

## Data Flow

### TUI Mode

```
User Input → TUI → Session Manager → Agent → Provider (LLM)
                                    ↓
                              Tool Registry → Tool Execution
                                    ↓
                              Session Update → TUI Display
```

### Run Mode

```
CLI Args → Runner → Session Manager → Agent → Provider (LLM)
                                     ↓
                              Tool Registry → Tool Execution
                                     ↓
                              Output to Stdout
```

### Server Mode

```
HTTP Request → Server Handler → Session Manager → Agent → Provider (LLM)
                                                 ↓
                                          Tool Registry → Tool Execution
                                                 ↓
                                          HTTP Response (Stream)
```

## Permission System

Permissions control what actions agents can perform:

1. **Global permissions**: Default for all agents
2. **Agent permissions**: Override for specific agents
3. **Permission types**:
   - `allow`: Execute without confirmation
   - `ask`: Prompt user for confirmation
   - `deny`: Block execution

4. **Permission scopes**:
   - `edit`: File modifications
   - `bash`: Command execution (with pattern matching)
   - `webfetch`: External HTTP requests
   - `doom_loop`: Recursive agent calls
   - `external_directory`: Access outside project

## Extension Points

### Custom Tools

Implement the `Tool` interface:

```go
type CustomTool struct{}

func (t *CustomTool) Name() string {
    return "custom"
}

func (t *CustomTool) Description() string {
    return "Custom tool description"
}

func (t *CustomTool) Parameters() map[string]any {
    return map[string]any{
        "param": map[string]any{
            "type": "string",
            "description": "Parameter description",
        },
    }
}

func (t *CustomTool) Execute(params map[string]any) (ToolResult, error) {
    // Implementation
    return ToolResult{}, nil
}
```

### Custom Providers

Implement the provider interface to add new LLM providers.

### Custom Agents

Define in `config.yaml`:

```yaml
agents:
  myagent:
    description: "My custom agent"
    mode: primary
    model: provider/model
    tools:
      bash: true
      read: true
```

## Technology Stack

- **CLI**: [Cobra](https://github.com/spf13/cobra)
- **Config**: [Viper](https://github.com/spf13/viper)
- **TUI**: [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- **HTTP**: [Gin](https://github.com/gin-gonic/gin) or [Chi](https://github.com/go-chi/chi)
- **Anthropic**: [go-anthropic](https://github.com/liushuangls/go-anthropic)
- **OpenAI**: [go-openai](https://github.com/sashabaranov/go-openai)
- **LSP**: [go-lsp](https://pkg.go.dev/go.lsp.dev/protocol)

## Future Enhancements

- [ ] LSP integration for code intelligence
- [ ] MCP (Model Context Protocol) support
- [ ] Plugin system for custom tools
- [ ] Web UI alongside TUI
- [ ] Multi-agent collaboration
- [ ] Session sharing and export
- [ ] Telemetry and analytics
- [ ] Cloud sync for sessions
