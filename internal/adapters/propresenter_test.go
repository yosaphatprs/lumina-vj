package adapters

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestParseSlideStatusJSON(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		wantOK   bool
		wantText string
		wantNote string
		wantUUID string
	}{
		{
			name:     "full slide with text, notes, and uuid",
			raw:      `{"current":{"text":"  Malam Kudus\nSunyi senyap  ","notes":" Malam *Kudus*\nSunyi senyap ","uuid":"slide-123"}}`,
			wantOK:   true,
			wantText: "Malam Kudus\nSunyi senyap",
			wantNote: "Malam *Kudus*\nSunyi senyap",
			wantUUID: "slide-123",
		},
		{
			name:     "current is null (blank / clear slide)",
			raw:      `{"current":null,"next":{"text":"Next","notes":"","uuid":"u2"}}`,
			wantOK:   true,
			wantText: "",
			wantNote: "",
			wantUUID: "",
		},
		{
			name:     "current fields are null (media-only slide)",
			raw:      `{"current":{"text":null,"notes":null,"uuid":null}}`,
			wantOK:   true,
			wantText: "",
			wantNote: "",
			wantUUID: "",
		},
		{
			name:     "whitespace-only notes trims to empty",
			raw:      `{"current":{"text":"Holy Forever","notes":"   \n  ","uuid":"u3"}}`,
			wantOK:   true,
			wantText: "Holy Forever",
			wantNote: "",
			wantUUID: "u3",
		},
		{
			name:   "missing current field",
			raw:    `{"next":{"text":"Only next"}}`,
			wantOK: false,
		},
		{
			name:   "invalid json",
			raw:    `{not-json`,
			wantOK: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := parseSlideStatusJSON([]byte(tc.raw))
			if ok != tc.wantOK {
				t.Fatalf("parseSlideStatusJSON() ok = %v, want %v", ok, tc.wantOK)
			}
			if !ok {
				return
			}
			if got.Text != tc.wantText || got.Notes != tc.wantNote || got.UUID != tc.wantUUID {
				t.Fatalf("got %+v, want {Text:%q Notes:%q UUID:%q}", got, tc.wantText, tc.wantNote, tc.wantUUID)
			}
		})
	}
}

func TestResolveLyricAndToggleOverride(t *testing.T) {
	var mu sync.Mutex
	var emitted []string
	var slides []SlideStatus

	mgr := NewProPresenterManager(
		func(text string) {
			mu.Lock()
			emitted = append(emitted, text)
			mu.Unlock()
		},
		func(connected bool, errMsg string) {},
	)
	mgr.SetSlideCallback(func(slide SlideStatus, resolved string) {
		mu.Lock()
		slides = append(slides, slide)
		emitted = append(emitted, resolved)
		mu.Unlock()
	})

	// Default UseSlideNotesOverride must be true.
	cfg := mgr.Config()
	if cfg.UseSlideNotesOverride == nil || !*cfg.UseSlideNotesOverride {
		t.Fatalf("expected default UseSlideNotesOverride=true, got %+v", cfg.UseSlideNotesOverride)
	}

	// Simulate active connection context so live toggle re-emits.
	mgr.mu.Lock()
	mgr.cancel = func() {}
	mgr.mu.Unlock()

	// 1. Slide with notes should emit notes.
	mgr.handleUpdateChunk([]byte(`{"url":"status/slide","data":{"current":{"text":"Holy Forever","notes":"*Holy* Forever","uuid":"uuid-1"}}}`))
	// 2. Toggle override off -> immediately re-emits plain text.
	mgr.SetUseSlideNotesOverride(false)
	// 3. Toggle override back on -> immediately re-emits notes.
	mgr.SetUseSlideNotesOverride(true)
	// 4. Blank/clear slide -> emits empty string safely.
	mgr.handleUpdateChunk([]byte(`{"url":"status/slide","data":{"current":null}}`))
	// 5. Slide without notes falls back to text even when override is enabled.
	mgr.handleUpdateChunk([]byte(`{"url":"status/slide","data":{"current":{"text":"Plain Slide","notes":"","uuid":"uuid-2"}}}`))

	mu.Lock()
	defer mu.Unlock()
	want := []string{"*Holy* Forever", "Holy Forever", "*Holy* Forever", "", "Plain Slide"}
	if len(emitted) != len(want) {
		t.Fatalf("emitted %v, want %v", emitted, want)
	}
	for i := range want {
		if emitted[i] != want[i] {
			t.Fatalf("emitted[%d] = %q, want %q", i, emitted[i], want[i])
		}
	}
	if len(slides) < 1 || slides[0].UUID != "uuid-1" {
		t.Fatalf("expected slide callback with uuid-1, got %+v", slides)
	}
}

func TestTestConnectionAndHTTPv1Stream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/version":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"name":"ProPresenter","api_version":"v1","os_version":"10.0"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/status/slide":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"current":{"text":"Initial Text","notes":"Initial *Note*","uuid":"init-uuid"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/status/updates":
			w.Header().Set("Content-Type", "application/json")
			flusher, _ := w.(http.Flusher)
			_, _ = fmt.Fprint(w, "{\"url\":\"status/slide\",\"data\":{\"current\":null}}\r\n\r\n")
			if flusher != nil {
				flusher.Flush()
			}
			<-r.Context().Done()
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	host, portStr, err := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatalf("SplitHostPort failed: %v", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("Atoi failed: %v", err)
	}

	info, err := TestConnection(context.Background(), host, port)
	if err != nil {
		t.Fatalf("TestConnection failed: %v", err)
	}
	if info["name"] != "ProPresenter" {
		t.Fatalf("unexpected version info: %+v", info)
	}

	var mu sync.Mutex
	var gotLyrics []string
	done := make(chan struct{})

	mgr := NewProPresenterManager(
		func(text string) {
			mu.Lock()
			gotLyrics = append(gotLyrics, text)
			count := len(gotLyrics)
			mu.Unlock()
			if count >= 2 {
				select {
				case <-done:
				default:
					close(done)
				}
			}
		},
		func(connected bool, errMsg string) {},
	)

	mgr.Connect(ProPresenterConfig{
		Host: host,
		Port: port,
		Mode: "v7_http",
	})
	defer mgr.Disconnect()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for HTTP v1 updates, got: %v", gotLyrics)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(gotLyrics) < 2 || gotLyrics[0] != "Initial *Note*" || gotLyrics[1] != "" {
		t.Fatalf("gotLyrics = %v, want [Initial *Note*, \"\"]", gotLyrics)
	}
}
