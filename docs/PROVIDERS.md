# OpenCode-style Configuration for gocode

## Example gocode.yaml with custom providers

```yaml
llm:
  default_provider: anthropic
  default_model: claude-3-5-sonnet-20241022

providers:
  # Built-in providers
  anthropic:
    api_key: ${ANTHROPIC_API_KEY}
    enabled: true
  
  openai:
    api_key: ${OPENAI_API_KEY}
    enabled: true
  
  gemini:
    api_key: ${GOOGLE_API_KEY}
    enabled: true
  
  # New providers
  groq:
    api_key: ${GROQ_API_KEY}
    enabled: true
    default_model: llama-3.3-70b-versatile
  
  together:
    api_key: ${TOGETHER_API_KEY}
    enabled: true
    default_model: meta-llama/Meta-Llama-3.1-405B-Instruct-Turbo
  
  cerebras:
    api_key: ${CEREBRAS_API_KEY}
    enabled: true
    default_model: llama-3.3-70b
  
  # Local models - Ollama
  ollama:
    base_url: http://localhost:11434/v1
    enabled: true
    default_model: llama3.2
  
  # Local models - LM Studio
  lmstudio:
    base_url: http://localhost:1234/v1
    enabled: true
    default_model: local-model
  
  # Custom OpenAI-compatible endpoint
  custom-local:
    base_url: http://192.168.1.100:8000/v1
    api_key: your-api-key
    enabled: false
    default_model: custom-model

agents:
  coder:
    description: "Code generation and refactoring"
    mode: primary
    model: claude-3-5-sonnet-20241022
    temperature: 0.7
    tools:
      read: true
      write: true
      edit: true
      bash: true
      list: true
      grep: true
      glob: true

permissions:
  edit: ask
  webfetch: allow
  doom_loop: ask
  external_directory: ask
  bash:
    "git *": allow
    "npm *": allow
    "go *": allow
    "*": ask
```

## Provider Setup Instructions

### Groq
1. Sign up at https://console.groq.com/
2. Create API key
3. Set `GROQ_API_KEY` environment variable
4. Models: llama-3.3-70b-versatile, llama-3.1-8b-instant

### Together AI
1. Sign up at https://api.together.ai/
2. Create API key
3. Set `TOGETHER_API_KEY` environment variable
4. Models: Meta-Llama-3.1-405B, Qwen2.5-Coder-32B, DeepSeek-V3

### Cerebras
1. Sign up at https://inference.cerebras.ai/
2. Create API key
3. Set `CEREBRAS_API_KEY` environment variable
4. Models: llama-3.3-70b, llama-3.1-8b

### Ollama (Local)
1. Install Ollama: https://ollama.ai/
2. Pull models: `ollama pull llama3.2`
3. Run: `ollama serve` (default: http://localhost:11434)
4. No API key required

### LM Studio (Local)
1. Download LM Studio: https://lmstudio.ai/
2. Load any GGUF model
3. Start local server (default: http://localhost:1234)
4. No API key required

## Using Custom Providers

To add any OpenAI-compatible API:

```yaml
providers:
  my-custom-provider:
    base_url: https://api.myprovider.com/v1
    api_key: ${MY_PROVIDER_API_KEY}
    enabled: true
    default_model: my-model-name
```

Then use it:
```bash
./gocode run -p my-custom-provider -m my-model-name "your prompt"
```

## Models List Command

View all available models:
```bash
./gocode models list
./gocode models list -p groq
./gocode models list -p ollama
```

## Authentication

Store credentials in `~/.gocode/auth.json`:
```json
{
  "providers": {
    "groq": {
      "api_key": "gsk_..."
    },
    "together": {
      "api_key": "..."
    },
    "ollama": {
      "base_url": "http://localhost:11434/v1"
    }
  }
}
```

Or use environment variables:
```bash
export GROQ_API_KEY="gsk_..."
export TOGETHER_API_KEY="..."
export CEREBRAS_API_KEY="..."
```

## Benefits over OpenCode

1. **Written in Go** - Single binary, no Node.js dependencies
2. **Multiple model providers** - 11+ providers including local models
3. **Flexible configuration** - YAML config + env vars + auth.json
4. **Extensible tools** - Custom tools in Go
5. **Lightweight** - Fast startup, low memory usage
