# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- **BREAKING**: Updated minimum Go version requirement from 1.24.0 to 1.25.4
  - Updated `go.mod` to require Go 1.25.4
  - Updated `Dockerfile` to use `golang:1.25-alpine` base image
  - Updated `Dockerfile.dev` to use `golang:1.25-alpine` base image
  - Updated GitHub Actions CI/CD workflow to use Go 1.25.4
  - Added Requirements section to README.md documenting Go 1.25.4+ requirement
- **BREAKING**: Updated all Go packages to latest compatible versions:
  - `github.com/charmbracelet/bubbletea` v1.3.4 → v1.3.10
  - `github.com/spf13/cobra` v1.8.0 → v1.10.1
  - `github.com/sashabaranov/go-openai` v1.20.4 → v1.41.2
  - `github.com/liushuangls/go-anthropic/v2` v2.2.0 → v2.16.2
  - Multiple Charm packages updated (lipgloss, x/ansi, x/term, colorprofile)
  - Updated gin, sonic, validator, and other HTTP/JSON packages
- Docker Compose now uses modern syntax (removed deprecated `version: '3.8'`)
- Air live reload tool now installs latest version (compatible with Go 1.25+)

### Fixed

- Fixed duplicate `package` declarations in `internal/tool/list.go` and `internal/tool/grep.go`
- Fixed Anthropic provider to use typed `anthropic.Model` in request struct

### Added

- Initial project structure
- CLI framework using Cobra
- Configuration system using Viper
- Basic tool system (read, write, bash)
- Agent management foundation
- Session management structure
- TUI framework using Bubble Tea
- HTTP server foundation
- Project documentation
  - README with quickstart guide
  - ARCHITECTURE documentation
  - CONTRIBUTING guidelines
  - ROADMAP for future development
- Configuration example file
- MIT License
- Makefile for common tasks
- Unit tests for tools

### Changed

- N/A

### Deprecated

- N/A

### Removed

- N/A

### Fixed

- N/A

### Security

- N/A

## [0.1.0] - TBD

### Planned

- Complete TUI implementation
- LLM provider integration (Anthropic, OpenAI)
- Full tool system implementation
- Session persistence
- Permission system
- Command execution

## Future Versions

See [ROADMAP.md](ROADMAP.md) for planned features and timeline.
