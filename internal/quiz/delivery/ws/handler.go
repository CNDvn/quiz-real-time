package ws

import (
	"btaskee-quiz/internal/domain"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all for demo
	},
}

// Handler handles WebSocket requests.
type Handler struct {
	Hub     *Hub
	Usecase domain.QuizUsecase
}

func (c *Client) readPump(h *Handler) {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error { c.conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })
	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		var event domain.WSEvent
		if err := json.Unmarshal(message, &event); err != nil {
			log.Printf("error unmarshalling event: %v", err)
			continue
		}

		h.handleEvent(c, &event)
	}
}

func (h *Handler) handleEvent(client *Client, event *domain.WSEvent) {
	switch event.Type {
	case domain.EventAnswer:
		// Need to parse payload explicitly since it's interface{}
		// In a real app, strict typing/validation needed here.
		// Re-marshal to struct for simplicity or map access.
		payloadBytes, _ := json.Marshal(event.Payload)
		var answerPayload domain.AnswerPayload
		json.Unmarshal(payloadBytes, &answerPayload)

		newScore, err := h.Usecase.SubmitAnswer(client.quizID, client.userID, answerPayload.Answer)
		if err != nil {
			return
		}

		// Broadcast Score Update
		h.Hub.broadcast <- &BroadcastMessage{
			QuizID: client.quizID,
			Message: domain.WSEvent{
				Type: domain.EventScoreUpdate,
				Payload: domain.ScoreUpdatePayload{
					UserID: client.userID,
					Score:  newScore,
				},
			},
		}

		// Broadcast Leaderboard
		leaderboard, _ := h.Usecase.GetLeaderboard(client.quizID)
		h.Hub.broadcast <- &BroadcastMessage{
			QuizID: client.quizID,
			Message: domain.WSEvent{
				Type:    domain.EventLeaderboard,
				Payload: leaderboard,
			},
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// ServeWS handles websocket requests from the peer.
func (h *Handler) ServeWS(c *gin.Context) {
	quizID := c.Query("quizID")
	userID := c.Query("userID")

	if quizID == "" || userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "quizID and userID required"})
		return
	}

	// Verify User exists in Quiz
	// We need a Usecase method to GetQuiz or CheckUser.
	// For now, let's assume if they have a VALID UserID they are good, or we add a Check.
	// We can use GetQuiz from Usecase.
	quiz, err := h.Usecase.GetQuiz(quizID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "quiz not found"})
		return
	}

	// Check if user is in participants
	// This requires Read Lock. The GetQuiz in Usecase returns pointer, so we access safely?
	// The repo GetQuiz uses RLock, so we get a snapshot or reference?
	// In memory, we get reference. We need Lock to read map.
	quiz.Mu.Lock()
	_, exists := quiz.Participants[userID]
	quiz.Mu.Unlock()

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found in quiz"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println(err)
		return
	}

	client := &Client{hub: h.Hub, conn: conn, send: make(chan []byte, 256), quizID: quizID, userID: userID, userName: ""} // Username not needed in client struct strictly if we have ID, but helpful. logic simplified.
	client.hub.register <- client

	// We don't broadcast Join here anymore if HTTP handled it,
	// OR we still broadcast "User X is *online*" vs "User X *joined* the quiz roster".
	// Requirement: Leaderboard updates live.
	// If Join happens via HTTP, we might want to broadcast "New User Joined" from HTTP handler.
	// WS is just for real-time stream.

	// Send current leaderboard immediately to new joiner
	leaderboard, _ := h.Usecase.GetLeaderboard(quizID)
	client.send <- toJSON(domain.WSEvent{
		Type:    domain.EventLeaderboard,
		Payload: leaderboard,
	})

	go client.writePump()
	go client.readPump(h)
}
