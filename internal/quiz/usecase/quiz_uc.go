package usecase

import (
	"btaskee-quiz/internal/domain"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

type quizUsecase struct {
	repo domain.QuizRepository
	// We might need a channel to communicate with Hub?
	// For simplicity, let's just update state and assume Hub pulls or we add a callback?
	// Actually, Usecase should be separate from Delivery.
	// The problem is Usecase needs to trigger "Broadcast".
	// We can inject a "Notifier" interface.
}

// Notifier interface to avoid circular dependency
type Notifier interface {
	Broadcast(quizID string, event domain.WSEvent)
}

type quizUsecaseWithNotifier struct {
	repo     domain.QuizRepository
	notifier Notifier
}

func NewQuizUsecase(repo domain.QuizRepository, notifier Notifier) domain.QuizUsecase {
	return &quizUsecaseWithNotifier{
		repo:     repo,
		notifier: notifier,
	}
}

// Mock Questions Pool
var mockQuestions = []domain.Question{
	{
		ID:      "1",
		Content: "What is 2+2?",
		Options: map[string]string{
			"A": "3",
			"B": "4",
			"C": "5",
			"D": "22",
		},
		Answer: "B",
	},
	{
		ID:      "2",
		Content: "Capital of Vietnam?",
		Options: map[string]string{
			"A": "Ho Chi Minh City",
			"B": "Da Nang",
			"C": "Hanoi",
			"D": "Hue",
		},
		Answer: "C",
	},
	{
		ID:      "3",
		Content: "Golang mascot?",
		Options: map[string]string{
			"A": "Gopher",
			"B": "Snake",
			"C": "Elephant",
			"D": "Penguin",
		},
		Answer: "A",
	},
}

func (uc *quizUsecaseWithNotifier) CreateQuiz(config domain.QuizConfig) (string, error) {
	id := uuid.New().String()
	quiz := &domain.Quiz{
		ID:              id,
		Participants:    make(map[string]*domain.Participant),
		State:           domain.StateWaiting,
		Config:          config,
		Questions:       mockQuestions, // In real app, select Randomly or from input
		CurrentQuestion: -1,
	}
	if err := uc.repo.CreateQuiz(quiz); err != nil {
		return "", err
	}

	// Start Quiz Lifecycle Routine
	go uc.runQuizLifecycle(id)

	return id, nil
}

func (uc *quizUsecaseWithNotifier) runQuizLifecycle(quizID string) {
	// 1. Wait for Join Duration
	quiz, err := uc.repo.GetQuiz(quizID)
	if err != nil {
		return
	}

	// Wait logic
	time.Sleep(time.Duration(quiz.Config.JoinDuration) * time.Second)

	// 2. Start Quiz
	quiz.Mu.Lock()
	quiz.State = domain.StateInProgress
	quiz.Mu.Unlock()
	uc.repo.UpdateQuiz(quiz)

	uc.notifier.Broadcast(quizID, domain.WSEvent{Type: domain.EventQuizStart, Payload: "Quiz Started!"})

	// 3. Loop Questions
	for i, q := range quiz.Questions {
		// Update Current Question Index
		quiz.Mu.Lock()
		quiz.CurrentQuestion = i
		quiz.Mu.Unlock()
		uc.repo.UpdateQuiz(quiz)

		// Broadcast Question
		uc.notifier.Broadcast(quizID, domain.WSEvent{Type: domain.EventNextQuestion, Payload: q})

		// Wait for Question Duration
		time.Sleep(time.Duration(quiz.Config.QuestionDuration) * time.Second)

		// Logic for "Default 0 points" is implicit: if they didn't answer, score doesn't change.
	}

	// 4. End Quiz
	quiz.Mu.Lock()
	quiz.State = domain.StateFinished
	quiz.Mu.Unlock()
	uc.repo.UpdateQuiz(quiz)

	uc.notifier.Broadcast(quizID, domain.WSEvent{Type: domain.EventQuizEnd, Payload: "Quiz Finished!"})
}

func (uc *quizUsecaseWithNotifier) GetQuiz(quizID string) (*domain.Quiz, error) {
	return uc.repo.GetQuiz(quizID)
}

func (uc *quizUsecaseWithNotifier) JoinQuiz(quizID, userName string) (*domain.Participant, error) {
	quiz, err := uc.repo.GetQuiz(quizID)
	if err != nil {
		return nil, err
	}

	quiz.Mu.Lock()
	defer quiz.Mu.Unlock()

	if quiz.State != domain.StateWaiting {
		return nil, errors.New("quiz has already started or finished")
	}

	// Uniqueness Check
	for _, p := range quiz.Participants {
		if strings.EqualFold(p.Name, userName) {
			return nil, errors.New("username already taken")
		}
	}

	// Generate UserID
	userID := uuid.New().String()

	participant := &domain.Participant{
		ID:    userID,
		Name:  userName,
		Score: 0,
	}
	quiz.Participants[userID] = participant

	return participant, nil
}

func (uc *quizUsecaseWithNotifier) SubmitAnswer(quizID, userID, answer string) (int, error) {
	quiz, err := uc.repo.GetQuiz(quizID)
	if err != nil {
		return 0, err
	}

	quiz.Mu.Lock()
	defer quiz.Mu.Unlock()

	if quiz.State != domain.StateInProgress {
		return 0, errors.New("quiz is not in progress")
	}

	participant, exists := quiz.Participants[userID]
	if !exists {
		return 0, errors.New("user not found")
	}

	// Check if already answered current question? (Optional enhancement)
	// Simple scoring: check against current question
	if quiz.CurrentQuestion < 0 || quiz.CurrentQuestion >= len(quiz.Questions) {
		return 0, nil
	}

	currentQ := quiz.Questions[quiz.CurrentQuestion]

	points := 0
	if strings.EqualFold(answer, currentQ.Answer) {
		points = 10
	}

	participant.Score += points
	return participant.Score, nil
}

func (uc *quizUsecaseWithNotifier) GetLeaderboard(quizID string) ([]*domain.Participant, error) {
	quiz, err := uc.repo.GetQuiz(quizID)
	if err != nil {
		return nil, err
	}

	quiz.Mu.RLock()
	defer quiz.Mu.RUnlock()

	participants := make([]*domain.Participant, 0, len(quiz.Participants))
	for _, p := range quiz.Participants {
		participants = append(participants, p)
	}

	// Sort by score descending
	sort.Slice(participants, func(i, j int) bool {
		return participants[i].Score > participants[j].Score
	})

	return participants, nil
}
