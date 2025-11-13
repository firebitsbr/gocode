# Docker Testing Guide

Este guia explica como rodar testes do gocode usando Docker, tanto localmente quanto remotamente via VS Code.

## 🚀 Quick Start

### 1. Build e Start dos Containers

```bash
# Build das imagens
docker-compose build

# Iniciar serviços
docker-compose up -d

# Verificar status
docker-compose ps
```

### 2. Pull do Modelo Ollama

```bash
# Baixar modelo para testes locais
docker exec gocode-ollama ollama pull llama3.2

# Verificar modelos instalados
docker exec gocode-ollama ollama list
```

### 3. Rodar Testes

```bash
# Rodar todos os testes
docker-compose --profile test up test

# Ou executar manualmente
docker-compose exec gocode-dev go test -v ./...

# Com coverage
docker-compose exec gocode-dev go test -v -race -coverprofile=coverage.out ./...

# Gerar HTML de coverage
docker-compose exec gocode-dev go tool cover -html=coverage.out -o coverage.html
```

## 🔧 Desenvolvimento com VS Code

### Setup Inicial

1. **Instalar Extensões Recomendadas**

   - Go (golang.go)
   - Docker (ms-azuretools.vscode-docker)
   - Remote - Containers (ms-vscode-remote.remote-containers)

2. **Iniciar Containers**

   ```bash
   docker-compose up -d gocode-dev ollama
   ```

3. **Attach ao Container**
   - VS Code: `F1` → `Dev Containers: Attach to Running Container...`
   - Selecionar `gocode-dev`

### Debug Remoto

#### Opção 1: Via VS Code Launch Configuration

```json
// .vscode/launch.json já configurado
{
  "name": "Attach to Docker",
  "type": "go",
  "request": "attach",
  "mode": "remote",
  "remotePath": "/workspace",
  "port": 2345,
  "host": "localhost"
}
```

**Uso:**

```bash
# Iniciar container com debugger
docker-compose up -d gocode-dev

# No VS Code: F5 → "Attach to Docker"
```

#### Opção 2: Debug de Testes

```bash
# Iniciar container dev
docker-compose up -d gocode-dev

# No VS Code:
# 1. Abrir arquivo de teste
# 2. Colocar breakpoint
# 3. F5 → "Debug Current Test"
```

### Tasks do VS Code

Configuradas em `.vscode/tasks.json`:

- **`Ctrl+Shift+B`**: Build (default)
- **`Ctrl+Shift+T`**: Run tests
- **Tasks disponíveis:**
  - `build` - Compilar binário
  - `test` - Rodar testes
  - `test-coverage` - Testes com coverage HTML
  - `docker-build` - Build da imagem production
  - `docker-up` - Iniciar containers
  - `docker-down` - Parar containers
  - `docker-test` - Rodar testes no Docker
  - `ollama-pull-llama` - Pull modelo Ollama

## 📊 Testes Disponíveis

### 1. Unit Tests

```bash
# Provider tests
go test -v ./internal/provider/...

# Tool tests
go test -v ./internal/tool/...

# CLI tests
go test -v ./internal/cli/...

# Todos os testes
go test -v ./...
```

### 2. Integration Tests

```bash
# Com Ollama rodando
OLLAMA_HOST=http://localhost:11434 go test -v -tags=integration ./...
```

### 3. Benchmarks

```bash
# Rodar benchmarks
go test -bench=. -benchmem ./...

# Benchmark de providers
go test -bench=BenchmarkProvider -benchmem ./internal/provider/
```

### 4. Coverage

```bash
# Gerar coverage
go test -coverprofile=coverage.out ./...

# Ver coverage no terminal
go tool cover -func=coverage.out

# Gerar HTML
go tool cover -html=coverage.out -o coverage.html
```

## 🐛 Debug Workflows

### Workflow 1: Debug Local com Docker

```bash
# 1. Iniciar container dev
docker-compose up -d gocode-dev

# 2. Entrar no container
docker exec -it gocode-dev sh

# 3. Rodar com debugger
dlv debug ./cmd/gocode -- run "test prompt"

# 4. Comandos dlv:
# break main.main  - breakpoint
# continue         - continuar
# next             - próxima linha
# print var        - ver variável
# quit             - sair
```

### Workflow 2: Debug Remoto VS Code

```bash
# 1. Iniciar container com delve
docker-compose up -d gocode-dev

# 2. Executar com delve server
docker exec gocode-dev dlv debug --headless \
  --listen=:2345 --api-version=2 \
  ./cmd/gocode -- run "test"

# 3. No VS Code: F5 → "Attach to Docker"
# 4. Colocar breakpoints
# 5. Debug normalmente
```

