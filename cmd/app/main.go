package main

import (
	"btaskee-quiz/internal/quiz/delivery/http"
	"btaskee-quiz/internal/quiz/delivery/ws"
	"btaskee-quiz/internal/quiz/repository/memory"
	"btaskee-quiz/internal/quiz/usecase"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Init Repository
	repo := memory.NewMemoryStorage()

	// 3. Init Delivery
	// WebSocket Hub
	hub := ws.NewHub()
	go hub.Run()

	// 2. Init Usecase
	uc := usecase.NewQuizUsecase(repo, hub)

	wsHandler := &ws.Handler{
		Hub:     hub,
		Usecase: uc,
	}

	httpHandler := &http.QuizHandler{
		Usecase: uc,
		Hub:     hub,
	}

	// 4. Server Setup
	r := gin.Default()

	// Routes
	r.POST("/quiz", httpHandler.CreateQuiz)
	r.POST("/quiz/:id/join", httpHandler.JoinQuiz)
	r.GET("/ws", wsHandler.ServeWS)

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
