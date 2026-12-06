package edge

import (
	"bytes"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	defaultWriteWait     = 10 * time.Second
	defaultPongWait      = 60 * time.Second
	defaultPingPeriod    = 25 * time.Second
	defaultMaxMsgSize    = 4096
	defaultSendBuffer    = 256
	defaultMaxLKVEntries = 50000
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Allow any origin for local dev and cross-origin HMI access
		return true
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

// HubOption configures optional Hub parameters (primarily useful for testing).
type HubOption func(*Hub)

// WithHeartbeat overrides ping/pong intervals on the Hub.
func WithHeartbeat(pingPeriod, pongWait, writeWait time.Duration) HubOption {
	return func(h *Hub) {
		if pingPeriod > 0 {
			h.pingPeriod = pingPeriod
		}
		if pongWait > 0 {
			h.pongWait = pongWait
		}
		if writeWait > 0 {
			h.writeWait = writeWait
		}
	}
}

// WithSendBuffer overrides the per-client outbound message queue capacity.
func WithSendBuffer(size int) HubOption {
	return func(h *Hub) {
		if size > 0 {
			h.sendBuffer = size
		}
	}
}

// WithMaxLKVEntries overrides the maximum number of cached data point snapshots.
func WithMaxLKVEntries(max int) HubOption {
	return func(h *Hub) {
		if max > 0 {
			h.maxLKVEntries = max
		}
	}
}

// Client represents a single connected WebSocket consumer.
// All socket writes are serialized inside writePump.
type Client struct {
	hub        *Hub
	conn       *websocket.Conn
	remoteAddr string
	send       chan []byte
	closed     bool
}

// Hub maintains the set of active WebSocket clients, broadcasts telemetry,
// and caches the latest payload per dataPointId for instant replay on connect.
type Hub struct {
	logger        *slog.Logger
	mu            sync.RWMutex
	clients       map[*Client]bool
	lkv           map[string][]byte
	lkvCapWarned  bool
	closed        bool
	pingPeriod    time.Duration
	pongWait      time.Duration
	writeWait     time.Duration
	sendBuffer    int
	maxLKVEntries int
}

func NewHub(logger *slog.Logger, opts ...HubOption) *Hub {
	h := &Hub{
		logger:        logger,
		clients:       make(map[*Client]bool),
		lkv:           make(map[string][]byte),
		pingPeriod:    defaultPingPeriod,
		pongWait:      defaultPongWait,
		writeWait:     defaultWriteWait,
		sendBuffer:    defaultSendBuffer,
		maxLKVEntries: defaultMaxLKVEntries,
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

// ClientCount returns the number of active connected clients.
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// LKVCount returns the number of distinct data points currently cached in LKV.
func (h *Hub) LKVCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.lkv)
}

func (h *Hub) removeClientLocked(client *Client) {
	if _, ok := h.clients[client]; ok {
		delete(h.clients, client)
		if !client.closed {
			client.closed = true
			close(client.send)
		}
		h.logger.Info("client disconnected from live telemetry stream",
			"remote_addr", client.remoteAddr,
			"total_clients", len(h.clients),
		)
	}
}

// Unregister removes a client connection from the hub.
func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	h.removeClientLocked(client)
	h.mu.Unlock()
}

// Publish updates the Last-Known-Value cache (when dataPointID is non-empty)
// and non-blockingly enqueues the payload to all active WebSocket clients.
func (h *Hub) Publish(dataPointID string, raw []byte) {
	payload := bytes.Clone(raw)
	if payload == nil {
		payload = []byte{}
	}

	var evicted []*websocket.Conn

	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}

	if dataPointID != "" {
		if _, exists := h.lkv[dataPointID]; exists || len(h.lkv) < h.maxLKVEntries {
			h.lkv[dataPointID] = payload
		} else if !h.lkvCapWarned {
			h.lkvCapWarned = true
			h.logger.Warn("LKV cache reached max capacity, skipping new data point keys", "max_entries", h.maxLKVEntries)
		}
	}

	for client := range h.clients {
		select {
		case client.send <- payload:
		default:
			h.logger.Warn("client send buffer full, dropping slow connection", "client", client.remoteAddr)
			if client.conn != nil {
				evicted = append(evicted, client.conn)
			}
			h.removeClientLocked(client)
		}
	}
	h.mu.Unlock()

	for _, conn := range evicted {
		_ = conn.Close()
	}
}

// Broadcast sends a raw message to all connected clients without caching in LKV.
func (h *Hub) Broadcast(msg []byte) {
	h.Publish("", msg)
}

// Close shuts down the hub and disconnects all active WebSocket clients.
func (h *Hub) Close() {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	conns := make([]*websocket.Conn, 0, len(h.clients))
	for client := range h.clients {
		conns = append(conns, client.conn)
		h.removeClientLocked(client)
	}
	h.mu.Unlock()

	for _, conn := range conns {
		_ = conn.Close()
	}
}

// ServeWS upgrades the HTTP connection to WebSocket, replays cached LKV snapshots,
// and starts dedicated read/write pumps.
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Error("websocket upgrade failed", "error", err)
		return
	}

	client := &Client{
		hub:        h,
		conn:       conn,
		remoteAddr: conn.RemoteAddr().String(),
		send:       make(chan []byte, h.sendBuffer),
	}

	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		_ = conn.Close()
		return
	}

	snapshot := make([][]byte, 0, len(h.lkv))
	for _, payload := range h.lkv {
		snapshot = append(snapshot, payload)
	}
	h.clients[client] = true
	totalClients := len(h.clients)
	h.mu.Unlock()

	h.logger.Info("client connected to live telemetry stream",
		"remote_addr", client.remoteAddr,
		"total_clients", totalClients,
		"replayed_lkv", len(snapshot),
	)

	go client.writePump(snapshot)
	go client.readPump()
}

func (c *Client) readPump() {
	defer func() {
		c.hub.Unregister(c)
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(defaultMaxMsgSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(c.hub.pongWait))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(c.hub.pongWait))
		return nil
	})

	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			break
		}
	}
}

func (c *Client) writePump(initialSnapshot [][]byte) {
	ticker := time.NewTicker(c.hub.pingPeriod)
	defer func() {
		ticker.Stop()
		c.hub.Unregister(c)
		_ = c.conn.Close()
	}()

	// Replay cached Last-Known-Value snapshots before streaming live updates.
	for _, msg := range initialSnapshot {
		_ = c.conn.SetWriteDeadline(time.Now().Add(c.hub.writeWait))
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			c.hub.logger.Warn("error replaying LKV to client, dropping connection", "error", err, "client", c.remoteAddr)
			return
		}
	}

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(c.hub.writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				c.hub.logger.Warn("error writing to client, dropping connection", "error", err, "client", c.remoteAddr)
				return
			}

		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(c.hub.writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				c.hub.logger.Debug("ping failed, closing client connection", "error", err, "client", c.remoteAddr)
				return
			}
		}
	}
}