### Workflow 3: Debug de Testes

```bash
# 1. Container dev rodando
docker-compose up -d gocode-dev

# 2. No VS Code:
# - Abrir internal/provider/provider_test.go
# - Colocar breakpoint em TestNewProvider
# - F5 → "Debug Current Test"
# - Debugger para no breakpoint
```

## 🔍 Validação Completa

### Script de Validação

```bash
#!/bin/bash
# validate.sh

echo "🔧 Building containers..."
docker-compose build

echo "🚀 Starting services..."
docker-compose up -d

echo "⏳ Waiting for Ollama..."
sleep 10

echo "📥 Pulling Ollama model..."
docker exec gocode-ollama ollama pull llama3.2

echo "🧪 Running tests..."
docker-compose --profile test up test

echo "✅ Build validation..."
docker-compose exec gocode-dev go build -v ./cmd/gocode

echo "📊 Test coverage..."
docker-compose exec gocode-dev go test -coverprofile=coverage.out ./...
docker-compose exec gocode-dev go tool cover -func=coverage.out

echo "🔍 Linting..."
docker-compose exec gocode-dev golangci-lint run ./...

echo "🎉 All validations passed!"
```

**Executar:**

```bash
chmod +x validate.sh
./validate.sh
```

## 📁 Estrutura de Testes

```
internal/
├── provider/
│   ├── provider.go
│   ├── provider_test.go      # ✅ Factory tests
│   ├── local.go
│   ├── local_test.go          # ✅ Local provider tests
│   ├── groq.go
│   └── groq_test.go           # ✅ Groq provider tests
├── tool/
│   ├── read.go
│   ├── write.go
│   └── tool_test.go           # ✅ All tool tests
└── cli/
    ├── auth.go
    ├── models.go
    └── cli_test.go            # ✅ CLI tests
```

## 🎯 Cenários de Teste

### Cenário 1: Teste de Provider Ollama

```bash
# 1. Garantir Ollama rodando
docker-compose up -d ollama

# 2. Pull modelo
docker exec gocode-ollama ollama pull llama3.2

# 3. Testar provider
docker-compose exec gocode-dev go test -v \
  -run TestLocalProvider \
  ./internal/provider/

# Deve passar com sucesso
```

### Cenário 2: Teste de CLI

```bash
# Testar comandos CLI
docker-compose exec gocode-dev ./gocode auth list
docker-compose exec gocode-dev ./gocode models list
docker-compose exec gocode-dev ./gocode version
```

### Cenário 3: Teste de Integração Completo

```bash
# 1. Setup completo
docker-compose up -d
docker exec gocode-ollama ollama pull llama3.2

# 2. Testar com Ollama
docker-compose exec gocode-dev ./gocode run \
  -p ollama -m llama3.2 \
  "Echo 'Hello from Docker!'"

# 3. Verificar logs
docker-compose logs gocode-dev
```

## 🚨 Troubleshooting

### Problema: Testes falham com "connection refused"

**Solução:**

```bash
# Verificar se Ollama está rodando
docker-compose ps ollama

# Verificar logs
docker-compose logs ollama

# Reiniciar Ollama
docker-compose restart ollama
```

### Problema: "go: permission denied"

**Solução:**

```bash
# Ajustar permissões
docker-compose exec gocode-dev chown -R $(id -u):$(id -g) /go

# Ou rebuildar imagem
docker-compose build --no-cache gocode-dev
```

### Problema: Debug não conecta

**Solução:**

```bash
# Verificar porta do delve
docker-compose ps | grep 2345

# Testar conexão
telnet localhost 2345

# Reiniciar container dev
docker-compose restart gocode-dev
```

## 📈 CI/CD

Os testes também rodam automaticamente no GitHub Actions:

- **Push/PR**: Testes unitários + lint
- **Main branch**: Build Docker image + integration tests
- **Tags**: Release automation

Ver: `.github/workflows/ci.yml`

## 🎓 Próximos Passos

1. **Adicionar mais testes**

   - Integration tests com Ollama
   - E2E tests do TUI
   - Performance benchmarks

2. **Melhorar coverage**

   - Target: 80%+ coverage
   - Adicionar table-driven tests
   - Mock de HTTP clients

3. **Setup de staging**
   - Deploy automático para staging
   - Smoke tests
   - Load testing

---

**Documentação completa:** [README.md](../README.md)
