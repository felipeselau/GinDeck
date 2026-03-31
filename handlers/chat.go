package handlers

import (
	"net/http"
	"strings"

	"github.com/felipeselau/GinDeck/models"
	"github.com/felipeselau/GinDeck/services"
	"github.com/felipeselau/GinDeck/session"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ChatHandler struct {
	store *session.Store
	groq  *services.GroqService
}

func NewChatHandler(store *session.Store, groq *services.GroqService) *ChatHandler {
	return &ChatHandler{store: store, groq: groq}
}

// POST /sessions
func (h *ChatHandler) CreateSession(c *gin.Context) {
	sess := &models.Session{
		ID:    uuid.NewString(),
		State: "gathering",
		Messages: []models.Message{
			{
				Role:    "system",
				Content: "Você é um assistente especialista em criar flashcards para estudo. Colete assunto, dificuldade e quantidade fazendo UMA pergunta por vez. Quando tiver tudo, responda com [READY] assunto=\"X\" dificuldade=\"Y\" quantidade=\"Z\"",
			},
		},
	}

	// Primeira mensagem do bot
	firstMsg := models.Message{Role: "user", Content: "olá"}
	sess.Messages = append(sess.Messages, firstMsg)

	reply, err := h.groq.Chat(sess.Messages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	botMsg := models.Message{Role: "assistant", Content: reply}
	sess.Messages = append(sess.Messages, botMsg)

	if err := h.store.Save(sess); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save session"})
		return
	}

	c.JSON(http.StatusCreated, models.ChatResponse{
		SessionID: sess.ID,
		Message:   botMsg,
		State:     sess.State,
	})
}

// POST /sessions/:id/messages
func (h *ChatHandler) SendMessage(c *gin.Context) {
	id := c.Param("id")

	sess, err := h.store.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	var req models.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "content is required"})
		return
	}

	sess.Messages = append(sess.Messages, models.Message{
		Role:    "user",
		Content: req.Content,
	})

	reply, err := h.groq.Chat(sess.Messages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	botMsg := models.Message{Role: "assistant", Content: reply}
	sess.Messages = append(sess.Messages, botMsg)

	if services.IsReady(strings.TrimSpace(reply)) {
		sess.State = "ready"
	}

	if err := h.store.Save(sess); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save session"})
		return
	}

	c.JSON(http.StatusOK, models.ChatResponse{
		SessionID: sess.ID,
		Message:   botMsg,
		State:     sess.State,
	})
}

// POST /sessions/:id/generate
func (h *ChatHandler) GenerateDeck(c *gin.Context) {
	id := c.Param("id")

	sess, err := h.store.Get(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}

	if sess.State != "ready" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "session not ready yet, keep sending messages",
			"state": sess.State,
		})
		return
	}

	deck, err := h.groq.GenerateDeck(sess.Messages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	deck.DeckID = uuid.NewString()
	deck.SessionID = sess.ID

	sess.State = "done"
	h.store.Save(sess)

	c.JSON(http.StatusOK, deck)
}
