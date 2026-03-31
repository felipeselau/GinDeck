# 🎴 GinDeck

> Microserviço inteligente para geração de decks de flashcards usando IA conversacional

[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Gin Framework](https://img.shields.io/badge/Gin-v1.12-00ADD8?style=flat)](https://gin-gonic.com/)
[![Groq API](https://img.shields.io/badge/Groq-API-orange)](https://groq.com/)

## 📖 Sobre o Projeto

**GinDeck** é um microserviço RESTful construído em Go que utiliza IA (Groq API) para criar decks de flashcards personalizados através de conversação natural. O sistema coleta informações do usuário de forma interativa e gera flashcards otimizados para estudo.

### ✨ Características Principais

- 🤖 **IA Conversacional**: Coleta requisitos através de diálogo natural
- 📚 **Geração Inteligente**: Cria flashcards contextualizados e educacionais
- 🔄 **Máquina de Estados**: Controle de fluxo robusto (gathering → ready → done)
- 💾 **Sessões Persistentes**: Gerenciamento via Redis com TTL de 2 horas
- ⚡ **Alta Performance**: Framework Gin + Groq API ultra-rápida
- 🔐 **Seguro**: Separação de secrets via variáveis de ambiente

## 🏗️ Arquitetura

### Stack Tecnológico

| Tecnologia | Versão | Uso |
|------------|--------|-----|
| Go | 1.26+ | Linguagem principal |
| Gin | 1.12.0 | Framework HTTP |
| Redis | Latest | Armazenamento de sessões |
| Groq API | - | LLM (Llama 3.1 8B) |
| UUID | 1.6.0 | Geração de IDs únicos |

### Fluxo de Funcionamento

```mermaid
sequenceDiagram
    participant U as Usuário
    participant API as GinDeck API
    participant AI as Groq AI
    participant R as Redis

    U->>API: POST /sessions
    API->>AI: Inicia conversa
    AI-->>API: "Sobre qual assunto?"
    API->>R: Salva sessão (state: gathering)
    API-->>U: session_id + primeira mensagem

    U->>API: POST /sessions/:id/messages {"Biologia"}
    API->>R: Busca sessão
    API->>AI: Envia mensagem
    AI-->>API: "Qual dificuldade?"
    API->>R: Atualiza sessão
    API-->>U: Resposta da IA

    U->>API: POST /sessions/:id/messages {"Intermediário"}
    API->>AI: Envia mensagem
    AI-->>API: "[READY] assunto=..."
    API->>R: Atualiza (state: ready)
    API-->>U: state: ready

    U->>API: POST /sessions/:id/generate
    API->>R: Busca sessão
    API->>AI: Gera deck JSON
    AI-->>API: Deck estruturado
    API->>R: Atualiza (state: done)
    API-->>U: Deck completo
```

### Máquina de Estados

```
┌───────────┐    chat     ┌───────┐    chat     ┌───────┐
│ gathering │ ─────────> │ ready │ ─────────> │ done  │
└───────────┘             └───────┘  generate   └───────┘
     ↓                        ↓                      ↓
  Coletando              Pronto para            Deck
  informações            gerar deck            gerado
```

## 📋 Pré-requisitos

- [Go](https://go.dev/dl/) 1.26 ou superior
- [Redis](https://redis.io/download) (local ou remoto)
- [Groq API Key](https://console.groq.com/) (gratuita)
- Git (para clonar o repositório)

## ⚙️ Variáveis de Ambiente

Crie um arquivo `.env` na raiz do projeto:

| Variável | Descrição | Exemplo | Obrigatório |
|----------|-----------|---------|-------------|
| `GROQ_API_KEY` | Chave de API do Groq | `gsk_...` | ✅ Sim |
| `GROQ_MODEL` | Modelo Groq a usar | `llama-3.1-8b-instant` | ✅ Sim |
| `REDIS_URL` | URL de conexão Redis | `redis://localhost:6379` | ✅ Sim |
| `PORT` | Porta do servidor | `8080` | ❌ Não (default: 8080) |

**Exemplo `.env`:**
```env
GROQ_API_KEY=gsk_your_api_key_here
GROQ_MODEL=llama-3.1-8b-instant
REDIS_URL=redis://localhost:6379
PORT=8080
```

⚠️ **Nunca commite o arquivo `.env`** - ele está no `.gitignore`

## 🚀 Instalação

### 1. Clone o repositório
```bash
git clone https://github.com/felipeselau/GinDeck.git
cd GinDeck
```

### 2. Instale as dependências
```bash
go mod download
```

### 3. Configure as variáveis de ambiente
```bash
# Copie o exemplo (se houver) ou crie um novo .env
cp .env.example .env  # Se houver
# Edite .env com suas credenciais
```

### 4. Inicie o Redis
```bash
# Via Docker (recomendado)
docker run -d -p 6379:6379 redis:latest

# Ou localmente (macOS)
brew install redis
redis-server

# Ou localmente (Linux)
sudo apt-get install redis-server
redis-server
```

### 5. Execute o projeto
```bash
go run main.go
```

O servidor estará rodando em `http://localhost:8080`

## 📚 Documentação da API

### Base URL
```
http://localhost:8080
```

---

### 1️⃣ Criar Sessão

Inicia uma nova sessão de chat com a IA.

**Endpoint:** `POST /sessions`

**Request:**
```bash
curl -X POST http://localhost:8080/sessions
```

**Response:** `201 Created`
```json
{
  "session_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "message": {
    "role": "assistant",
    "content": "Olá! Vou te ajudar a criar flashcards personalizados. Sobre qual assunto você gostaria de estudar?"
  },
  "state": "gathering"
}
```

---

### 2️⃣ Enviar Mensagem

Envia uma mensagem na sessão ativa.

**Endpoint:** `POST /sessions/:id/messages`

**Request:**
```bash
curl -X POST http://localhost:8080/sessions/a1b2c3d4-e5f6-7890-abcd-ef1234567890/messages \
  -H "Content-Type: application/json" \
  -d '{
    "content": "Quero estudar Biologia Celular"
  }'
```

**Response:** `200 OK`
```json
{
  "session_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "message": {
    "role": "assistant",
    "content": "Ótimo! Qual o seu nível de conhecimento: iniciante, intermediário ou avançado?"
  },
  "state": "gathering"
}
```

**Após coletar todas as informações:**
```json
{
  "session_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "message": {
    "role": "assistant",
    "content": "[READY] assunto=\"Biologia Celular\" dificuldade=\"intermediário\" quantidade=\"10\""
  },
  "state": "ready"
}
```

---

### 3️⃣ Gerar Deck

Gera o deck de flashcards com base na conversa.

**Endpoint:** `POST /sessions/:id/generate`

**Request:**
```bash
curl -X POST http://localhost:8080/sessions/a1b2c3d4-e5f6-7890-abcd-ef1234567890/generate
```

**Response:** `200 OK`
```json
{
  "deck_id": "deck-uuid-here",
  "session_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "title": "Biologia Celular - Intermediário",
  "subject": "Biologia Celular",
  "language": "pt-BR",
  "card_count": 10,
  "cards": [
    {
      "id": 1,
      "front": "O que é a mitocôndria?",
      "back": "Organela responsável pela produção de energia (ATP) através da respiração celular. É conhecida como a 'usina de energia' da célula.",
      "tags": ["mitocôndria", "energia", "organelas"]
    },
    {
      "id": 2,
      "front": "Qual é a função do retículo endoplasmático rugoso?",
      "back": "Síntese de proteínas devido à presença de ribossomos aderidos à sua superfície.",
      "tags": ["retículo", "proteínas", "organelas"]
    },
    {
      "id": 3,
      "front": "O que é apoptose?",
      "back": "Morte celular programada, um processo controlado de autodestruição celular importante para o desenvolvimento e homeostase.",
      "tags": ["apoptose", "morte celular"]
    }
  ]
}
```

**Erro se não estiver pronto:**
```json
{
  "error": "session not ready yet, keep sending messages",
  "state": "gathering"
}
```

---

## 💡 Exemplo de Uso Completo

### Fluxo End-to-End

```bash
# 1. Criar sessão
SESSION_ID=$(curl -s -X POST http://localhost:8080/sessions | jq -r '.session_id')
echo "Session ID: $SESSION_ID"

# 2. Informar assunto
curl -X POST http://localhost:8080/sessions/$SESSION_ID/messages \
  -H "Content-Type: application/json" \
  -d '{"content": "Física Quântica"}'

# 3. Informar dificuldade
curl -X POST http://localhost:8080/sessions/$SESSION_ID/messages \
  -H "Content-Type: application/json" \
  -d '{"content": "Avançado"}'

# 4. Informar quantidade
curl -X POST http://localhost:8080/sessions/$SESSION_ID/messages \
  -H "Content-Type: application/json" \
  -d '{"content": "15 cards"}'

# 5. Gerar deck
curl -X POST http://localhost:8080/sessions/$SESSION_ID/generate | jq '.'
```

### Exemplo com Python

```python
import requests

BASE_URL = "http://localhost:8080"

# 1. Criar sessão
response = requests.post(f"{BASE_URL}/sessions")
session_id = response.json()["session_id"]
print(f"Session ID: {session_id}")

# 2. Conversa
messages = ["História do Brasil", "Intermediário", "20"]
for msg in messages:
    response = requests.post(
        f"{BASE_URL}/sessions/{session_id}/messages",
        json={"content": msg}
    )
    print(response.json()["message"]["content"])
    
# 3. Gerar deck
response = requests.post(f"{BASE_URL}/sessions/{session_id}/generate")
deck = response.json()
print(f"Deck gerado: {deck['title']}")
print(f"Total de cards: {deck['card_count']}")
```

---

## 📁 Estrutura do Projeto

```
GinDeck/
├── main.go              # Entry point - configura servidor Gin
├── go.mod               # Dependências Go
├── go.sum               # Lock file de dependências
├── .env                 # Variáveis de ambiente (NÃO versionar)
├── .gitignore           # Arquivos ignorados pelo Git
├── LICENSE              # MIT License
├── README.md            # Este arquivo
│
├── handlers/            # Camada HTTP
│   └── chat.go          # Handlers de sessão e mensagens
│
├── models/              # Estruturas de dados
│   └── types.go         # Session, Message, Flashcard, Deck
│
├── services/            # Lógica de negócio
│   └── groq.go          # Integração com Groq API
│
└── session/             # Gerenciamento de estado
    └── store.go         # Persistência Redis de sessões
```

### Descrição dos Pacotes

| Pacote | Responsabilidade |
|--------|------------------|
| `handlers` | Processa requisições HTTP, valida input, retorna responses |
| `models` | Define estruturas de dados compartilhadas (Session, Message, Deck, Flashcard) |
| `services` | Integração com APIs externas (Groq) e lógica de geração de IA |
| `session` | Gerencia persistência e recuperação de sessões no Redis (TTL: 2h) |

---

## 🧪 Testando a API

### Verificar Status do Servidor
```bash
# Testar se servidor está rodando
curl -I http://localhost:8080/sessions

# Deve retornar 405 Method Not Allowed (esperado para GET)
```

### Teste Manual Completo
```bash
# 1. Criar sessão
curl -X POST http://localhost:8080/sessions | jq '.'

# 2. Copiar session_id da resposta e usar nos próximos comandos
SESSION_ID="cole-o-id-aqui"

# 3. Enviar mensagens
curl -X POST http://localhost:8080/sessions/$SESSION_ID/messages \
  -H "Content-Type: application/json" \
  -d '{"content": "Programação em Go"}' | jq '.'

curl -X POST http://localhost:8080/sessions/$SESSION_ID/messages \
  -H "Content-Type: application/json" \
  -d '{"content": "iniciante"}' | jq '.'

curl -X POST http://localhost:8080/sessions/$SESSION_ID/messages \
  -H "Content-Type: application/json" \
  -d '{"content": "5 cards"}' | jq '.'

# 4. Gerar deck
curl -X POST http://localhost:8080/sessions/$SESSION_ID/generate | jq '.'
```

### Verificar Logs
O servidor loga automaticamente:
- Inicialização na porta configurada
- Erros de conexão Redis
- Erros de API Groq
- Requisições recebidas (via Gin logger)

```bash
# Exemplo de logs esperados
# 2026/03/31 19:54:00 no .env file, reading env vars directly
# 2026/03/31 19:54:00 running on :8080
# [GIN] 2026/03/31 - 19:54:15 | 201 | 1.234567ms | 127.0.0.1 | POST "/sessions"
```

---

## 🔐 Segurança

### Implementado
- ✅ Secrets em variáveis de ambiente (`.env` não versionado)
- ✅ Sessões com TTL de 2 horas no Redis (auto-expiração)
- ✅ Validação de input via Gin binding
- ✅ Tratamento de erros sem expor internals

### TODO / Melhorias Futuras
- ⚠️ **Rate Limiting**: Limitar requisições por IP/usuário
- ⚠️ **Autenticação**: API keys ou JWT para autenticar clientes
- ⚠️ **CORS**: Configurar políticas de CORS para ambientes de produção
- ⚠️ **HTTPS**: Forçar TLS em produção
- ⚠️ **Input Sanitization**: Validação adicional de conteúdo malicioso

---

## 🚧 Roadmap

### Features Planejadas
- [ ] **Testes Automatizados**
  - [ ] Testes unitários (handlers, services, session)
  - [ ] Testes de integração (API completa)
  - [ ] Mocks para Groq API
  
- [ ] **DevOps & Deployment**
  - [ ] Dockerfile e Docker Compose
  - [ ] CI/CD com GitHub Actions
  - [ ] Deploy no Fly.io / Railway / Render
  
- [ ] **Features de Produto**
  - [ ] Suporte a múltiplos idiomas (EN, ES, FR)
  - [ ] Exportação de decks (Anki `.apkg`, CSV, JSON)
  - [ ] API de histórico de decks gerados por sessão
  - [ ] WebSocket para chat em tempo real
  - [ ] Revisão espaçada (Spaced Repetition Algorithm)
  
- [ ] **UX & Qualidade**
  - [ ] Documentação OpenAPI/Swagger
  - [ ] Rate limiting e autenticação
  - [ ] Retry automático para falhas da Groq API
  - [ ] Métricas e observabilidade (Prometheus, Grafana)

---

## 🤝 Contribuindo

Contribuições são bem-vindas! Para contribuir:

### Processo

1. **Fork** este repositório
2. Crie uma **branch** para sua feature (`git checkout -b feature/MinhaFeature`)
3. **Commit** suas mudanças (`git commit -m 'feat: adiciona MinhaFeature'`)
4. **Push** para a branch (`git push origin feature/MinhaFeature`)
5. Abra um **Pull Request**

### Diretrizes

- **Código**: Siga as convenções de código Go (use `gofmt` e `golint`)
- **Testes**: Adicione testes para novas funcionalidades
- **Commits**: Use [Conventional Commits](https://www.conventionalcommits.org/)
  - `feat:` para novas features
  - `fix:` para correções de bugs
  - `docs:` para documentação
  - `refactor:` para refatorações
  - `test:` para testes
- **Documentação**: Atualize o README quando necessário
- **Issues**: Antes de criar um PR, abra uma Issue para discutir grandes mudanças

### Rodando Localmente para Desenvolvimento

```bash
# 1. Clone seu fork
git clone https://github.com/SEU-USUARIO/GinDeck.git
cd GinDeck

# 2. Instale dependências
go mod download

# 3. Configure .env
cp .env.example .env  # Edite com suas keys

# 4. Rode Redis
docker run -d -p 6379:6379 redis:latest

# 5. Rode em modo desenvolvimento
go run main.go

# 6. Rode testes (quando implementados)
go test ./... -v

# 7. Formatar código
gofmt -w .
```

---

## 📄 Licença

Este projeto está licenciado sob a **MIT License** - veja o arquivo [LICENSE](LICENSE) para detalhes.

```
MIT License

Copyright (c) 2026 Felipe Selau

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software... (veja LICENSE para texto completo)
```

A licença MIT permite:
- ✅ Uso comercial
- ✅ Modificação
- ✅ Distribuição
- ✅ Uso privado

Requer apenas:
- 📄 Incluir copyright e licença em cópias

---

## 👤 Autor

**Felipe Selau**

- GitHub: [@felipeselau](https://github.com/felipeselau)
- Projeto: [GinDeck](https://github.com/felipeselau/GinDeck)

---

## 🙏 Agradecimentos

- [**Groq**](https://groq.com/) - API de LLM ultra-rápida com Llama 3.1
- [**Gin**](https://gin-gonic.com/) - Framework web minimalista e performático
- [**Redis**](https://redis.io/) - Armazenamento em memória de alta velocidade
- [**Go Community**](https://go.dev/) - Linguagem e ecossistema fantástico

---

## 📞 Suporte

Se encontrar problemas ou tiver dúvidas:

1. **Verifique a documentação** acima
2. **Pesquise** nas [Issues existentes](https://github.com/felipeselau/GinDeck/issues)
3. **Abra uma nova Issue** com:
   - Descrição clara do problema
   - Steps para reproduzir
   - Logs relevantes
   - Versões (Go, Redis, SO)
   - Mensagem de erro completa

### Problemas Comuns

**❌ Erro: "redis connection failed"**
```
Solução: Verifique se Redis está rodando em redis://localhost:6379
Comando: redis-cli ping (deve retornar PONG)
```

**❌ Erro: "groq error 401"**
```
Solução: Verifique se GROQ_API_KEY está configurada corretamente no .env
```

**❌ Erro: "session not found"**
```
Solução: Sessões expiram após 2 horas. Crie uma nova sessão.
```

**❌ Erro: "go: module not found"**
```
Solução: Execute go mod download para baixar dependências
```

---

## 📊 Status do Projeto

🚀 **Em desenvolvimento ativo** - v0.1.0 (MVP)

- ✅ Core funcional (3 endpoints REST)
- ✅ Integração Groq API funcionando
- ✅ Sessões Redis com TTL
- ✅ Máquina de estados implementada
- ⏳ Testes automatizados (TODO)
- ⏳ CI/CD (TODO)
- ⏳ Deployment (TODO)

---

**Feito com ❤️ e Go**

```
     ____  _       ____             _    
    / ___||_|_ __ |  _ \  ___  ___| | __
   | |  _ | | '_ \| | | |/ _ \/ __| |/ /
   | |_| || | | | | |_| |  __/ (__|   < 
    \____||_|_| |_|____/ \___|\___|_|\_\
    
    🎴 Flashcards Inteligentes com IA
```
