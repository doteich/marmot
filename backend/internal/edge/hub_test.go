package edge

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"marmot-backend-service/pkg/models"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func dialTestWS(t *testing.T, srv *httptest.Server) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("failed to dial test websocket: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestHubHeartbeatKeepsIdleClientAlive(t *testing.T) {
	hub := NewHub(
		testLogger(),
		WithHeartbeat(25*time.Millisecond, 75*time.Millisecond, 1*time.Second),
	)
	defer hub.Close()

	srv := httptest.NewServer(http.HandlerFunc(hub.ServeWS))
	defer srv.Close()

	conn := dialTestWS(t, srv)

	// Start a reader goroutine so gorilla's client handles control frames (Ping -> Pong)
	readErr := make(chan error, 1)
	received := make(chan string, 4)
	go func() {
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				readErr <- err
				return
			}
			received <- string(msg)
		}
	}()

	// Wait well beyond 3x pongWait without any telemetry traffic
	time.Sleep(250 * time.Millisecond)

	if got := hub.ClientCount(); got != 1 {
		t.Fatalf("expected idle client to stay connected via ping/pong, ClientCount=%d", got)
	}

	// Verify the connection can still receive live broadcasts
	hub.Publish("dp-alive", []byte(`{"dataPointId":"dp-alive","value":42}`))

	select {
	case msg := <-received:
		if !strings.Contains(msg, `"value":42`) {
			t.Fatalf("unexpected message: %s", msg)
		}
	case err := <-readErr:
		t.Fatalf("connection closed unexpectedly: %v", err)
	case <-time.After(1 * time.Second):
		t.Fatal("timed out waiting for post-idle message")
	}
}

func TestHubLKVReplayAndBufferIsolation(t *testing.T) {
	hub := NewHub(testLogger())
	defer hub.Close()

	// Mutate caller slice after Publish to confirm defensive cloning
	buf := []byte(`{"dataPointId":"dp-temp","value":80.5}`)
	hub.Publish("dp-temp", buf)
	copy(buf, `{"dataPointId":"dp-temp","value":99.9}`)

	// Overwrite same dataPointId with newer value and add a second point
	hub.Publish("dp-temp", []byte(`{"dataPointId":"dp-temp","value":82.0}`))
	hub.Publish("dp-status", []byte(`{"dataPointId":"dp-status","value":1}`))

	if hub.ClientCount() != 0 {
		t.Fatalf("expected 0 clients before connect, got %d", hub.ClientCount())
	}
	if hub.LKVCount() != 2 {
		t.Fatalf("expected 2 LKV entries, got %d", hub.LKVCount())
	}

	srv := httptest.NewServer(http.HandlerFunc(hub.ServeWS))
	defer srv.Close()

	conn := dialTestWS(t, srv)
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))

	replayed := make(map[string]float64)
	for i := 0; i < 2; i++ {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("failed to read replayed LKV message %d: %v", i, err)
		}
		var msg struct {
			DataPointId string  `json:"dataPointId"`
			Value       float64 `json:"value"`
		}
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatalf("invalid JSON from replay: %v", err)
		}
		replayed[msg.DataPointId] = msg.Value
	}

	if replayed["dp-temp"] != 82.0 {
		t.Fatalf("expected replayed dp-temp=82.0, got %v", replayed["dp-temp"])
	}
	if replayed["dp-status"] != 1 {
		t.Fatalf("expected replayed dp-status=1, got %v", replayed["dp-status"])
	}

	// Confirm live updates continue seamlessly after replay
	hub.Publish("dp-temp", []byte(`{"dataPointId":"dp-temp","value":83.5}`))
	_, raw, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("failed to read live message after replay: %v", err)
	}
	if !strings.Contains(string(raw), `83.5`) {
		t.Fatalf("expected live value 83.5, got %s", string(raw))
	}
}

func TestHubMaxLKVEntriesCap(t *testing.T) {
	hub := NewHub(testLogger(), WithMaxLKVEntries(2))
	defer hub.Close()

	hub.Publish("dp-1", []byte(`{"dataPointId":"dp-1","value":1}`))
	hub.Publish("dp-2", []byte(`{"dataPointId":"dp-2","value":2}`))
	hub.Publish("dp-3", []byte(`{"dataPointId":"dp-3","value":3}`))
	// Existing key should still update even at cap
	hub.Publish("dp-1", []byte(`{"dataPointId":"dp-1","value":10}`))

	if got := hub.LKVCount(); got != 2 {
		t.Fatalf("expected LKVCount capped at 2, got %d", got)
	}

	hub.mu.RLock()
	dp1 := string(hub.lkv["dp-1"])
	_, hasDP3 := hub.lkv["dp-3"]
	hub.mu.RUnlock()

	if !strings.Contains(dp1, `"value":10`) {
		t.Fatalf("expected existing key dp-1 to update at cap, got %s", dp1)
	}
	if hasDP3 {
		t.Fatal("did not expect dp-3 to be cached beyond cap")
	}
}

