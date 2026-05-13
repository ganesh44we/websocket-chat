package chat

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512
	maxHistorySize = 50
)

type Message struct {
	Type      string    `json:"type"`
	User      string    `json:"user"`
	Text      string    `json:"text"`
	Timestamp time.Time `json:"timestamp"`
}

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
	user string
}

type Hub struct {
	mu         sync.Mutex
	clients    map[*Client]struct{}
	register   chan *Client
	unregister chan *Client
	broadcast  chan Message
	history    []Message
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]struct{}),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan Message, 32),
		history:    make([]Message, 0, maxHistorySize),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = struct{}{}
			history := append([]Message(nil), h.history...)
			h.mu.Unlock()

			client.pushJSON(Message{Type: "system", Text: "connected", Timestamp: time.Now()})
			for _, msg := range history {
				client.pushJSON(msg)
			}
			h.enqueueSystem(client.user + " joined the room")
		case client := <-h.unregister:
			h.mu.Lock()
			_, exists := h.clients[client]
			if exists {
				delete(h.clients, client)
			}
			h.mu.Unlock()
			if exists {
				h.enqueueSystem(client.user + " left the room")
			}
		case msg := <-h.broadcast:
			msg.Timestamp = time.Now()
			h.mu.Lock()
			history := append(h.history, msg)
			if len(history) > maxHistorySize {
				next := make([]Message, maxHistorySize)
				copy(next, history[len(history)-maxHistorySize:])
				h.history = next
			} else {
				h.history = history
			}
			clients := make([]*Client, 0, len(h.clients))
			for c := range h.clients {
				clients = append(clients, c)
			}
			h.mu.Unlock()

			payload, err := json.Marshal(msg)
			if err != nil {
				continue
			}
			for _, client := range clients {
				select {
				case client.send <- payload:
				default:
					h.mu.Lock()
					delete(h.clients, client)
					h.mu.Unlock()
					_ = client.conn.Close()
				}
			}
		}
	}
}

func (h *Hub) enqueueSystem(text string) {
	h.broadcast <- Message{Type: "system", Text: text, Timestamp: time.Now()}
}

func (h *Hub) ServeClient(conn *websocket.Conn, user string) {
	client := &Client{
		hub:  h,
		conn: conn,
		send: make(chan []byte, 16),
		user: user,
	}

	h.register <- client
	go client.writePump()
	client.readPump()
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			return
		}

		text := string(raw)
		if text == "" {
			continue
		}

		c.hub.broadcast <- Message{
			Type: "message",
			User: c.user,
			Text: text,
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()
	c.conn.EnableWriteCompression(true)

	for {
		select {
		case payload, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			if _, err := w.Write(payload); err != nil {
				_ = w.Close()
				return
			}
			n := len(c.send)
			for i := 0; i < n; i++ {
				if _, err := w.Write([]byte{'\n'}); err != nil {
					_ = w.Close()
					return
				}
				if _, err := w.Write(<-c.send); err != nil {
					_ = w.Close()
					return
				}
			}
			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) pushJSON(msg Message) {
	payload, err := json.Marshal(msg)
	if err != nil {
		return
	}
	select {
	case c.send <- payload:
	default:
		_ = c.conn.Close()
	}
}
