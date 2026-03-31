package models

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Session struct {
	ID       string    `json:"session_id"`
	Messages []Message `json:"messages"`
	State    string    `json:"state"` // gathering | ready | done
}

type ChatRequest struct {
	Content string `json:"content" binding:"required"`
}

type ChatResponse struct {
	SessionID string  `json:"session_id"`
	Message   Message `json:"message"`
	State     string  `json:"state"`
}

type Flashcard struct {
	ID    int      `json:"id"`
	Front string   `json:"front"`
	Back  string   `json:"back"`
	Tags  []string `json:"tags"`
}

type Deck struct {
	DeckID    string      `json:"deck_id"`
	SessionID string      `json:"session_id"`
	Title     string      `json:"title"`
	Subject   string      `json:"subject"`
	Language  string      `json:"language"`
	CardCount int         `json:"card_count"`
	Cards     []Flashcard `json:"cards"`
}
