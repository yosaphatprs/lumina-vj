package hub

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func dialTestWS(t *testing.T, h *Hub) (*websocket.Conn, func()) {
	t.Helper()
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		h.ServeWS(conn)
	}))

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		srv.Close()
		t.Fatalf("failed to dial test ws: %v", err)
	}
	return conn, func() {
		_ = conn.Close()
		srv.Close()
	}
}

func readEnvelope(t *testing.T, conn *websocket.Conn) Envelope {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage failed: %v", err)
	}
	var env Envelope
	if err := json.Unmarshal(data, &env); err != nil {
		t.Fatalf("Unmarshal envelope failed: %v", err)
	}
	return env
}

func TestDefaultState(t *testing.T) {
	h := New()
	s := h.State()
	if s.BaseBPM != 100 || s.TargetBPM != 100 {
		t.Fatalf("unexpected BPM defaults: base=%v target=%v", s.BaseBPM, s.TargetBPM)
	}
	if !s.UseSlideNotesOverride {
		t.Fatal("expected UseSlideNotesOverride default to be true")
	}
	if !s.LyricVisible {
		t.Fatal("expected LyricVisible default to be true")
	}
}

func TestHubWebSocketSyncClampsAndFX(t *testing.T) {
	h := New()

	var mu sync.Mutex
	var patched []LiveState
	h.SetOnPatch(func(s LiveState) {
		mu.Lock()
		patched = append(patched, s)
		mu.Unlock()
	})

	conn, cleanup := dialTestWS(t, h)
	defer cleanup()

	// Initial state_sync on connect
	initEnv := readEnvelope(t, conn)
	if initEnv.Type != "state_sync" {
		t.Fatalf("initial msg type = %q, want state_sync", initEnv.Type)
	}
	var initState LiveState
	if err := json.Unmarshal(initEnv.Payload, &initState); err != nil {
		t.Fatalf("unmarshal initial state: %v", err)
	}
	if !initState.UseSlideNotesOverride {
		t.Fatal("expected initial UseSlideNotesOverride=true")
	}

	// Send out-of-range values and toggle useSlideNotesOverride=false
	patchJSON := `{"type":"update_state","payload":{"baseBpm":5,"targetBpm":999,"lyricJitterFps":99,"useSlideNotesOverride":false}}`
	if err := conn.WriteMessage(websocket.TextMessage, []byte(patchJSON)); err != nil {
		t.Fatalf("write patch failed: %v", err)
	}

	syncEnv := readEnvelope(t, conn)
	if syncEnv.Type != "state_sync" {
		t.Fatalf("patch response type = %q, want state_sync", syncEnv.Type)
	}
	var updated LiveState
	if err := json.Unmarshal(syncEnv.Payload, &updated); err != nil {
		t.Fatalf("unmarshal updated state: %v", err)
	}
	if updated.BaseBPM != 100 || updated.TargetBPM != 300 || updated.LyricJitterFPS != 15 {
		t.Fatalf("safety clamps failed: base=%v target=%v fps=%v", updated.BaseBPM, updated.TargetBPM, updated.LyricJitterFPS)
	}
	if updated.UseSlideNotesOverride {
		t.Fatal("expected UseSlideNotesOverride=false after patch")
	}

	mu.Lock()
	patchCount := len(patched)
	mu.Unlock()
	if patchCount != 1 {
		t.Fatalf("expected 1 onPatch callback, got %d", patchCount)
	}

	// Send invalid patch -> should be ignored without crashing or modifying state
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"update_state","payload":{"baseBpm":"bad"}}`)); err != nil {
		t.Fatalf("write invalid patch failed: %v", err)
	}

	// Trigger fx_hit and verify broadcast arrives
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"fx_hit","payload":{"effect":"flash","intensity":1}}`)); err != nil {
		t.Fatalf("write fx_hit failed: %v", err)
	}
	fxEnv := readEnvelope(t, conn)
	if fxEnv.Type != "fx_hit" {
		t.Fatalf("fx msg type = %q, want fx_hit", fxEnv.Type)
	}

	// Server-side UpdateState also broadcasts state_sync
	h.UpdateState(func(s *LiveState) {
		s.LyricText = "Updated from server"
	})
	srvEnv := readEnvelope(t, conn)
	if srvEnv.Type != "state_sync" {
		t.Fatalf("server update type = %q, want state_sync", srvEnv.Type)
	}
	var srvState LiveState
	if err := json.Unmarshal(srvEnv.Payload, &srvState); err != nil {
		t.Fatalf("unmarshal server state: %v", err)
	}
	if srvState.LyricText != "Updated from server" {
		t.Fatalf("LyricText = %q, want %q", srvState.LyricText, "Updated from server")
	}
}
