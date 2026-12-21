package adapters

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type ProPresenterConfig struct {
	Host                  string `json:"host"`
	Port                  int    `json:"port"`
	Mode                  string `json:"mode"`                  // "v7_http" (v7.9+) | "v7_stagedisplay" (v7.0-7.8)
	Password              string `json:"password"`              // dipakai oleh mode v7_stagedisplay
	UseSlideNotesOverride *bool  `json:"useSlideNotesOverride"` // default true: prioritaskan current.notes jika tidak kosong
}

// SlideStatus menyimpan snapshot slide aktif dari ProPresenter HTTP API v1.
type SlideStatus struct {
	Text     string `json:"text"`
	Notes    string `json:"notes"`
	UUID     string `json:"uuid"`
	NextText string `json:"nextText,omitempty"`
}

// SlideCallback dipanggil setiap kali slide aktif berubah (membawa metadata penuh & teks lirik final).
type SlideCallback func(slide SlideStatus, resolvedLyric string)

type ProPresenterManager struct {
	mu                    sync.Mutex
	cancel                context.CancelFunc
	cfg                   ProPresenterConfig
	useSlideNotesOverride bool
	hasLastSlide          bool
	lastSlide             SlideStatus
	onLyric               LyricCallback
	onSlide               SlideCallback
	onStatus              StatusCallback
}

func NewProPresenterManager(onLyric LyricCallback, onStatus StatusCallback) *ProPresenterManager {
	defaultNotesOverride := true
	return &ProPresenterManager{
		cfg: ProPresenterConfig{
			Host:                  "192.168.50.10",
			Port:                  1025,
			Mode:                  "v7_http",
			UseSlideNotesOverride: &defaultNotesOverride,
		},
		useSlideNotesOverride: true,
		onLyric:               onLyric,
		onStatus:              onStatus,
	}
}

// SetSlideCallback mendaftarkan callback opsional untuk menerima SlideStatus penuh (termasuk uuid & notes).
func (m *ProPresenterManager) SetSlideCallback(cb SlideCallback) {
	m.mu.Lock()
	m.onSlide = cb
	m.mu.Unlock()
}

func (m *ProPresenterManager) Connect(cfg ProPresenterConfig) {
	m.Disconnect()

	if cfg.Host == "" {
		cfg.Host = "192.168.50.10"
	}
	if cfg.Port <= 0 {
		cfg.Port = 1025
	}
	if cfg.Mode == "" {
		cfg.Mode = "v7_http"
	}

	notesOverride := true
	if cfg.UseSlideNotesOverride != nil {
		notesOverride = *cfg.UseSlideNotesOverride
	}
	cfg.UseSlideNotesOverride = &notesOverride

	ctx, cancel := context.WithCancel(context.Background())
	m.mu.Lock()
	m.cancel = cancel
	m.cfg = cfg
	m.useSlideNotesOverride = notesOverride
	m.hasLastSlide = false
	m.lastSlide = SlideStatus{}
	m.mu.Unlock()

	go m.runLoop(ctx, cfg)
}

func (m *ProPresenterManager) Disconnect() {
	m.mu.Lock()
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	m.hasLastSlide = false
	m.lastSlide = SlideStatus{}
	m.mu.Unlock()
	m.onStatus(false, "")
}

func (m *ProPresenterManager) Config() ProPresenterConfig {
	m.mu.Lock()
	defer m.mu.Unlock()
	cfg := m.cfg
	override := m.useSlideNotesOverride
	cfg.UseSlideNotesOverride = &override
	return cfg
}

// SetUseSlideNotesOverride mengubah mode override notes secara live dan langsung me-render ulang slide aktif jika ada.
func (m *ProPresenterManager) SetUseSlideNotesOverride(enabled bool) {
	m.mu.Lock()
	changed := m.useSlideNotesOverride != enabled
	m.useSlideNotesOverride = enabled
	m.cfg.UseSlideNotesOverride = &enabled
	shouldReemit := changed && m.cancel != nil && m.hasLastSlide
	slide := m.lastSlide
	onLyric := m.onLyric
	m.mu.Unlock()

	if shouldReemit && onLyric != nil {
		onLyric(resolveLyric(slide, enabled))
	}
}

