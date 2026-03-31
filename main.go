package main

import (
	"log"
	"os"

	"github.com/felipeselau/GinDeck/handlers"
	"github.com/felipeselau/GinDeck/services"
	"github.com/felipeselau/GinDeck/session"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file, reading env vars directly")
	}

	store, err := session.NewStore(os.Getenv("REDIS_URL"))
	if err != nil {
		log.Fatalf("redis: %v", err)
	}

	groq := services.NewGroqService(
		os.Getenv("GROQ_API_KEY"),
		os.Getenv("GROQ_MODEL"),
	)

	chatHandler := handlers.NewChatHandler(store, groq)

	r := gin.Default()
	r.POST("/sessions", chatHandler.CreateSession)
	r.POST("/sessions/:id/messages", chatHandler.SendMessage)
	r.POST("/sessions/:id/generate", chatHandler.GenerateDeck)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("running on :%s", port)
	r.Run(":" + port)
}
