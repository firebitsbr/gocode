# Quick Start Guide - gocode com OpenCode Features

## 🚀 3 Maneiras de Usar

### 1️⃣ Ultra-Rápido com Groq (Recomendado para Desenvolvimento)

```bash
# 1. Criar conta Groq (grátis)
# https://console.groq.com/

# 2. Configurar
export GROQ_API_KEY="gsk_..."

# 3. Criar config
mkdir -p ~/.gocode
cat > ~/.gocode/config.yaml << 'EOF'
llm:
  default_provider: groq
  default_model: llama-3.3-70b-versatile

providers:
  groq:
    api_key: ${GROQ_API_KEY}
    enabled: true
EOF

# 4. Usar!
./gocode run "Create a REST API in Go with Gin"

# Velocidade: ~300 tokens/s
# Custo: $0.59 per 1M tokens
# Qualidade: ⭐⭐⭐⭐
```

### 2️⃣ 100% Privado com Ollama (Recomendado para Dados Sensíveis)

```bash
# 1. Instalar Ollama
curl -fsSL https://ollama.ai/install.sh | sh

# 2. Baixar modelo
ollama pull llama3.2

# 3. Iniciar servidor
ollama serve

# 4. Configurar gocode
mkdir -p ~/.gocode
cat > ~/.gocode/config.yaml << 'EOF'
llm:
  default_provider: ollama
  default_model: llama3.2

providers:
  ollama:
    base_url: http://localhost:11434/v1
    enabled: true
EOF

# 5. Usar!
./gocode run "Analyze this code for security issues"

# Velocidade: ~50 tokens/s (local)
# Custo: $0 (grátis!)
# Privacidade: 100% (nada sai da máquina)
# Qualidade: ⭐⭐⭐
```

### 3️⃣ Melhor Qualidade com Claude (Recomendado para Tarefas Complexas)

```bash
# 1. Criar conta Anthropic
# https://console.anthropic.com/

# 2. Configurar
export ANTHROPIC_API_KEY="sk-ant-..."

# 3. Criar config
mkdir -p ~/.gocode
cat > ~/.gocode/config.yaml << 'EOF'
llm:
  default_provider: anthropic
  default_model: claude-3-5-sonnet-20241022

providers:
  anthropic:
    api_key: ${ANTHROPIC_API_KEY}
    enabled: true
EOF

# 4. Usar!
./gocode run "Refactor this entire project to use DDD architecture"

# Velocidade: ~80 tokens/s
# Custo: $3.00 per 1M tokens
# Qualidade: ⭐⭐⭐⭐⭐
```

## 🎯 Configuração Multi-Provider (Recomendado!)

Use o melhor de cada provider:

```yaml
# ~/.gocode/config.yaml
llm:
  default_provider: groq
  default_model: llama-3.3-70b-versatile

providers:
  # Ultra-rápido para iterações
  groq:
    api_key: ${GROQ_API_KEY}
    enabled: true
  
  # Melhor qualidade para tarefas complexas
  anthropic:
    api_key: ${ANTHROPIC_API_KEY}
    enabled: true
  
  # 100% privado para dados sensíveis
  ollama:
    base_url: http://localhost:11434/v1
    enabled: true
    default_model: llama3.2

agents:
  # Agente rápido (default)
  fast:
    description: "Quick iterations and simple tasks"
    model: llama-3.3-70b-versatile
    temperature: 0.5
    tools:
      read: true
      write: true
      edit: true
      bash: true
  
  # Agente de qualidade
  quality:
    description: "Complex refactoring and architecture"
    model: claude-3-5-sonnet-20241022
    temperature: 0.7
    tools:
      read: true
      write: true
      edit: true
      bash: true
  
  # Agente privado
  private:
    description: "Sensitive code analysis"
    model: llama3.2
    temperature: 0.7
    tools:
      read: true
      write: false
      bash: false
```

**Uso:**
```bash
# Rápido (Groq)
./gocode run "Add logging to this function"

# Complexo (Claude)
./gocode run -p anthropic "Refactor entire architecture"

# Privado (Ollama)
./gocode run -p ollama "Analyze API keys in code"
```

