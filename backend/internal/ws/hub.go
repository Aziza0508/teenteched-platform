// Package ws — realtime-доставка событий (чаты, уведомления) по WebSocket.
// Fan-out через Redis pub/sub, при недоступном Redis — внутрипроцессно.
package ws

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

const redisChannel = "teenteched:events"

// Event — то, что уходит клиенту в сокет.
type Event struct {
	Event   string          `json:"event"`
	Payload json.RawMessage `json:"payload"`
}

type envelope struct {
	UserIDs []string        `json:"userIds"`
	Event   string          `json:"event"`
	Payload json.RawMessage `json:"payload"`
}

type Client struct {
	UserID string
	conn   *websocket.Conn
	send   chan []byte
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*Client]struct{} // userID -> соединения
	rdb     *redis.Client
}

func NewHub(redisAddr string) *Hub {
	h := &Hub{clients: map[string]map[*Client]struct{}{}}
	if redisAddr != "" {
		rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
		if err := rdb.Ping(context.Background()).Err(); err != nil {
			log.Printf("ws: redis недоступен (%v), работаем без pub/sub", err)
		} else {
			h.rdb = rdb
			go h.subscribe()
		}
	}
	return h
}

func (h *Hub) subscribe() {
	sub := h.rdb.Subscribe(context.Background(), redisChannel)
	for msg := range sub.Channel() {
		var env envelope
		if err := json.Unmarshal([]byte(msg.Payload), &env); err != nil {
			continue
		}
		h.deliverLocal(env)
	}
}

// SendToUsers доставляет событие всем соединениям перечисленных пользователей.
func (h *Hub) SendToUsers(userIDs []string, event string, payload any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	env := envelope{UserIDs: userIDs, Event: event, Payload: raw}
	if h.rdb != nil {
		data, _ := json.Marshal(env)
		if err := h.rdb.Publish(context.Background(), redisChannel, data).Err(); err == nil {
			return // подписка (в т.ч. наша) доставит локально
		}
	}
	h.deliverLocal(env)
}

func (h *Hub) deliverLocal(env envelope) {
	data, _ := json.Marshal(Event{Event: env.Event, Payload: env.Payload})
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, uid := range env.UserIDs {
		for c := range h.clients[uid] {
			select {
			case c.send <- data:
			default: // медленный клиент — не блокируем hub
			}
		}
	}
}

// Register подключает клиента и запускает его циклы чтения/записи.
func (h *Hub) Register(userID string, conn *websocket.Conn) {
	c := &Client{UserID: userID, conn: conn, send: make(chan []byte, 64)}
	h.mu.Lock()
	if h.clients[userID] == nil {
		h.clients[userID] = map[*Client]struct{}{}
	}
	h.clients[userID][c] = struct{}{}
	h.mu.Unlock()

	go c.writeLoop()
	c.readLoop(h) // блокируется до закрытия соединения
}

func (h *Hub) unregister(c *Client) {
	h.mu.Lock()
	if set, ok := h.clients[c.UserID]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.clients, c.UserID)
		}
	}
	h.mu.Unlock()
	close(c.send)
}

func (c *Client) readLoop(h *Hub) {
	defer func() {
		h.unregister(c)
		c.conn.Close()
	}()
	c.conn.SetReadLimit(1 << 16)
	c.conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(70 * time.Second))
		return nil
	})
	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			return // входящие сообщения идут через REST; сокет только слушает
		}
		c.conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	}
}

func (c *Client) writeLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case data, ok := <-c.send:
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, nil)
				return
			}
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
