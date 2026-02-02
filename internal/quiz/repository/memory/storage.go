package memory

import (
	"btaskee-quiz/internal/domain"
	"errors"
	"sync"
)

type memoryStorage struct {
	quizzes map[string]*domain.Quiz
	mu      sync.RWMutex
}

// NewMemoryStorage creates a new in-memory storage.
func NewMemoryStorage() domain.QuizRepository {
	return &memoryStorage{
		quizzes: make(map[string]*domain.Quiz),
	}
}

func (s *memoryStorage) CreateQuiz(quiz *domain.Quiz) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.quizzes[quiz.ID] = quiz
	return nil
}

func (s *memoryStorage) GetQuiz(id string) (*domain.Quiz, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	quiz, ok := s.quizzes[id]
	if !ok {
		return nil, errors.New("quiz not found")
	}
	return quiz, nil
}

func (s *memoryStorage) UpdateQuiz(quiz *domain.Quiz) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Copy the quiz struct back to map
	if _, ok := s.quizzes[quiz.ID]; !ok {
		return errors.New("quiz not found")
	}
	s.quizzes[quiz.ID] = quiz
	return nil
}

func (s *memoryStorage) SaveParticipant(quizID string, participant *domain.Participant) error {
	quiz, err := s.GetQuiz(quizID)
	if err != nil {
		return err
	}

	quiz.Mu.Lock()
	defer quiz.Mu.Unlock()
	quiz.Participants[participant.ID] = participant
	return nil
}