## 📊 Quando Usar Cada Provider

### Use **Groq** quando:
- ✅ Precisa de respostas **ultra-rápidas** (~2-3 segundos)
- ✅ Está desenvolvendo e iterando rapidamente
- ✅ Quer economizar (muito barato)
- ✅ Tarefas simples a médias

### Use **Anthropic (Claude)** quando:
- ✅ Precisa da **melhor qualidade** possível
- ✅ Refatoração complexa
- ✅ Arquitetura de software
- ✅ Análise profunda de código

### Use **Ollama** quando:
- ✅ Trabalha com **dados sensíveis** (credenciais, PII)
- ✅ Quer **100% privacidade** (nada vai para cloud)
- ✅ Quer economizar (completamente grátis)
- ✅ Trabalha offline

### Use **Together AI** quando:
- ✅ Quer usar **modelos open source** específicos
- ✅ Precisa de Qwen 2.5 Coder (especialista em código)
- ✅ Experimenta com DeepSeek V3

### Use **Cerebras** quando:
- ✅ Precisa de **throughput alto**
- ✅ Batch processing
- ✅ Hardware acceleration

## 🎨 Comandos Úteis

```bash
# Listar todos modelos disponíveis
./gocode models list

# Listar modelos de um provider
./gocode models list -p groq
./gocode models list -p ollama

# Ver status de autenticação
./gocode auth list

# TUI interativo
./gocode

# Modo servidor (HTTP API)
./gocode serve --port 8080

# Ajuda
./gocode --help
```

## 💡 Dicas

### Dica 1: Use Groq para Desenvolvimento Diário
```bash
# No .bashrc ou .zshrc
export GROQ_API_KEY="gsk_..."
alias code="gocode run -p groq"

# Depois, simplesmente:
code "Add error handling"
```

### Dica 2: Ollama para CI/CD
```bash
# No pipeline CI/CD, use Ollama (grátis, privado)
docker run -d -p 11434:11434 ollama/ollama
docker exec ollama ollama pull llama3.2

gocode run -p ollama "Review this PR for security issues"
```

### Dica 3: Mix Providers por Task
```bash
# Script para diferentes tarefas
function quick-code() {
  gocode run -p groq "$@"
}

function deep-refactor() {
  gocode run -p anthropic "$@"
}

function private-analysis() {
  gocode run -p ollama "$@"
}

# Uso:
quick-code "Add comments"
deep-refactor "Convert to microservices"
private-analysis "Find API keys in code"
```

## 🔥 Performance Comparison

| Provider | Speed (tokens/s) | Cost ($/1M) | Quality | Privacy |
|----------|------------------|-------------|---------|---------|
| **Groq** | ~300 | $0.59 | ⭐⭐⭐⭐ | Cloud |
| **Cerebras** | ~250 | $0.60 | ⭐⭐⭐⭐ | Cloud |
| **Anthropic** | ~80 | $3.00 | ⭐⭐⭐⭐⭐ | Cloud |
| **OpenAI** | ~60 | $2.50 | ⭐⭐⭐⭐⭐ | Cloud |
| **Together** | ~100 | $1.20 | ⭐⭐⭐⭐ | Cloud |
| **Ollama** | ~50 | $0 | ⭐⭐⭐ | **100% Local** |

## 📚 Próximos Passos

1. Ler documentação completa: [docs/PROVIDERS.md](docs/PROVIDERS.md)
2. Ver exemplo de config: [gocode.yaml.example](gocode.yaml.example)
3. Experimentar diferentes providers
4. Configurar agentes customizados
5. Integrar com seu workflow

## 🎉 Resumo

**gocode** agora suporta:
- ✅ 14+ providers (11 cloud + 3 local/custom)
- ✅ Modelos locais (Ollama, LM Studio)
- ✅ Ultra-fast inference (Groq, Cerebras)
- ✅ Best quality (Claude, GPT-4)
- ✅ 100% privacy (Ollama)
- ✅ $0 cost (Ollama)

**Escolha o provider certo para cada tarefa e maximize sua produtividade!**
