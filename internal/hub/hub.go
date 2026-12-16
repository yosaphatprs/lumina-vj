package hub

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

type LiveState struct {
	// Video & BPM
	ActiveVideo string  `json:"activeVideo"`
	BaseBPM     float64 `json:"baseBpm"`
	TargetBPM   float64 `json:"targetBpm"`
	CrossfadeMs int     `json:"crossfadeMs"`
	Dimmer      float64 `json:"dimmer"`
	Blackout    bool    `json:"blackout"`

	// Shaping Overlay / Mask
	MaskStyle   string  `json:"maskStyle"`   // vertical-panels | arch | bars | circular | none
	MaskOpacity float64 `json:"maskOpacity"` // 0.0 - 1.0

	// Kinetic Lyrics
	LyricText       string  `json:"lyricText"`
	LyricVisible    bool    `json:"lyricVisible"`
	LyricStyle      string  `json:"lyricStyle"`      // retro | mix | clean
	LyricReveal     string  `json:"lyricReveal"`     // sequential | random | static
	LyricUsedEffect bool    `json:"lyricUsedEffect"` // toggle SVG roughen/grit texture
	LyricJitterMode string  `json:"lyricJitterMode"` // fps | bpm | off
	LyricJitterFPS  int     `json:"lyricJitterFps"`  // 3 - 12
	LyricScale      float64 `json:"lyricScale"`      // 0.6 - 1.5

	// Adapter status & ProPresenter options
	ProPresenterConnected bool   `json:"proPresenterConnected"`
	ProPresenterError     string `json:"proPresenterError"`
	ProPresenterSlideUUID string `json:"proPresenterSlideUuid"`
	UseSlideNotesOverride bool   `json:"useSlideNotesOverride"`
}

func DefaultState() LiveState {
	return LiveState{
		ActiveVideo:           "",
		BaseBPM:               100,
		TargetBPM:             100,
		CrossfadeMs:           800,
		Dimmer:                0.85,
		Blackout:              false,
		MaskStyle:             "vertical-panels",
		MaskOpacity:           0.72,
		LyricText:             "Malam *Kudus* sunyi senyap\nDunia terlelap",
		LyricVisible:          true,
		LyricStyle:            "retro",
		LyricReveal:           "sequential",
		LyricUsedEffect:       true,
		LyricJitterMode:       "fps",
		LyricJitterFPS:        7,
		LyricScale:            1.0,
		UseSlideNotesOverride: true,
	}
}

type Envelope struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type client struct {
	conn *websocket.Conn
	send chan []byte
}

type Hub struct {
	mu      sync.RWMutex
	clients map[*client]bool
	state   LiveState
	onPatch func(LiveState)
}

func New() *Hub {
	return &Hub{
		clients: make(map[*client]bool),
		state:   DefaultState(),
	}
}

// SetOnPatch mendaftarkan listener yang dipanggil setelah client mengirim patch state via WebSocket.
func (h *Hub) SetOnPatch(fn func(LiveState)) {
	h.mu.Lock()
	h.onPatch = fn
	h.mu.Unlock()
}

func (h *Hub) State() LiveState {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.state
}

func (h *Hub) UpdateState(fn func(s *LiveState)) {
	h.mu.Lock()
	fn(&h.state)
	snapshot := h.state
	h.mu.Unlock()

	h.broadcastEnvelope("state_sync", snapshot)
}

// UpdateStateIf memperbarui state dan hanya melakukan broadcast WS jika fn mengembalikan true.
func (h *Hub) UpdateStateIf(fn func(s *LiveState) bool) {
	h.mu.Lock()
	changed := fn(&h.state)
	snapshot := h.state
	h.mu.Unlock()

	if changed {
		h.broadcastEnvelope("state_sync", snapshot)
	}
}

func (h *Hub) BroadcastFX(payload json.RawMessage) {
	h.broadcastRaw(Envelope{
		Type:    "fx_hit",
		Payload: payload,
	})
}

func (h *Hub) ServeWS(conn *websocket.Conn) {
	c := &client{
		conn: conn,
		send: make(chan []byte, 32),
	}

	h.mu.Lock()
	h.clients[c] = true
	initial := h.state
	h.mu.Unlock()

	// Kirim state awal begitu terkoneksi
	if data, err := marshalEnvelope("state_sync", initial); err == nil {
		c.send <- data
	}

	go h.writePump(c)
	h.readPump(c)
}

func (h *Hub) readPump(c *client) {
	defer func() {
		h.mu.Lock()
		delete(h.clients, c)
		h.mu.Unlock()
		close(c.send)
		_ = c.conn.Close()
	}()

	for {
		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			return
		}

		var env Envelope
		if err := json.Unmarshal(msg, &env); err != nil {
			continue
		}

		switch env.Type {
		case "update_state":
			h.applyPatch(env.Payload)
		case "fx_hit":
			h.BroadcastFX(env.Payload)
		}
	}
}

func (h *Hub) writePump(c *client) {
	for msg := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			return
		}
	}
}

func (h *Hub) applyPatch(raw json.RawMessage) {
	h.mu.Lock()
	// Unmarshal partial JSON langsung ke struct yang sudah terisi nilai sebelumnya
	if err := json.Unmarshal(raw, &h.state); err != nil {
		log.Printf("[hub] invalid state patch: %v", err)
		h.mu.Unlock()
		return
	}
	// Safety clamps
	if h.state.BaseBPM < 20 {
		h.state.BaseBPM = 100
	}
	if h.state.TargetBPM < 20 {
		h.state.TargetBPM = 20
	}
	if h.state.TargetBPM > 300 {
		h.state.TargetBPM = 300
	}
	if h.state.LyricJitterFPS < 2 {
		h.state.LyricJitterFPS = 2
	}
	if h.state.LyricJitterFPS > 15 {
		h.state.LyricJitterFPS = 15
	}
	snapshot := h.state
	onPatch := h.onPatch
	h.mu.Unlock()

	h.broadcastEnvelope("state_sync", snapshot)
	if onPatch != nil {
		onPatch(snapshot)
	}
}

func (h *Hub) broadcastEnvelope(msgType string, payload any) {
	data, err := marshalEnvelope(msgType, payload)
	if err != nil {
		return
	}
	h.sendAll(data)
}

func (h *Hub) broadcastRaw(env Envelope) {
	data, err := json.Marshal(env)
	if err != nil {
		return
	}
	h.sendAll(data)
}

func (h *Hub) sendAll(data []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		select {
		case c.send <- data:
		default:
			// Drop frame untuk client lambat agar tidak memblokir client lain
		}
	}
}

func marshalEnvelope(msgType string, payload any) ([]byte, error) {
	p, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return json.Marshal(Envelope{
		Type:    msgType,
		Payload: p,
	})
}
