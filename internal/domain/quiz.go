package domain

import "sync"

// Participant represents a user in a quiz session.
type Participant struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Score int    `json:"score"`
}

// QuizState represents the current state of the quiz.
type QuizState int

const (
	StateWaiting QuizState = iota
	StateInProgress
	StateFinished
)

// Question represents a quiz question.
type Question struct {
	ID      string            `json:"id"`
	Content string            `json:"content"`
	Options map[string]string `json:"options"` // e.g. "A": "Apple", "B": "Banana"
	Answer  string            `json:"answer"`  // e.g. "A"
}

// QuizConfig holds configuration for the quiz.
type QuizConfig struct {
	JoinDuration     int `json:"join_duration"`     // Seconds
	QuestionDuration int `json:"question_duration"` // Seconds
}

// Quiz represents a quiz session.
type Quiz struct {
	ID              string
	Participants    map[string]*Participant
	State           QuizState
	Config          QuizConfig
	Questions       []Question
	CurrentQuestion int
	Mu              sync.RWMutex
}

// QuizRepository defines the interface for storing quiz data.
type QuizRepository interface {
	CreateQuiz(quiz *Quiz) error
	GetQuiz(id string) (*Quiz, error)
	// UpdateQuiz updates the state/current question of a quiz
	UpdateQuiz(quiz *Quiz) error
	SaveParticipant(quizID string, participant *Participant) error
}

// QuizUsecase defines the interface for business logic.
type QuizUsecase interface {
	CreateQuiz(config QuizConfig) (string, error)
	JoinQuiz(quizID, userName string) (*Participant, error) // Removed userID input, now output
	SubmitAnswer(quizID, userID, answer string) (int, error)
	GetLeaderboard(quizID string) ([]*Participant, error)
	GetQuiz(quizID string) (*Quiz, error) // Helper
}
