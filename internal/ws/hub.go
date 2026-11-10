package ws

import (
	"context"
	"encoding/json"
	"runtime/pprof"
	"sync"
	"time"

	"github.com/gofiber/contrib/v3/websocket"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

const (
	sendBufferSize = 64
	writeTimeout   = 10 * time.Second
	pingInterval   = 30 * time.Second
)

type (
	Message struct {
		Type string `json:"type"`
		Data any    `json:"data"`
	}

	Client struct {
		UserID    uuid.UUID
		Conn      *websocket.Conn
		send      chan []byte
		closeCh   chan struct{}
		closeOnce sync.Once
	}

	viewerInfo struct {
		tabs int
	}

	Hub struct {
		tracer      trace.Tracer
		clients     map[uuid.UUID][]*Client
		viewers     map[uuid.UUID]map[uuid.UUID]*viewerInfo
		userViewing map[uuid.UUID]map[uuid.UUID]struct{}
		mu          sync.RWMutex
	}
)

func NewClient(userID uuid.UUID, conn *websocket.Conn) *Client {
	return &Client{
		UserID:  userID,
		Conn:    conn,
		send:    make(chan []byte, sendBufferSize),
		closeCh: make(chan struct{}),
	}
}

func (c *Client) Start() {
	if c.Conn == nil {
		return
	}

	go pprof.Do(context.Background(), pprof.Labels("conn", "ws"), func(context.Context) {
		c.writeLoop()
	})
}

func (c *Client) writeLoop() {
	pingTicker := time.NewTicker(pingInterval)
	defer func() {
		pingTicker.Stop()
		_ = c.Conn.Close()
	}()
	for {
		select {
		case data, ok := <-c.send:
			if !ok {
				return
			}
			_ = c.Conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err := c.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		case <-pingTicker.C:
			_ = c.Conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-c.closeCh:
			return
		}
	}
}

func (c *Client) enqueue(data []byte) bool {
	select {
	case c.send <- data:
		return true
	case <-c.closeCh:
		return false
	default:
		c.kill()
		return false
	}
}

func (c *Client) kill() {
	c.closeOnce.Do(func() {
		close(c.closeCh)
	})
}

func (c *Client) Close() error {
	c.kill()
	return nil
}

func NewHub() *Hub {
	return &Hub{
		tracer:      otel.Tracer(wsTracerName),
		clients:     make(map[uuid.UUID][]*Client),
		viewers:     make(map[uuid.UUID]map[uuid.UUID]*viewerInfo),
		userViewing: make(map[uuid.UUID]map[uuid.UUID]struct{}),
	}
}

func addToIndex(index map[uuid.UUID]map[uuid.UUID]struct{}, outer, inner uuid.UUID) {
	set := index[outer]
	if set == nil {
		set = make(map[uuid.UUID]struct{})
		index[outer] = set
	}

	set[inner] = struct{}{}
}

func removeFromIndex(index map[uuid.UUID]map[uuid.UUID]struct{}, outer, inner uuid.UUID) {
	set := index[outer]
	if set == nil {
		return
	}

	delete(set, inner)
	if len(set) == 0 {
		delete(index, outer)
	}
}

func (h *Hub) AddViewer(roomID, userID uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.viewers[roomID] == nil {
		h.viewers[roomID] = make(map[uuid.UUID]*viewerInfo)
	}
	info := h.viewers[roomID][userID]
	if info == nil {
		info = &viewerInfo{}
		h.viewers[roomID][userID] = info
	}
	info.tabs++
	addToIndex(h.userViewing, userID, roomID)
}

func (h *Hub) RemoveViewer(roomID, userID uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.viewers[roomID] == nil {
		return
	}
	info := h.viewers[roomID][userID]
	if info == nil {
		return
	}
	info.tabs--
	if info.tabs <= 0 {
		delete(h.viewers[roomID], userID)
		removeFromIndex(h.userViewing, userID, roomID)
	}
	if len(h.viewers[roomID]) == 0 {
		delete(h.viewers, roomID)
	}
}

func (h *Hub) IsUserViewing(roomID, userID uuid.UUID) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.viewers[roomID] == nil {
		return false
	}
	info := h.viewers[roomID][userID]
	return info != nil && info.tabs > 0
}

func (h *Hub) Register(client *Client) {
	h.mu.Lock()
	h.clients[client.UserID] = append(h.clients[client.UserID], client)
	h.mu.Unlock()

	recordConnectionOpened()

	client.Start()
}

func (h *Hub) Unregister(client *Client) {
	client.kill()

	h.mu.Lock()
	defer h.mu.Unlock()

	conns := h.clients[client.UserID]
	for i, c := range conns {
		if c == client {
			h.clients[client.UserID] = append(conns[:i], conns[i+1:]...)
			wsConnections.Dec()
			break
		}
	}
	if len(h.clients[client.UserID]) == 0 {
		delete(h.clients, client.UserID)

		for roomID := range h.userViewing[client.UserID] {
			viewers := h.viewers[roomID]
			delete(viewers, client.UserID)
			if len(viewers) == 0 {
				delete(h.viewers, roomID)
			}
		}
		delete(h.userViewing, client.UserID)
	}
}

func (h *Hub) DisconnectUser(userID uuid.UUID) int {
	conns := h.snapshotConnsForUser(userID)
	for _, c := range conns {
		c.kill()
	}

	return len(conns)
}

func (h *Hub) snapshotConnsForUser(userID uuid.UUID) []*Client {
	h.mu.RLock()
	defer h.mu.RUnlock()
	src := h.clients[userID]
	if len(src) == 0 {
		return nil
	}
	out := make([]*Client, len(src))
	copy(out, src)
	return out
}

func (h *Hub) snapshotConnsForUsers(userIDs []uuid.UUID) []*Client {
	h.mu.RLock()
	defer h.mu.RUnlock()
	var out []*Client
	for _, uid := range userIDs {
		out = append(out, h.clients[uid]...)
	}
	return out
}

func (h *Hub) snapshotAllConns() []*Client {
	h.mu.RLock()
	defer h.mu.RUnlock()
	var out []*Client
	for _, conns := range h.clients {
		out = append(out, conns...)
	}
	return out
}

func (h *Hub) reapDead(dead []*Client) {
	for _, c := range dead {
		h.Unregister(c)
	}
}

func (h *Hub) sendToConns(conns []*Client, msg Message) {
	if len(conns) == 0 {
		return
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	var dead []*Client
	for _, client := range conns {
		if !client.enqueue(data) {
			dead = append(dead, client)
		}
	}

	if len(dead) > 0 {
		h.reapDead(dead)
	}
}

func (h *Hub) SendToUser(userID uuid.UUID, msg Message) {
	h.sendToConns(h.snapshotConnsForUser(userID), msg)
}

func (h *Hub) SendToUsers(userIDs []uuid.UUID, msg Message) {
	h.sendToConns(h.snapshotConnsForUsers(userIDs), msg)
}

func (h *Hub) Broadcast(msg Message) {
	h.sendToConns(h.snapshotAllConns(), msg)
}
