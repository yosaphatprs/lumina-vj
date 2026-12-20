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
	if s.LyricAnimation != "choppy" || s.LyricAnimSpeed != 1.0 {
		t.Fatalf("expected default LyricAnimation=choppy speed=1.0, got %q speed=%v", s.LyricAnimation, s.LyricAnimSpeed)
	}
	if s.Layer1Opacity != 1.0 || s.Layer2Blend != "screen" || s.Layer3Blend != "screen" {
		t.Fatalf("unexpected layer defaults: l1=%v l2Blend=%q l3Blend=%q", s.Layer1Opacity, s.Layer2Blend, s.Layer3Blend)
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
	patchJSON := `{"type":"update_state","payload":{"baseBpm":5,"targetBpm":999,"lyricJitterFps":99,"useSlideNotesOverride":false,"layer1Opacity":2.5,"layer2Opacity":-0.5,"layer2Blend":"invalid","layer3Blend":"plus-lighter","lyricAnimation":"nope","lyricAnimSpeed":9.0,"lyricMainWeight":50,"lyricAccentWeight":1200}}`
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
	if updated.Layer1Opacity != 1 || updated.Layer2Opacity != 0 || updated.Layer2Blend != "screen" || updated.Layer3Blend != "plus-lighter" {
		t.Fatalf("layer clamps failed: l1=%v l2=%v l2Blend=%q l3Blend=%q", updated.Layer1Opacity, updated.Layer2Opacity, updated.Layer2Blend, updated.Layer3Blend)
	}
	if updated.LyricAnimation != "choppy" || updated.LyricAnimSpeed != 3.0 || updated.LyricMainWeight != 100 || updated.LyricAccentWeight != 900 {
		t.Fatalf("lyric clamps failed: anim=%q speed=%v mainW=%d accW=%d", updated.LyricAnimation, updated.LyricAnimSpeed, updated.LyricMainWeight, updated.LyricAccentWeight)
	}
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"update_state","payload":{"lyricAnimSpeed":0.05}}`)); err != nil {
		t.Fatalf("write low speed patch failed: %v", err)
	}
	lowSpeedEnv := readEnvelope(t, conn)
	var lowSpeedState LiveState
	if err := json.Unmarshal(lowSpeedEnv.Payload, &lowSpeedState); err != nil {
		t.Fatalf("unmarshal low speed state: %v", err)
	}
	if lowSpeedState.LyricAnimSpeed != 0.15 {
		t.Fatalf("low LyricAnimSpeed = %v, want 0.15", lowSpeedState.LyricAnimSpeed)
	}
	if updated.UseSlideNotesOverride {
		t.Fatal("expected UseSlideNotesOverride=false after patch")
	}

	mu.Lock()
	patchCount := len(patched)
	mu.Unlock()
	if patchCount != 2 {
		t.Fatalf("expected 2 onPatch callbacks, got %d", patchCount)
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

func TestHubExitTransitionAndDriftClamps(t *testing.T) {
	h := New()
	s := h.State()
	if s.LyricExitTransition != "cut" || s.LyricDriftMode != "off" || s.LyricDriftAmount != 0.10 {
		t.Fatalf("unexpected defaults: exit=%q drift=%q amt=%v", s.LyricExitTransition, s.LyricDriftMode, s.LyricDriftAmount)
	}

	conn, cleanup := dialTestWS(t, h)
	defer cleanup()
	_ = readEnvelope(t, conn) // initial state_sync

	// Invalid modes + negative/zero amount -> fallback defaults
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"update_state","payload":{"lyricExitTransition":"spin","lyricDriftMode":"pan","lyricDriftAmount":-0.5}}`)); err != nil {
		t.Fatalf("write patch failed: %v", err)
	}
	env := readEnvelope(t, conn)
	var got LiveState
	if err := json.Unmarshal(env.Payload, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.LyricExitTransition != "cut" || got.LyricDriftMode != "off" || got.LyricDriftAmount != 0.10 {
		t.Fatalf("invalid fallbacks failed: exit=%q drift=%q amt=%v", got.LyricExitTransition, got.LyricDriftMode, got.LyricDriftAmount)
	}

	// Valid modes + over-max amount -> clamped to 0.25
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"update_state","payload":{"lyricExitTransition":"push-up","lyricDriftMode":"zoom-out","lyricDriftAmount":0.8}}`)); err != nil {
		t.Fatalf("write patch failed: %v", err)
	}
	env = readEnvelope(t, conn)
	if err := json.Unmarshal(env.Payload, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.LyricExitTransition != "push-up" || got.LyricDriftMode != "zoom-out" || got.LyricDriftAmount != 0.25 {
		t.Fatalf("high clamp failed: exit=%q drift=%q amt=%v", got.LyricExitTransition, got.LyricDriftMode, got.LyricDriftAmount)
	}

	// Valid modes + below-min positive amount -> clamped to 0.02
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"update_state","payload":{"lyricExitTransition":"recede","lyricDriftMode":"zoom-in","lyricDriftAmount":0.005}}`)); err != nil {
		t.Fatalf("write patch failed: %v", err)
	}
	env = readEnvelope(t, conn)
	if err := json.Unmarshal(env.Payload, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.LyricExitTransition != "recede" || got.LyricDriftMode != "zoom-in" || got.LyricDriftAmount != 0.02 {
		t.Fatalf("low clamp failed: exit=%q drift=%q amt=%v", got.LyricExitTransition, got.LyricDriftMode, got.LyricDriftAmount)
	}
}

