package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/lumina-vj/lumina-vj/internal/hub"
	"github.com/lumina-vj/lumina-vj/internal/media"
)

func TestRESTEndpointsAndProPresenterIntegration(t *testing.T) {
	mediaDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(mediaDir, "GP - Rise.mp4"), []byte("video"), 0o644); err != nil {
		t.Fatal(err)
	}

	e, stateHub, ppMgr := newServer(mediaDir)
	defer ppMgr.Disconnect()

	srv := httptest.NewServer(e)
	defer srv.Close()

	// 1. GET /api/state
	resp, err := http.Get(srv.URL + "/api/state")
	if err != nil {
		t.Fatalf("GET /api/state failed: %v", err)
	}
	var st hub.LiveState
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		_ = resp.Body.Close()
		t.Fatalf("decode /api/state: %v", err)
	}
	_ = resp.Body.Close()
	if !st.UseSlideNotesOverride {
		t.Fatal("expected UseSlideNotesOverride=true in /api/state")
	}

	// 2. GET /api/media
	resp, err = http.Get(srv.URL + "/api/media")
	if err != nil {
		t.Fatalf("GET /api/media failed: %v", err)
	}
	var items []media.MediaItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		_ = resp.Body.Close()
		t.Fatalf("decode /api/media: %v", err)
	}
	_ = resp.Body.Close()
	if len(items) != 1 || items[0].Category != "GP" || items[0].ThumbURL == "" {
		t.Fatalf("unexpected /api/media items: %+v", items)
	}

	// 2b. GET /api/media/thumb validation & 404
	resp, err = http.Get(srv.URL + "/api/media/thumb?file=../bad.mp4")
	if err != nil {
		t.Fatalf("GET /api/media/thumb bad path failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for path traversal, got %d", resp.StatusCode)
	}
	resp, err = http.Get(srv.URL + "/api/media/thumb?file=missing.mp4")
	if err != nil {
		t.Fatalf("GET /api/media/thumb missing failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for missing media, got %d", resp.StatusCode)
	}

	// 3. Mock ProPresenter 7.14.1 server for /version + /v1/status/slide + /v1/status/updates
	ppMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/version":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"name":"ProPresenter","api_version":"v1"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/status/slide":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"current":{"text":"Plain Lyric","notes":"*Notes* Lyric","uuid":"pp-uuid-1"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/status/updates":
			w.Header().Set("Content-Type", "application/json")
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			<-r.Context().Done()
		default:
			http.NotFound(w, r)
		}
	}))
	defer ppMock.Close()

	ppHost, ppPortStr, err := net.SplitHostPort(strings.TrimPrefix(ppMock.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	ppPort, err := strconv.Atoi(ppPortStr)
	if err != nil {
		t.Fatal(err)
	}

	// 4. POST /api/propresenter/test (success)
	testBody := fmt.Sprintf(`{"host":%q,"port":%d}`, ppHost, ppPort)
	resp, err = http.Post(srv.URL+"/api/propresenter/test", "application/json", bytes.NewBufferString(testBody))
	if err != nil {
		t.Fatalf("POST /api/propresenter/test failed: %v", err)
	}
	var testRes struct {
		OK      bool           `json:"ok"`
		Version map[string]any `json:"version"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&testRes); err != nil {
		_ = resp.Body.Close()
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !testRes.OK || testRes.Version["name"] != "ProPresenter" {
		t.Fatalf("unexpected /api/propresenter/test response (status %d): %+v", resp.StatusCode, testRes)
	}

	// 5. Connect WS client + connect ProPresenter -> verify notes override & live toggle over /ws
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("WS dial failed: %v", err)
	}
	defer conn.Close()

	// Drain initial state_sync
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, _, err := conn.ReadMessage(); err != nil {
		t.Fatalf("read initial WS message: %v", err)
	}

	connBody := fmt.Sprintf(`{"host":%q,"port":%d,"mode":"v7_http"}`, ppHost, ppPort)
	resp, err = http.Post(srv.URL+"/api/propresenter/connect", "application/json", bytes.NewBufferString(connBody))
	if err != nil {
		t.Fatalf("POST /api/propresenter/connect failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("connect status = %d, want 200", resp.StatusCode)
	}

	waitForState := func(pred func(hub.LiveState) bool, desc string) hub.LiveState {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			s := stateHub.State()
			if pred(s) {
				return s
			}
			time.Sleep(15 * time.Millisecond)
		}
		t.Fatalf("timed out waiting for %s; last state = %+v", desc, stateHub.State())
		return hub.LiveState{}
	}

	got := waitForState(func(s hub.LiveState) bool {
		return s.ProPresenterConnected && s.LyricText == "*Notes* Lyric" && s.ProPresenterSlideUUID == "pp-uuid-1"
	}, "initial ProPresenter notes lyric")
	if got.LyricText != "*Notes* Lyric" {
		t.Fatalf("got LyricText=%q, want *Notes* Lyric", got.LyricText)
	}

	// Toggle useSlideNotesOverride=false via WebSocket -> server must immediately switch LyricText to plain text
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"update_state","payload":{"useSlideNotesOverride":false}}`)); err != nil {
		t.Fatalf("WS write toggle failed: %v", err)
	}
	waitForState(func(s hub.LiveState) bool {
		return !s.UseSlideNotesOverride && s.LyricText == "Plain Lyric"
	}, "fallback to plain text when notes override disabled")

	// Disconnect clears connected flag & slide UUID
	resp, err = http.Post(srv.URL+"/api/propresenter/disconnect", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /api/propresenter/disconnect failed: %v", err)
	}
	_ = resp.Body.Close()
	waitForState(func(s hub.LiveState) bool {
		return !s.ProPresenterConnected && s.ProPresenterSlideUUID == ""
	}, "disconnect state cleanup")
}