func TestHubConcurrentPublish(t *testing.T) {
	hub := NewHub(
		testLogger(),
		WithSendBuffer(512),
	)
	defer hub.Close()

	srv := httptest.NewServer(http.HandlerFunc(hub.ServeWS))
	defer srv.Close()

	healthyConn := dialTestWS(t, srv)

	deadline := time.Now().Add(1 * time.Second)
	for hub.ClientCount() < 1 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if hub.ClientCount() != 1 {
		t.Fatalf("expected 1 client registered, got %d", hub.ClientCount())
	}

	healthyReceived := 0
	var healthyMu sync.Mutex
	go func() {
		_ = healthyConn.SetReadDeadline(time.Now().Add(3 * time.Second))
		for {
			_, _, err := healthyConn.ReadMessage()
			if err != nil {
				return
			}
			healthyMu.Lock()
			healthyReceived++
			healthyMu.Unlock()
		}
	}()

	const workers = 4
	const perWorker = 50
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				id := fmt.Sprintf("dp-%d", workerID)
				payload := fmt.Sprintf(`{"dataPointId":%q,"value":%d}`, id, i)
				hub.Publish(id, []byte(payload))
			}
		}(w)
	}
	wg.Wait()

	waitDeadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(waitDeadline) {
		healthyMu.Lock()
		n := healthyReceived
		healthyMu.Unlock()
		if n >= workers*perWorker {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	healthyMu.Lock()
	got := healthyReceived
	healthyMu.Unlock()
	if got < workers*perWorker {
		t.Fatalf("expected healthy client to receive %d messages, got %d", workers*perWorker, got)
	}
}

func TestHubSlowClientEviction(t *testing.T) {
	hub := NewHub(testLogger(), WithSendBuffer(1))
	defer hub.Close()

	slowClient := &Client{
		hub:        hub,
		conn:       nil,
		remoteAddr: "slow-test",
		send:       make(chan []byte, 1),
	}
	hub.mu.Lock()
	hub.clients[slowClient] = true
	hub.mu.Unlock()

	// Publish 2 messages synchronously before anything drains slowClient.send (cap 1)
	hub.Publish("dp-overflow", []byte(`{"dataPointId":"dp-overflow","value":1}`))
	hub.Publish("dp-overflow", []byte(`{"dataPointId":"dp-overflow","value":2}`))

	hub.mu.RLock()
	_, stillPresent := hub.clients[slowClient]
	hub.mu.RUnlock()
	if stillPresent {
		t.Fatal("expected slow client with full send buffer to be evicted on Publish")
	}
	if !slowClient.closed {
		t.Fatal("expected evicted slow client send channel to be closed")
	}
}

func TestHubCloseDisconnectsClients(t *testing.T) {
	hub := NewHub(testLogger())
	srv := httptest.NewServer(http.HandlerFunc(hub.ServeWS))
	defer srv.Close()

	conn := dialTestWS(t, srv)
	deadline := time.Now().Add(1 * time.Second)
	for hub.ClientCount() < 1 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}

	hub.Close()

	if got := hub.ClientCount(); got != 0 {
		t.Fatalf("expected ClientCount=0 after Close, got %d", got)
	}

	_ = conn.SetReadDeadline(time.Now().Add(1 * time.Second))
	if _, _, err := conn.ReadMessage(); err == nil {
		t.Fatal("expected client read to fail after Hub.Close()")
	}
}

func TestCatalogTrackerUpdatesMetadata(t *testing.T) {
	tracker := NewCatalogTracker(testLogger())

	degC := "°C"
	kelvin := "K"

	tracker.Track(&models.TelemetryMessage{
		DataPointId:   "ns=2;s=Extruder1.Temp",
		DataPointName: "Temp",
		MachineId:     "Extruder_1",
		DataType:      "float64",
		Unit:          &degC,
	})

	tracker.Track(&models.TelemetryMessage{
		DataPointId:   "ns=2;s=Extruder1.Temp",
		DataPointName: "Extruder Barrel Temp",
		MachineId:     "Extruder_1",
		DataType:      "float64",
		Unit:          &kelvin,
	})

	all := tracker.GetAll()
	if len(all) != 1 {
		t.Fatalf("expected 1 tracked datapoint, got %d", len(all))
	}
	if all[0].DataPointName != "Extruder Barrel Temp" {
		t.Fatalf("expected updated DataPointName, got %q", all[0].DataPointName)
	}
	if all[0].Unit == nil || *all[0].Unit != "K" {
		t.Fatalf("expected updated Unit 'K', got %v", all[0].Unit)
	}
}