func TestHubUppercaseAndBgCardClamps(t *testing.T) {
	h := New()
	s := h.State()
	if s.LyricUppercase || s.LyricBgMode != "none" || s.LyricBgOpacity != 0.38 || s.LyricBgBlur != 16 || s.LyricBgRadius != 20 {
		t.Fatalf("unexpected defaults: up=%v mode=%q op=%v blur=%d radius=%d",
			s.LyricUppercase, s.LyricBgMode, s.LyricBgOpacity, s.LyricBgBlur, s.LyricBgRadius)
	}

	conn, cleanup := dialTestWS(t, h)
	defer cleanup()
	_ = readEnvelope(t, conn) // initial state_sync

	// Invalid mode + zero/negative opacity + negative blur/radius -> fallbacks & min clamps
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"update_state","payload":{"lyricUppercase":true,"lyricBgMode":"neon","lyricBgOpacity":0,"lyricBgBlur":-5,"lyricBgRadius":-10}}`)); err != nil {
		t.Fatalf("write patch failed: %v", err)
	}
	env := readEnvelope(t, conn)
	var got LiveState
	if err := json.Unmarshal(env.Payload, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !got.LyricUppercase || got.LyricBgMode != "none" || got.LyricBgOpacity != 0.38 || got.LyricBgBlur != 0 || got.LyricBgRadius != 0 {
		t.Fatalf("fallback/low clamps failed: up=%v mode=%q op=%v blur=%d radius=%d",
			got.LyricUppercase, got.LyricBgMode, got.LyricBgOpacity, got.LyricBgBlur, got.LyricBgRadius)
	}

	// Valid glass mode + over-max values -> max clamps
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"update_state","payload":{"lyricBgMode":"glass","lyricBgOpacity":1.5,"lyricBgBlur":99,"lyricBgRadius":120}}`)); err != nil {
		t.Fatalf("write patch failed: %v", err)
	}
	env = readEnvelope(t, conn)
	if err := json.Unmarshal(env.Payload, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.LyricBgMode != "glass" || got.LyricBgOpacity != 0.90 || got.LyricBgBlur != 36 || got.LyricBgRadius != 40 {
		t.Fatalf("high clamps failed: mode=%q op=%v blur=%d radius=%d",
			got.LyricBgMode, got.LyricBgOpacity, got.LyricBgBlur, got.LyricBgRadius)
	}

	// Valid solid mode + low positive opacity -> clamped to 0.05
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"update_state","payload":{"lyricBgMode":"solid","lyricBgOpacity":0.01,"lyricBgBlur":12,"lyricBgRadius":8}}`)); err != nil {
		t.Fatalf("write patch failed: %v", err)
	}
	env = readEnvelope(t, conn)
	if err := json.Unmarshal(env.Payload, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.LyricBgMode != "solid" || got.LyricBgOpacity != 0.05 || got.LyricBgBlur != 12 || got.LyricBgRadius != 8 {
		t.Fatalf("low positive clamp failed: mode=%q op=%v blur=%d radius=%d",
			got.LyricBgMode, got.LyricBgOpacity, got.LyricBgBlur, got.LyricBgRadius)
	}
}
