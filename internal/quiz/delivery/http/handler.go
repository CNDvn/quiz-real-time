package http

import (
	"btaskee-quiz/internal/domain"
	"btaskee-quiz/internal/quiz/delivery/ws"
	"net/http"

	"github.com/gin-gonic/gin"
)

type QuizHandler struct {
	Usecase domain.QuizUsecase
	Hub     *ws.Hub // Inject Hub to broadcast Join Events from HTTP
}

func (h *QuizHandler) CreateQuiz(c *gin.Context) {
	var config domain.QuizConfig
	// Allow empty config (use defaults) or parse body
	if err := c.ShouldBindJSON(&config); err != nil {
		// Use defaults if parse fails or empty?
		// Checking for zero values and setting defaults.
		// Let's assume client sends basic JSON or empty.
	}

	if config.JoinDuration == 0 {
		config.JoinDuration = 60
	} // Default 60s
	if config.QuestionDuration == 0 {
		config.QuestionDuration = 20
	} // Default 20s

	id, err := h.Usecase.CreateQuiz(config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"quiz_id": id})
}

func (h *QuizHandler) JoinQuiz(c *gin.Context) {
	quizID := c.Param("id")
	var req struct {
		UserName string `json:"user_name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	participant, err := h.Usecase.JoinQuiz(quizID, req.UserName)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Broadcast Join Event HERE
	// We need to access Hub?
	// But UseCase doesn't broadcast Join automatically?
	// Wait, we removed "Broadcast" from JoinQuiz logic because it was purely state update?
	// Actually, "Join" is an event.
	// If User joins via HTTP, we should let others know.
	// So let's use the Hub injected here to broadcast.
	h.Hub.Broadcast(quizID, domain.WSEvent{
		Type: domain.EventJoin,
		Payload: domain.JoinPayload{
			QuizID:   quizID,
			UserID:   participant.ID,
			UserName: participant.Name,
		},
	})
	// Also broadcast leaderboard update
	leaderboard, _ := h.Usecase.GetLeaderboard(quizID)
	h.Hub.Broadcast(quizID, domain.WSEvent{Type: domain.EventLeaderboard, Payload: leaderboard})

	c.JSON(http.StatusOK, gin.H{"user_id": participant.ID, "user_name": participant.Name})
}
