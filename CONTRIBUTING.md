# Contributing to GoCode

Thank you for your interest in contributing to GoCode! This document provides guidelines and instructions for contributing.

## Getting Started

1. Fork the repository
2. Clone your fork:
   ```bash
   git clone https://github.com/maurorisonho/gocode.git
   cd gocode
   ```

3. Install dependencies:
   ```bash
   go mod download
   ```

4. Build the project:
   ```bash
   make build
   ```

## Development Setup

### Prerequisites

- Go 1.22 or higher
- Git
- Make

### Project Structure

See [ARCHITECTURE.md](docs/ARCHITECTURE.md) for detailed information about the project structure.

### Running Tests

```bash
make test
```

Run tests with coverage:

```bash
make test-coverage
```

### Code Style

Format your code before committing:

```bash
make fmt
```

Lint your code:

```bash
make lint
```

## Making Changes

### Branch Naming

- Feature: `feature/description`
- Bug fix: `fix/description`
- Documentation: `docs/description`
- Refactor: `refactor/description`

### Commit Messages

Follow conventional commits format:

```
type(scope): description

[optional body]

[optional footer]
```

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting, etc.)
- `refactor`: Code refactoring
- `test`: Adding or updating tests
- `chore`: Maintenance tasks

Examples:
```
feat(tool): add glob tool for file pattern matching
fix(tui): fix prompt input cursor position
docs(readme): update installation instructions
```

## Pull Request Process

1. Update the README.md or documentation with details of changes if needed
2. Update tests to cover your changes
3. Ensure all tests pass
4. Update the CHANGELOG.md with your changes
5. Submit a pull request with a clear description of the changes

### Pull Request Template

```markdown
## Description
Brief description of what this PR does

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Testing
Describe how you tested your changes

## Checklist
- [ ] Code follows project style guidelines
- [ ] Tests added/updated and passing
- [ ] Documentation updated if needed
- [ ] No breaking changes (or clearly documented)
```

## Adding New Features

### Adding a New Tool

1. Create a new file in `internal/tool/`:
   ```go
   package tool
   
   type MyTool struct{}
   
   func (t *MyTool) Name() string {
       return "mytool"
   }
   
   func (t *MyTool) Description() string {
       return "Description of what this tool does"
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

2. Register the tool in the registry
3. Add tests in `internal/tool/mytool_test.go`
4. Update documentation

### Adding a New Provider

1. Create provider implementation in `internal/provider/`
2. Implement the provider interface
3. Add configuration support
4. Add tests
5. Update documentation

### Adding a CLI Command

1. Create command file in `internal/cli/`
2. Use Cobra command structure
3. Add command to root in `root.go`
4. Add tests
5. Update README with command usage

## Testing Guidelines

### Unit Tests

- Write tests for all new functions
- Aim for >80% code coverage
- Use table-driven tests where appropriate
- Mock external dependencies

Example:
```go
func TestMyFunction(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    string
        wantErr bool
    }{
        {"valid input", "test", "result", false},
        {"invalid input", "", "", true},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := MyFunction(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("MyFunction() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if got != tt.want {
                t.Errorf("MyFunction() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### Integration Tests

- Test complete workflows
- Use test fixtures
- Clean up resources after tests

## Documentation

### Code Comments

- Add comments for exported functions and types
- Use GoDoc format
- Explain complex logic

### README Updates

Update README.md for:
- New features
- Changed behavior
- New configuration options
- New CLI commands

## Questions?

Feel free to:
- Open an issue for questions
- Join discussions
- Ask in pull requests

## Code of Conduct

Be respectful and inclusive. We're all here to learn and improve.

## License

By contributing, you agree that your contributions will be licensed under the same license as the project.
