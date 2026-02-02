package usecase_test

import (
	"btaskee-quiz/internal/domain"
	"btaskee-quiz/internal/quiz/repository/memory"
	"btaskee-quiz/internal/quiz/usecase"
	"testing"
	"time"
)

type MockNotifier struct{}

func (m *MockNotifier) Broadcast(quizID string, event domain.WSEvent) {}

func TestQuizFlow(t *testing.T) {
	// Setup
	repo := memory.NewMemoryStorage()
	uc := usecase.NewQuizUsecase(repo, &MockNotifier{})

	// 1. Create Quiz
	quizID, err := uc.CreateQuiz(domain.QuizConfig{JoinDuration: 1, QuestionDuration: 1})
	if err != nil {
		t.Fatalf("Failed to create quiz: %v", err)
	}
	if quizID == "" {
		t.Fatal("QuizID is empty")
	}

	// 2. Join Quiz
	participant, err := uc.JoinQuiz(quizID, "Test User")
	if err != nil {
		t.Fatalf("Failed to join quiz: %v", err)
	}
	userID := participant.ID

	// Wait for quiz to start (JoinDuration = 1s)
	time.Sleep(1500 * time.Millisecond)

	// 3. Submit Answer
	// Mock logic: Correct answer for Q1 ("What is 2+2?") is Option "B" ("4")
	score, err := uc.SubmitAnswer(quizID, userID, "B")
	if err != nil {
		t.Fatalf("Failed to submit answer: %v", err)
	}
	if score != 10 {
		t.Errorf("Expected score 10, got %d", score)
	}

	// 4. Leaderboard
	leaderboard, err := uc.GetLeaderboard(quizID)
	if err != nil {
		t.Fatalf("Failed to get leaderboard: %v", err)
	}
	if len(leaderboard) != 1 {
		t.Errorf("Expected 1 participant, got %d", len(leaderboard))
	}
	if leaderboard[0].Score != 10 {
		t.Errorf("Expected top score 10, got %d", leaderboard[0].Score)
	}
}