// TestConnection melakukan ping cepat ke GET /version milik ProPresenter 7.9+ HTTP API v1.
func TestConnection(ctx context.Context, host string, port int) (map[string]any, error) {
	if strings.TrimSpace(host) == "" {
		host = "127.0.0.1"
	}
	if port <= 0 {
		port = 1025
	}

	versionURL := fmt.Sprintf("http://%s:%d/version", strings.TrimSpace(host), port)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, versionURL, nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d dari ProPresenter /version", resp.StatusCode)
	}

	var info map[string]any
	if err := json.Unmarshal(body, &info); err != nil {
		return nil, fmt.Errorf("respons /version bukan JSON valid: %w", err)
	}
	return info, nil
}

func (m *ProPresenterManager) runLoop(ctx context.Context, cfg ProPresenterConfig) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		var err error
		if cfg.Mode == "v7_stagedisplay" {
			err = m.streamStageDisplayWS(ctx, cfg)
		} else {
			err = m.streamHTTPv1(ctx, cfg)
		}

		if ctx.Err() != nil {
			return
		}

		errMsg := "terputus"
		if err != nil {
			errMsg = err.Error()
		}
		log.Printf("[propresenter] disconnected (%s): %s — retry in 3s", cfg.Mode, errMsg)
		m.onStatus(false, errMsg)

		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}

// streamHTTPv1 untuk ProPresenter 7.9+ menggunakan /v1/status/slide & /v1/status/updates
func (m *ProPresenterManager) streamHTTPv1(ctx context.Context, cfg ProPresenterConfig) error {
	baseURL := fmt.Sprintf("http://%s:%d", cfg.Host, cfg.Port)
	transport := &http.Transport{
		DisableCompression: true,
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{Timeout: 0, Transport: transport}

	// 1. Ambil state awal
	initReq, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/v1/status/slide", nil)
	if err != nil {
		return err
	}
	initClient := &http.Client{Timeout: 5 * time.Second, Transport: transport}
	if resp, err := initClient.Do(initReq); err == nil {
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if slide, ok := parseSlideStatusJSON(body); ok {
			m.applySlideStatus(slide)
		}
	}

	// 2. Buka chunked stream updates
	reqBody := bytes.NewBufferString(`["status/slide"]`)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/v1/status/updates", reqBody)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d dari ProPresenter", resp.StatusCode)
	}

	m.onStatus(true, "")
	log.Printf("[propresenter] connected via HTTP v1 (%s)", baseURL)

	reader := bufio.NewReader(resp.Body)
	var buf bytes.Buffer

	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			trimmed := bytes.TrimSpace(line)
			if len(trimmed) == 0 {
				// Delimiter antar chunk JSON
				if buf.Len() > 0 {
					m.handleUpdateChunk(buf.Bytes())
					buf.Reset()
				}
			} else {
				buf.Write(trimmed)
			}
		}
		if err != nil {
			return err
		}
	}
}

