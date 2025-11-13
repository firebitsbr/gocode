# Quick Start Guide for Developers

This guide will help you get started with developing GoCode.

## Prerequisites

- Go 1.22 or higher
- Git
- Make (optional, but recommended)

## Initial Setup

1. **Clone the repository**
   ```bash
   cd /home/test/Downloads/Github/gocode
   ```

2. **Install dependencies**
   ```bash
   go mod download
   go mod tidy
   ```

3. **Build the project**
   ```bash
   make build
   # or
   go build -o build/gocode ./cmd/gocode
   ```

4. **Run tests**
   ```bash
   make test
   # or
   go test ./...
   ```

## Project Structure

```
gocode/
├── cmd/gocode/          # Main application entry point
├── internal/            # Private application code
│   ├── agent/          # Agent system
│   ├── cli/            # CLI commands
│   ├── config/         # Configuration
│   ├── provider/       # LLM providers
│   ├── runner/         # Non-interactive runner
│   ├── server/         # HTTP server
│   ├── session/        # Session management
│   ├── tool/           # Tool implementations
│   └── tui/            # Terminal UI
├── pkg/                # Public libraries
└── docs/               # Documentation
```

## Development Workflow

### 1. Create a Feature Branch

```bash
git checkout -b feature/my-feature
```

### 2. Make Changes

Edit files in the appropriate directory based on what you're working on:

- **CLI commands**: `internal/cli/`
- **Tools**: `internal/tool/`
- **Agents**: `internal/agent/`
- **TUI**: `internal/tui/`
- **Server**: `internal/server/`

### 3. Write Tests

Create or update tests alongside your changes:

```bash
# Example: internal/tool/mytool_test.go
go test ./internal/tool -v
```

### 4. Run Quality Checks

```bash
# Format code
make fmt

# Run linter
make lint

# Run all tests
make test
```

### 5. Build and Test

```bash
# Build
make build

# Run the binary
./build/gocode --help
```

## Common Development Tasks

### Adding a New CLI Command

1. Create a new file in `internal/cli/`:
   ```go
   // internal/cli/mycommand.go
   package cli
   
   import "github.com/spf13/cobra"
   
   func NewMyCommand() *cobra.Command {
       cmd := &cobra.Command{
           Use:   "mycommand",
           Short: "Description",
           RunE: func(cmd *cobra.Command, args []string) error {
               // Implementation
               return nil
           },
       }
       return cmd
   }
   ```

2. Register it in `internal/cli/root.go`:
   ```go
   rootCmd.AddCommand(NewMyCommand())
   ```

### Adding a New Tool

1. Create `internal/tool/mytool.go`:
   ```go
   package tool
   
   type MyTool struct{}
   
   func (t *MyTool) Name() string {
       return "mytool"
   }
   
   func (t *MyTool) Description() string {
       return "Tool description"
   }
   
   func (t *MyTool) Parameters() map[string]any {
       return map[string]any{
           "param": map[string]any{
               "type": "string",
               "description": "Parameter description",
           },
       }
   }
   
   func (t *MyTool) Execute(params map[string]any) (ToolResult, error) {
       // Implementation
       return ToolResult{}, nil
   }
   ```

2. Write tests in `internal/tool/mytool_test.go`

3. Register in tool registry

### Working with Configuration

Example configuration file (`.gocode/config.yaml`):

```yaml
providers:
  anthropic:
    api_key: ${ANTHROPIC_API_KEY}
    default_model: claude-3-5-sonnet-20241022

agents:
  myagent:
    description: "My custom agent"
    mode: primary
    tools:
      bash: true
      read: true
```

Load configuration in code:

```go
cfg, err := config.Load("", projectDir)
if err != nil {
    return err
}
```

## Next Steps

### Immediate Priorities

1. **Fix compile errors** - Some files have import errors that need resolving
2. **Implement TUI** - Complete the Bubble Tea implementation
3. **Add LLM integration** - Connect to Anthropic/OpenAI APIs
4. **Complete tool system** - Add remaining tools (edit, glob, grep, list)
5. **Session persistence** - Implement save/load for sessions

### Key Files to Implement

Priority order for implementation:

1. `internal/config/config.go` - Configuration loading
2. `internal/tool/*.go` - Tool implementations
3. `internal/provider/anthropic.go` - Anthropic integration
4. `internal/provider/openai.go` - OpenAI integration
5. `internal/session/session.go` - Session management
6. `internal/tui/tui.go` - Terminal UI
7. `internal/server/server.go` - HTTP server

## Debugging

### Enable Verbose Logging

```go
// Add to main.go or relevant places
log.SetLevel(log.DebugLevel)
```

### Run with Debug Info

```bash
go run -v ./cmd/gocode
```

### Profile Performance

```bash
go run -cpuprofile=cpu.prof ./cmd/gocode
go tool pprof cpu.prof
```

## Resources

- **Go Documentation**: https://golang.org/doc/
- **Cobra**: https://github.com/spf13/cobra
- **Viper**: https://github.com/spf13/viper
- **Bubble Tea**: https://github.com/charmbracelet/bubbletea
- **Project Architecture**: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
- **Contributing Guide**: [CONTRIBUTING.md](CONTRIBUTING.md)
- **Roadmap**: [ROADMAP.md](ROADMAP.md)

## Getting Help

- Check existing issues on GitHub
- Read the documentation in `docs/`
- Look at examples in the codebase
- Ask questions in discussions

## Tips

1. **Start small** - Pick one feature to implement completely
2. **Write tests** - Tests help ensure quality and catch regressions
3. **Read the architecture** - Understanding the design helps make better decisions
4. **Use the Makefile** - Common tasks are automated
5. **Follow conventions** - Look at existing code for patterns

## Example Development Session

```bash
# 1. Start fresh
git checkout main
git pull

# 2. Create feature branch
git checkout -b feature/add-grep-tool

# 3. Implement feature
# Edit internal/tool/grep.go
# Edit internal/tool/grep_test.go

# 4. Test
go test ./internal/tool -v

# 5. Check quality
make fmt
make lint
make test

# 6. Commit
git add .
git commit -m "feat(tool): add grep tool for text search"

# 7. Push and create PR
git push origin feature/add-grep-tool
```

Happy coding! 🚀
