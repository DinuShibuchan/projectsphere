package ws

import (
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = (pongWait * 9) / 10
	maxMsgSize = 4096
)

// Event is an outbound real-time payload pushed to authorized WebSocket clients.
type Event struct {
	Type     string    `json:"type"`
	TenantID uuid.UUID `json:"tenant_id"`
	Payload  any       `json:"payload"`
}

// IncomingMessage represents validated client-to-server control frames.
type IncomingMessage struct {
	Type string `json:"type"`
}

// Client represents a single authenticated, tenant-scoped WebSocket connection.
type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	userID   uuid.UUID
	tenantID uuid.UUID
	role     string
	send     chan []byte
}

// Hub maintains active WebSocket clients partitioned by tenantID.
type Hub struct {
	mu      sync.RWMutex
	tenants map[uuid.UUID]map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{
		tenants: make(map[uuid.UUID]map[*Client]struct{}),
	}
}

// Register adds an authenticated client to its tenant bucket and starts its pumps.
func (h *Hub) Register(conn *websocket.Conn, userID, tenantID uuid.UUID, role string) *Client {
	c := &Client{
		hub:      h,
		conn:     conn,
		userID:   userID,
		tenantID: tenantID,
		role:     role,
		send:     make(chan []byte, 64),
	}

	h.mu.Lock()
	if h.tenants[tenantID] == nil {
		h.tenants[tenantID] = make(map[*Client]struct{})
	}
	h.tenants[tenantID][c] = struct{}{}
	h.mu.Unlock()

	go c.writePump()
	go c.readPump()
	h.BroadcastPresence(tenantID)
	return c
}

// Unregister removes a client and closes its outbound channel.
func (h *Hub) Unregister(c *Client) {
	removed := false
	h.mu.Lock()
	if bucket, ok := h.tenants[c.tenantID]; ok {
		if _, exists := bucket[c]; exists {
			delete(bucket, c)
			close(c.send)
			removed = true
			if len(bucket) == 0 {
				delete(h.tenants, c.tenantID)
			}
		}
	}
	h.mu.Unlock()
	if removed {
		h.BroadcastPresence(c.tenantID)
	}
}

// OnlineUserIDs returns the unique user IDs currently connected for a tenant.
func (h *Hub) OnlineUserIDs(tenantID uuid.UUID) []uuid.UUID {
	h.mu.RLock()
	defer h.mu.RUnlock()
	bucket := h.tenants[tenantID]
	seen := make(map[uuid.UUID]struct{}, len(bucket))
	ids := make([]uuid.UUID, 0, len(bucket))
	for c := range bucket {
		if _, ok := seen[c.userID]; !ok {
			seen[c.userID] = struct{}{}
			ids = append(ids, c.userID)
		}
	}
	return ids
}

// BroadcastPresence notifies all connected users in tenantID of current online user IDs.
func (h *Hub) BroadcastPresence(tenantID uuid.UUID) {
	if h == nil {
		return
	}
	ids := h.OnlineUserIDs(tenantID)
	raw, err := json.Marshal(Event{
		Type:     "PRESENCE_UPDATED",
		TenantID: tenantID,
		Payload:  map[string]any{"online_user_ids": ids},
	})
	if err != nil {
		return
	}
	h.mu.RLock()
	bucket := h.tenants[tenantID]
	targets := make([]*Client, 0, len(bucket))
	for c := range bucket {
		targets = append(targets, c)
	}
	h.mu.RUnlock()
	for _, c := range targets {
		h.enqueue(c, raw)
	}
}

// ClientCount returns the number of active connections for a tenant (useful for diagnostics/tests).
func (h *Hub) ClientCount(tenantID uuid.UUID) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.tenants[tenantID])
}

// BroadcastTaskEvent sends a task event to authorized users within the same tenant.
// ORG_ADMIN and PROJECT_MANAGER always receive tenant task events; TEAM_MEMBER receives
// events only when they are the assignee or in allowedMemberIDs.
func (h *Hub) BroadcastTaskEvent(tenantID uuid.UUID, eventType string, payload any, assigneeID *uuid.UUID, allowedMemberIDs map[uuid.UUID]bool) {
	if h == nil {
		return
	}
	raw, err := json.Marshal(Event{
		Type:     eventType,
		TenantID: tenantID,
		Payload:  payload,
	})
	if err != nil {
		slog.Error("ws marshal task event failed", "error", err)
		return
	}

	h.mu.RLock()
	bucket := h.tenants[tenantID]
	targets := make([]*Client, 0, len(bucket))
	for c := range bucket {
		if c.role == "ORG_ADMIN" || c.role == "PROJECT_MANAGER" {
			targets = append(targets, c)
			continue
		}
		if c.role == "TEAM_MEMBER" {
			if (assigneeID != nil && *assigneeID == c.userID) || allowedMemberIDs[c.userID] {
				targets = append(targets, c)
			}
		}
	}
	h.mu.RUnlock()

	for _, c := range targets {
		h.enqueue(c, raw)
	}
}

// SendToUser sends a user-targeted event (e.g. NOTIFICATION_CREATED) strictly within tenantID.
func (h *Hub) SendToUser(tenantID, userID uuid.UUID, eventType string, payload any) {
	if h == nil {
		return
	}
	raw, err := json.Marshal(Event{
		Type:     eventType,
		TenantID: tenantID,
		Payload:  payload,
	})
	if err != nil {
		slog.Error("ws marshal user event failed", "error", err)
		return
	}

	h.mu.RLock()
	bucket := h.tenants[tenantID]
	var targets []*Client
	for c := range bucket {
		if c.userID == userID {
			targets = append(targets, c)
		}
	}
	h.mu.RUnlock()

	for _, c := range targets {
		h.enqueue(c, raw)
	}
}

func (h *Hub) enqueue(c *Client, msg []byte) {
	defer func() {
		_ = recover() // channel closed concurrently during unregister
	}()
	select {
	case c.send <- msg:
	default:
		slog.Warn("ws client send buffer full, dropping client", "user_id", c.userID)
		go h.Unregister(c)
	}
}

func (c *Client) readPump() {
	defer func() {
		c.hub.Unregister(c)
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMsgSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
		var msg IncomingMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}
		if msg.Type == "PING" {
			pong, _ := json.Marshal(Event{Type: "PONG", TenantID: c.tenantID, Payload: nil})
			c.hub.enqueue(c, pong)
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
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