func (m *ProPresenterManager) handleUpdateChunk(data []byte) {
	// ProPresenter /v1/status/updates mengirim {"url":"status/slide","data":{"current":{"text":"...","notes":"...","uuid":"..."},...}}
	var wrapper struct {
		URL  string          `json:"url"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(data, &wrapper); err == nil && len(wrapper.Data) > 0 {
		if wrapper.URL != "" && wrapper.URL != "status/slide" {
			return
		}
		if slide, ok := parseSlideStatusJSON(wrapper.Data); ok {
			m.applySlideStatus(slide)
			return
		}
	}
	if slide, ok := parseSlideStatusJSON(data); ok {
		m.applySlideStatus(slide)
	}
}

func (m *ProPresenterManager) applySlideStatus(slide SlideStatus) {
	m.mu.Lock()
	m.hasLastSlide = true
	m.lastSlide = slide
	useNotes := m.useSlideNotesOverride
	onLyric := m.onLyric
	onSlide := m.onSlide
	m.mu.Unlock()

	resolved := resolveLyric(slide, useNotes)
	if onSlide != nil {
		onSlide(slide, resolved)
		return
	}
	if onLyric != nil {
		onLyric(resolved)
	}
}

func resolveLyric(slide SlideStatus, useNotesOverride bool) string {
	if useNotesOverride && slide.Notes != "" {
		return slide.Notes
	}
	return slide.Text
}

func parseSlideStatusJSON(raw []byte) (SlideStatus, bool) {
	var envelope struct {
		Current json.RawMessage `json:"current"`
		Next    json.RawMessage `json:"next"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return SlideStatus{}, false
	}

	var status SlideStatus
	trimmedNext := bytes.TrimSpace(envelope.Next)
	if len(trimmedNext) > 0 && !bytes.Equal(trimmedNext, []byte("null")) {
		var nxt struct {
			Text  *string `json:"text"`
			Notes *string `json:"notes"`
		}
		if err := json.Unmarshal(trimmedNext, &nxt); err == nil {
			if nxt.Text != nil {
				status.NextText = strings.TrimSpace(*nxt.Text)
			} else if nxt.Notes != nil {
				status.NextText = strings.TrimSpace(*nxt.Notes)
			}
		}
	}

	trimmedCurrent := bytes.TrimSpace(envelope.Current)
	if len(trimmedCurrent) == 0 {
		return SlideStatus{}, false
	}
	// Slide kosong, media-only, atau setelah Clear Slide mengirim {"current": null}
	if bytes.Equal(trimmedCurrent, []byte("null")) {
		return status, true
	}

	var cur struct {
		Text  *string `json:"text"`
		Notes *string `json:"notes"`
		UUID  *string `json:"uuid"`
	}
	if err := json.Unmarshal(trimmedCurrent, &cur); err != nil {
		return SlideStatus{}, false
	}

	if cur.Text != nil {
		status.Text = strings.TrimSpace(*cur.Text)
	}
	if cur.Notes != nil {
		status.Notes = strings.TrimSpace(*cur.Notes)
	}
	if cur.UUID != nil {
		status.UUID = strings.TrimSpace(*cur.UUID)
	}
	return status, true
}

// streamStageDisplayWS untuk ProPresenter 7.0 - 7.8 via ws://<host>:<port>/stagedisplay
func (m *ProPresenterManager) streamStageDisplayWS(ctx context.Context, cfg ProPresenterConfig) error {
	wsURL := fmt.Sprintf("ws://%s:%d/stagedisplay", cfg.Host, cfg.Port)
	dialer := websocket.Dialer{HandshakeTimeout: 5 * time.Second}
	conn, _, err := dialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return err
	}
	defer conn.Close()

	// Tutup koneksi saat context dibatalkan
	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()

	authPayload := map[string]any{
		"pwd": cfg.Password,
		"ptl": 610,
		"acn": "ath",
	}
	if err := conn.WriteJSON(authPayload); err != nil {
		return err
	}

	m.onStatus(true, "")
	log.Printf("[propresenter] connected via StageDisplay WS (%s)", wsURL)

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return err
		}

		var packet struct {
			Acn string `json:"acn"`
			Ary []struct {
				Acn string `json:"acn"`
				Txt string `json:"txt"`
			} `json:"ary"`
		}
		if err := json.Unmarshal(msg, &packet); err != nil {
			continue
		}
		if packet.Acn == "fv" {
			for _, item := range packet.Ary {
				if item.Acn == "cs" {
					m.applySlideStatus(SlideStatus{Text: strings.TrimSpace(item.Txt)})
					break
				}
			}
		}
	}
}
