package hub

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

type LiveState struct {
	// Video Compositor (3-Layer Resolume-style) & BPM
	ActiveVideo     string  `json:"activeVideo"` // L1 Base clip URL ("" = procedural starlight)
	Layer1Opacity   float64 `json:"layer1Opacity"`
	Layer2Video     string  `json:"layer2Video"` // L2 Overlay loop URL
	Layer2Opacity   float64 `json:"layer2Opacity"`
	Layer2Blend     string  `json:"layer2Blend"` // screen | lighten | plus-lighter | overlay | multiply | normal
	Layer3Video     string  `json:"layer3Video"` // L3 FX one-shot URL (play once & clear)
	Layer3Opacity   float64 `json:"layer3Opacity"`
	Layer3Blend     string  `json:"layer3Blend"`
	Layer3TriggerID int     `json:"layer3TriggerId"`
	BaseBPM         float64 `json:"baseBpm"`
	TargetBPM       float64 `json:"targetBpm"`
	CrossfadeMs     int     `json:"crossfadeMs"`
	Dimmer          float64 `json:"dimmer"`
	Blackout        bool    `json:"blackout"`

	// Shaping Overlay / Mask
	MaskStyle   string  `json:"maskStyle"`   // vertical-panels | arch | bars | circular | none
	MaskOpacity float64 `json:"maskOpacity"` // 0.0 - 1.0

	// Kinetic Lyrics
	LyricText         string  `json:"lyricText"`
	LyricVisible      bool    `json:"lyricVisible"`
	LyricStyle        string  `json:"lyricStyle"`        // retro | mix | clean
	LyricReveal       string  `json:"lyricReveal"`       // sequential | random | static
	LyricRevealUnit   string  `json:"lyricRevealUnit"`   // letter | word | line
	LyricAnimation      string  `json:"lyricAnimation"`      // choppy | fade | slide-up | zoom | blur | typewriter
	LyricAnimSpeed      float64 `json:"lyricAnimSpeed"`      // 0.15 - 3.0 (1.0 = default low-latency)
	LyricExitTransition string  `json:"lyricExitTransition"` // cut | push-up | recede | crossfade
	LyricDriftMode      string  `json:"lyricDriftMode"`      // off | zoom-out | zoom-in
	LyricDriftAmount    float64 `json:"lyricDriftAmount"`    // 0.02 - 0.25
	LyricTriggerID      int     `json:"lyricTriggerId"`      // increments on every slide trigger (even same text)
	LyricUsedEffect   bool    `json:"lyricUsedEffect"`   // toggle SVG roughen/grit texture
	LyricJitterMode   string  `json:"lyricJitterMode"`   // fps | bpm | shake | off
	LyricJitterFPS    int     `json:"lyricJitterFps"`    // 3 - 12
	LyricJitterAmp    float64 `json:"lyricJitterAmp"`    // 0.5 - 16.0 px displacement amplitude
	LyricShakeSpeed   float64 `json:"lyricShakeSpeed"`   // 0.2 - 3.0x camera shake speed
	LyricScale        float64 `json:"lyricScale"`        // 0.6 - 1.5
	LyricMainFont     string  `json:"lyricMainFont"`     // CSS font-family name from /api/fonts ("" = system fallback)
	LyricAccentFont   string  `json:"lyricAccentFont"`   // CSS font-family for *accent* words / retro
	LyricMainItalic     bool    `json:"lyricMainItalic"`     // italic toggle for main font
	LyricMainWeight     int     `json:"lyricMainWeight"`     // 100 - 900
	LyricAccentItalic   bool    `json:"lyricAccentItalic"`   // italic toggle for accent font
	LyricAccentWeight   int     `json:"lyricAccentWeight"`   // 100 - 900
	LyricUppercase      bool    `json:"lyricUppercase"`      // force uppercase transform
	LyricBgMode         string  `json:"lyricBgMode"`         // none | solid | glass
	LyricBgOpacity      float64 `json:"lyricBgOpacity"`      // 0.05 - 0.90
	LyricBgBlur         int     `json:"lyricBgBlur"`         // 0 - 36 px
	LyricBgRadius       int     `json:"lyricBgRadius"`       // 0 - 40 px

	// Adapter status & ProPresenter options
	ProPresenterConnected bool   `json:"proPresenterConnected"`
	ProPresenterError     string `json:"proPresenterError"`
	ProPresenterSlideUUID string `json:"proPresenterSlideUuid"`
	ProPresenterNextText  string `json:"proPresenterNextText"`
	UseSlideNotesOverride bool   `json:"useSlideNotesOverride"`
}

