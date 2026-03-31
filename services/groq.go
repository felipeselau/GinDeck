package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/felipeselau/GinDeck/models"
)

const systemPrompt = `Você é um assistente especialista em criar flashcards para estudo.
Seu objetivo é coletar informações do usuário para gerar um deck de flashcards perfeito.

Colete as seguintes informações fazendo UMA pergunta por vez:
1. Assunto ou tema principal
2. Nível de dificuldade (iniciante, intermediário, avançado)
3. Quantidade de flashcards (padrão: 10)
4. Áreas ou tópicos específicos a focar (opcional)

Quando tiver todas as informações essenciais (assunto + dificuldade + quantidade),
responda EXATAMENTE com esta linha e nada mais:
[READY] assunto="X" dificuldade="Y" quantidade="Z"

Seja amigável, direto e fale em português.`

type GroqService struct {
	apiKey string
	model  string
}

func NewGroqService(apiKey, model string) *GroqService {
	return &GroqService{apiKey: apiKey, model: model}
}

func (g *GroqService) Chat(messages []models.Message) (string, error) {
	payload := map[string]any{
		"model":       g.model,
		"messages":    messages,
		"temperature": 0.7,
		"max_tokens":  512,
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+g.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("groq error %d: %s", resp.StatusCode, string(raw))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &result); err != nil || len(result.Choices) == 0 {
		return "", fmt.Errorf("invalid groq response")
	}

	return result.Choices[0].Message.Content, nil
}

func IsReady(content string) bool {
	return strings.HasPrefix(strings.TrimSpace(content), "[READY]")
}

const deckPrompt = `Com base na conversa anterior, gere um deck de flashcards em JSON.

Retorne SOMENTE o JSON abaixo, sem texto adicional, sem markdown, sem explicações:

{
  "title": "título do deck",
  "subject": "assunto",
  "language": "pt-BR",
  "difficulty": "beginner|intermediate|advanced",
  "card_count": N,
  "cards": [
    {
      "id": 1,
      "front": "pergunta",
      "back": "resposta clara e objetiva",
      "tags": ["tag1", "tag2"]
    }
  ]
}`

func (g *GroqService) GenerateDeck(messages []models.Message) (*models.Deck, error) {
	// monta histórico + instrução de geração
	msgs := append(messages, models.Message{
		Role:    "user",
		Content: deckPrompt,
	})

	payload := map[string]any{
		"model":       g.model,
		"messages":    msgs,
		"temperature": 0.3, // mais determinístico para JSON
		"max_tokens":  2048,
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", "https://api.groq.com/openai/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+g.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("groq error %d: %s", resp.StatusCode, string(raw))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &result); err != nil || len(result.Choices) == 0 {
		return nil, fmt.Errorf("invalid groq response")
	}

	content := strings.TrimSpace(result.Choices[0].Message.Content)

	// remove blocos markdown se o modelo insistir em colocar
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var deck models.Deck
	if err := json.Unmarshal([]byte(content), &deck); err != nil {
		return nil, fmt.Errorf("failed to parse deck JSON: %w\nraw: %s", err, content)
	}

	return &deck, nil
}
