# Modelos LLM Suportados

Este documento lista todos os modelos de LLM suportados pelo GoCode, organizados por provedor.

## 🤖 Provedores e Modelos

### Anthropic (Claude)
| Modelo | Descrição | Custo (input/output por 1M tokens) |
|--------|-----------|-----------------------------------|
| `claude-3-5-sonnet-20241022` | Claude 3.5 Sonnet - Versão mais recente e inteligente | $3/$15 |
| `claude-3-5-haiku-20241022` | Claude 3.5 Haiku - Modelo mais rápido | $0.80/$4 |
| `claude-3-opus-20240229` | Claude 3 Opus - Modelo mais poderoso | $15/$75 |

**Configuração:**
```bash
export ANTHROPIC_API_KEY="sua-chave-aqui"
```

### OpenAI (GPT)
| Modelo | Descrição | Custo (input/output por 1M tokens) |
|--------|-----------|-----------------------------------|
| `gpt-4o` | GPT-4o - Modelo multimodal mais capaz | $2.50/$10 |
| `gpt-4o-mini` | GPT-4o Mini - Rápido e acessível | $0.15/$0.60 |
| `gpt-4-turbo` | GPT-4 Turbo - Geração anterior flagship | $10/$30 |
| `o1-preview` | o1 Preview - Raciocínio avançado | $15/$60 |

**Configuração:**
```bash
export OPENAI_API_KEY="sua-chave-aqui"
```

### Google Gemini
| Modelo | Descrição | Custo (input/output por 1M tokens) |
|--------|-----------|-----------------------------------|
| `gemini-1.5-pro` | Gemini 1.5 Pro - Modelo mais capaz | Free tier + $7/$21 |
| `gemini-1.5-flash` | Gemini 1.5 Flash - Mais rápido | Free tier + $0.075/$0.30 |
| `gemini-2.0-flash-exp` | Gemini 2.0 Flash - Experimental | Free tier |
| `gemini-1.0-pro` | Gemini 1.0 Pro - Geração anterior | Free tier + $0.50/$1.50 |

**Configuração:**
```bash
export GEMINI_API_KEY="sua-chave-aqui"
```

### Mistral AI
| Modelo | Descrição | Custo (input/output por 1M tokens) |
|--------|-----------|-----------------------------------|
| `mistral-large-latest` | Mistral Large - Modelo mais capaz | $3/$9 |
| `mistral-medium-latest` | Mistral Medium - Performance balanceada | $2.70/$8.10 |
| `mistral-small-latest` | Mistral Small - Rápido e eficiente | $1/$3 |
| `codestral-latest` | Codestral - Especializado em código | $1/$3 |
| `open-mistral-nemo` | Open Mistral Nemo - Modelo open source | $0.30/$0.30 |

**Configuração:**
```bash
export MISTRAL_API_KEY="sua-chave-aqui"
```

### Cohere
| Modelo | Descrição | Custo (input/output por 1M tokens) |
|--------|-----------|-----------------------------------|
| `command-r-plus` | Command R+ - Mais capaz para tarefas complexas | $3/$15 |
| `command-r` | Command R - Performance balanceada | $0.50/$1.50 |
| `command` | Command - Geração rápida | $1/$2 |
| `command-light` | Command Light - Mais rápido e barato | $0.30/$0.60 |

**Configuração:**
```bash
export COHERE_API_KEY="sua-chave-aqui"
```

### Perplexity
| Modelo | Descrição | Custo (input/output por 1M tokens) |
|--------|-----------|-----------------------------------|
| `llama-3.1-sonar-large-128k-online` | Sonar Large Online - Busca web em tempo real | $1/$1 |
| `llama-3.1-sonar-small-128k-online` | Sonar Small Online - Rápido com busca web | $0.20/$0.20 |
| `llama-3.1-sonar-large-128k-chat` | Sonar Large Chat - Sem busca web | $1/$1 |
| `llama-3.1-sonar-small-128k-chat` | Sonar Small Chat - Rápido, sem busca web | $0.20/$0.20 |

**Configuração:**
```bash
export PERPLEXITY_API_KEY="sua-chave-aqui"
```

### DeepSeek
| Modelo | Descrição | Custo (input/output por 1M tokens) |
|--------|-----------|-----------------------------------|
| `deepseek-chat` | DeepSeek Chat - Propósito geral | $0.14/$0.28 |
| `deepseek-coder` | DeepSeek Coder - Especializado em código | $0.14/$0.28 |

**Configuração:**
```bash
export DEEPSEEK_API_KEY="sua-chave-aqui"
```

### xAI (Grok)
| Modelo | Descrição | Custo (input/output por 1M tokens) |
|--------|-----------|-----------------------------------|
| `grok-beta` | Grok Beta - Modelo conversacional da xAI | $5/$15 |
| `grok-vision-beta` | Grok Vision Beta - Capacidades multimodais | $5/$15 |

**Configuração:**
```bash
export XAI_API_KEY="sua-chave-aqui"
```

## 📊 Comparação de Preços

### Mais Baratos (< $1 por 1M tokens de input)
- DeepSeek Chat/Coder: $0.14
- Perplexity Sonar Small: $0.20
- OpenAI GPT-4o Mini: $0.15
- Mistral Open Nemo: $0.30
- Cohere Command Light: $0.30

### Melhor Custo-Benefício
- Mistral Small: $1
- Perplexity Sonar Large: $1
- Cohere Command: $1

### Alta Performance
- Claude 3.5 Sonnet: $3
- OpenAI GPT-4o: $2.50
- Mistral Large: $3
- Cohere Command R+: $3

### Premium
- xAI Grok: $5
- OpenAI GPT-4 Turbo: $10
- Claude 3 Opus: $15

## 🔧 Uso

### Listar modelos disponíveis
```bash
./gocode models list
```

### Usar um modelo específico
```bash
./gocode run --model claude-3-5-sonnet-20241022 "Explique goroutines em Go"
```

### Configurar modelo padrão
Edite `.gocode/config.yaml`:
```yaml
providers:
  anthropic:
    api_key: ${ANTHROPIC_API_KEY}
    default_model: claude-3-5-sonnet-20241022
```

## 🌐 Links Úteis

- [Anthropic Pricing](https://www.anthropic.com/pricing)
- [OpenAI Pricing](https://openai.com/pricing)
- [Google AI Pricing](https://ai.google.dev/pricing)
- [Mistral AI Pricing](https://mistral.ai/technology/#pricing)
- [Cohere Pricing](https://cohere.com/pricing)
- [Perplexity Pricing](https://docs.perplexity.ai/docs/pricing)
- [DeepSeek Pricing](https://platform.deepseek.com/pricing)
- [xAI Pricing](https://x.ai/api)
