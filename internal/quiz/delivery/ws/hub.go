package ws

import (
	"btaskee-quiz/internal/domain"
	"encoding/json"
	"sync"

	"github.com/gorilla/websocket"
)

// Hub manages active clients and broadcasts messages.
type Hub struct {
	// Registered clients per quiz session.
	clients map[string]map[*Client]bool
	mu      sync.RWMutex

	// Inbound messages from the clients.
	broadcast chan *BroadcastMessage

	// Register requests from the clients.
	register chan *Client

	// Unregister requests from clients.
	unregister chan *Client
}

type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan []byte
	quizID   string
	userID   string
	userName string
}

type BroadcastMessage struct {
	QuizID  string
	Message interface{}
}

func NewHub() *Hub {
	return &Hub{
		broadcast:  make(chan *BroadcastMessage),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[string]map[*Client]bool),
	}
}

func (h *Hub) Broadcast(quizID string, event domain.WSEvent) {
	h.broadcast <- &BroadcastMessage{
		QuizID:  quizID,
		Message: event,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if _, ok := h.clients[client.quizID]; !ok {
				h.clients[client.quizID] = make(map[*Client]bool)
			}
			h.clients[client.quizID][client] = true
			h.mu.Unlock()

		case client := <-h.unregister:
			h.mu.Lock()
			if clients, ok := h.clients[client.quizID]; ok {
				if _, ok := clients[client]; ok {
					delete(clients, client)
					close(client.send)
				}
				if len(clients) == 0 {
					delete(h.clients, client.quizID)
				}
			}
			h.mu.Unlock()

		case message := <-h.broadcast:
			h.mu.RLock()
			if clients, ok := h.clients[message.QuizID]; ok {
				for client := range clients {
					select {
					case client.send <- toJSON(message.Message):
					default:
						close(client.send)
						delete(clients, client)
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

func toJSON(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}
