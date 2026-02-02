package domain

// Event types for WebSocket messages.
const (
	EventJoin         = "join"
	EventAnswer       = "answer"
	EventScoreUpdate  = "score_update"
	EventLeaderboard  = "leaderboard_update"
	EventError        = "error"
	EventQuizStart    = "quiz_start"
	EventNextQuestion = "next_question"
	EventQuizEnd      = "quiz_end"
)

// WSEvent represents a generic WebSocket message.
type WSEvent struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

// JoinPayload is the payload for joining a quiz.
type JoinPayload struct {
	QuizID   string `json:"quiz_id"`
	UserID   string `json:"user_id"`
	UserName string `json:"user_name"`
}

// AnswerPayload is the payload for submitting an answer.
type AnswerPayload struct {
	QuizID string `json:"quiz_id"`
	UserID string `json:"user_id"`
	Answer string `json:"answer"`
}

// ScoreUpdatePayload is the payload for a score update event.
type ScoreUpdatePayload struct {
	UserID string `json:"user_id"`
	Score  int    `json:"score"`
}