func DefaultState() LiveState {
	return LiveState{
		ActiveVideo:           "",
		Layer1Opacity:         1.0,
		Layer2Video:           "",
		Layer2Opacity:         0.75,
		Layer2Blend:           "screen",
		Layer3Video:           "",
		Layer3Opacity:         1.0,
		Layer3Blend:           "screen",
		Layer3TriggerID:       0,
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
		LyricRevealUnit:       "letter",
		LyricAnimation:        "choppy",
		LyricAnimSpeed:        1.0,
		LyricExitTransition:   "cut",
		LyricDriftMode:        "off",
		LyricDriftAmount:      0.10,
		LyricTriggerID:        0,
		LyricUsedEffect:       true,
		LyricJitterMode:       "fps",
		LyricJitterFPS:        7,
		LyricJitterAmp:        3.0,
		LyricShakeSpeed:       1.0,
		LyricScale:            1.0,
		LyricMainFont:         "",
		LyricAccentFont:       "",
		LyricMainItalic:       false,
		LyricMainWeight:       600,
		LyricAccentItalic:     true,
		LyricAccentWeight:     400,
		LyricUppercase:        false,
		LyricBgMode:           "none",
		LyricBgOpacity:        0.38,
		LyricBgBlur:           16,
		LyricBgRadius:         20,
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
	if h.state.LyricJitterAmp <= 0 {
		h.state.LyricJitterAmp = 3.0
	} else {
		h.state.LyricJitterAmp = clampFloat(h.state.LyricJitterAmp, 0.5, 16.0)
	}
	if h.state.LyricShakeSpeed <= 0 {
		h.state.LyricShakeSpeed = 1.0
	} else {
		h.state.LyricShakeSpeed = clampFloat(h.state.LyricShakeSpeed, 0.2, 3.0)
	}
	if !isValidJitterMode(h.state.LyricJitterMode) {
		h.state.LyricJitterMode = "off"
	}
	h.state.Layer1Opacity = clampFloat(h.state.Layer1Opacity, 0, 1)
	h.state.Layer2Opacity = clampFloat(h.state.Layer2Opacity, 0, 1)
	h.state.Layer3Opacity = clampFloat(h.state.Layer3Opacity, 0, 1)
	h.state.LyricMainWeight = clampInt(h.state.LyricMainWeight, 100, 900)
	h.state.LyricAccentWeight = clampInt(h.state.LyricAccentWeight, 100, 900)
	if !isValidBlend(h.state.Layer2Blend) {
		h.state.Layer2Blend = "screen"
	}
	if !isValidBlend(h.state.Layer3Blend) {
		h.state.Layer3Blend = "screen"
	}
	if !isValidRevealUnit(h.state.LyricRevealUnit) {
		h.state.LyricRevealUnit = "letter"
	}
	if !isValidAnimation(h.state.LyricAnimation) {
		h.state.LyricAnimation = "choppy"
	}
	if h.state.LyricAnimSpeed <= 0 {
		h.state.LyricAnimSpeed = 1.0
	} else {
		h.state.LyricAnimSpeed = clampFloat(h.state.LyricAnimSpeed, 0.15, 3.0)
	}
	if !isValidExitTransition(h.state.LyricExitTransition) {
		h.state.LyricExitTransition = "cut"
	}
	if !isValidDriftMode(h.state.LyricDriftMode) {
		h.state.LyricDriftMode = "off"
	}
	if h.state.LyricDriftAmount <= 0 {
		h.state.LyricDriftAmount = 0.10
	} else {
		h.state.LyricDriftAmount = clampFloat(h.state.LyricDriftAmount, 0.02, 0.25)
	}
	if !isValidBgMode(h.state.LyricBgMode) {
		h.state.LyricBgMode = "none"
	}
	if h.state.LyricBgOpacity <= 0 {
		h.state.LyricBgOpacity = 0.38
	} else {
		h.state.LyricBgOpacity = clampFloat(h.state.LyricBgOpacity, 0.05, 0.90)
	}
	h.state.LyricBgBlur = clampInt(h.state.LyricBgBlur, 0, 36)
	h.state.LyricBgRadius = clampInt(h.state.LyricBgRadius, 0, 40)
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

func clampFloat(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func clampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func isValidBlend(b string) bool {
	switch b {
	case "normal", "screen", "lighten", "plus-lighter", "overlay", "multiply", "color-dodge", "hard-light":
		return true
	default:
		return false
	}
}

func isValidJitterMode(m string) bool {
	switch m {
	case "off", "fps", "bpm", "shake":
		return true
	default:
		return false
	}
}

func isValidRevealUnit(u string) bool {
	switch u {
	case "letter", "word", "line":
		return true
	default:
		return false
	}
}

func isValidAnimation(a string) bool {
	switch a {
	case "choppy", "fade", "slide-up", "zoom", "blur", "typewriter":
		return true
	default:
		return false
	}
}

func isValidExitTransition(t string) bool {
	switch t {
	case "cut", "push-up", "recede", "crossfade":
		return true
	default:
		return false
	}
}

func isValidDriftMode(m string) bool {
	switch m {
	case "off", "zoom-out", "zoom-in":
		return true
	default:
		return false
	}
}

func isValidBgMode(m string) bool {
	switch m {
	case "none", "solid", "glass":
		return true
	default:
		return false
	}
}
