# Package Versions

## Main Dependencies (Updated November 2025)

### Core Framework
- **Go**: 1.25.4
- **Cobra CLI**: v1.10.1 (was v1.8.0) - Command-line interface framework
- **Viper**: v1.18.2 - Configuration management

### Terminal UI (Charm)
- **Bubble Tea**: v1.3.10 (was v1.3.4) - Terminal UI framework
- **Bubbles**: v0.21.0 - TUI components
- **Lipgloss**: v1.1.0 - Terminal styling
- **Charm X packages**:
  - `x/ansi`: v0.11.0 (was v0.8.0)
  - `x/term`: v0.2.2 (was v0.2.1)
  - `x/cellbuf`: v0.0.14
  - `colorprofile`: v0.3.3

### LLM Provider SDKs
- **OpenAI**: v1.41.2 (was v1.20.4) - Major version jump with new features
- **Anthropic**: v2.16.2 (was v2.2.0) - Claude API client with typed models
- **Google Gemini**: v0.20.1 - Generative AI SDK

### Web Framework
- **Gin**: v1.11.0 - HTTP web framework
- **Sonic**: v1.14.2 - Fast JSON library
- **Validator**: v10.28.0 - Input validation

### Utilities
- **UUID**: v1.6.0 - UUID generation
- **Go YAML**: v1.18.0 - YAML parsing
- **Go JSON**: v0.10.5 - JSON parsing

## Development Tools

### Testing & Debugging
- **Delve**: latest - Go debugger (Docker dev image)
- **Air**: latest - Live reload for Go apps (Docker dev image)

### Build Tools
- **Docker**: Multi-stage builds with Alpine 3.19
- **GoReleaser**: v2 - Automated release management

## Compatibility Matrix

| Go Version | Min | Recommended | Max Tested |
|------------|-----|-------------|------------|
| **1.25.4** | ✅  | ✅          | ✅         |
| 1.24.x     | ❌  | ❌          | N/A        |

| Package | Version | Go Requirement | Notes |
|---------|---------|----------------|-------|
| cobra | v1.10.1 | 1.22+ | CLI framework |
| bubbletea | v1.3.10 | 1.23+ | TUI framework |
| go-openai | v1.41.2 | 1.20+ | OpenAI SDK |
| go-anthropic | v2.16.2 | 1.21+ | Anthropic SDK, typed models |
| gin | v1.11.0 | 1.21+ | Web framework |

## Breaking Changes

### Anthropic SDK (v2.2.0 → v2.16.2)

**Breaking Change**: `MessagesRequest.Model` now requires typed `anthropic.Model`

```go
// Before (v2.2.0)
chatReq := anthropic.MessagesRequest{
    Model: modelString,  // string
}

// After (v2.16.2)
chatReq := anthropic.MessagesRequest{
    Model: anthropic.Model(modelString),  // typed Model
}
```

### Cobra (v1.8.0 → v1.10.1)

No breaking changes for gocode usage, but new features available:
- Improved shell completions
- Better error handling
- Enhanced documentation generation

### Bubble Tea (v1.3.4 → v1.3.10)

Minor improvements and bug fixes:
- Better terminal detection
- Improved color profile handling
- Enhanced clipboard support

## Update Guide

To update packages in your gocode fork:

```bash
# Update specific packages
go get -u github.com/charmbracelet/bubbletea@latest
go get -u github.com/spf13/cobra@latest
go get -u github.com/sashabaranov/go-openai@latest
go get -u github.com/liushuangls/go-anthropic/v2@latest

# Clean up go.mod
go mod tidy

# Test compilation
go build -v ./...

# Run tests
go test ./...
```

## Version History

### 2025-11-12: Major Update
- Go 1.24.0 → 1.25.4
- All packages updated to latest compatible versions
- Fixed compatibility issues with Anthropic SDK
- Removed duplicate package declarations

### Previous
- Initial setup with Go 1.24.0
- Core packages selected for stability

---

For more details, see [CHANGELOG.md](../CHANGELOG.md)
