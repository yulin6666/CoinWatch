package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"coinwatch/backend/internal/cache"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 4096,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

// WSHandler manages WebSocket connections and broadcasts Redis Pub/Sub messages
type WSHandler struct {
	rdb     *cache.Redis
	mu      sync.RWMutex
	clients map[*websocket.Conn]struct{}
}

func NewWSHandler(rdb *cache.Redis) *WSHandler {
	h := &WSHandler{
		rdb:     rdb,
		clients: make(map[*websocket.Conn]struct{}),
	}
	return h
}

// StartSubscriber starts the Redis Pub/Sub subscriber goroutine.
// Must be called once before serving WS connections.
func (h *WSHandler) StartSubscriber(ctx context.Context) {
	go h.subscribe(ctx)
}

func (h *WSHandler) subscribe(ctx context.Context) {
	pubsub := h.rdb.Client().Subscribe(ctx, "price:updates", "alerts", "stats:updates")
	defer pubsub.Close()
	log.Println("[ws] redis subscriber started")

	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			h.broadcast([]byte(msg.Payload))
		}
	}
}

func (h *WSHandler) broadcast(data []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for conn := range h.clients {
		conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			// Will be cleaned up by the read loop
			log.Printf("[ws] write error: %v", err)
		}
	}
}

func (h *WSHandler) addClient(conn *websocket.Conn) {
	h.mu.Lock()
	h.clients[conn] = struct{}{}
	h.mu.Unlock()
}

func (h *WSHandler) removeClient(conn *websocket.Conn) {
	h.mu.Lock()
	delete(h.clients, conn)
	h.mu.Unlock()
}

// Handle upgrades HTTP to WebSocket and manages the connection lifecycle
func (h *WSHandler) Handle(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("[ws] upgrade: %v", err)
		return
	}
	defer conn.Close()

	h.addClient(conn)
	defer h.removeClient(conn)

	log.Printf("[ws] client connected: %s (total: %d)", conn.RemoteAddr(), h.clientCount())

	// Send a welcome ping so the client knows it's connected
	welcome, _ := json.Marshal(map[string]string{"type": "connected"})
	conn.WriteMessage(websocket.TextMessage, welcome)

	// Read loop — keeps connection alive and detects disconnects
	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	// Ping ticker
	pingTicker := time.NewTicker(30 * time.Second)
	defer pingTicker.Stop()

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	}()

	for {
		select {
		case <-done:
			log.Printf("[ws] client disconnected: %s", conn.RemoteAddr())
			return
		case <-pingTicker.C:
			conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *WSHandler) clientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// SubscribeToRedis is a helper used by the subscriber to get the raw redis client
func subscribeToRedis(ctx context.Context, rdb *cache.Redis, channels ...string) *redis.PubSub {
	return rdb.Client().Subscribe(ctx, channels...)
}
