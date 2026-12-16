# HANDOVER NOTE — Lumina VJ (Church VJ & Kinetic Lyrics Engine)

**Last Updated:** 2026-12-15  
**Workspace Path:** `/home/lily/dev/lumina-vj/lumina-vj`  
**Target Live Deadline:** Christmas Eve (`2026-12-24`) & Christmas Day (`2026-12-25`) services

---

## 1. Project Overview & Goal
- **Mission:** Open-source, single-binary companion **Web VJ & Kinetic Lyrics Engine** for churches—bridging the gap between expensive commercial tools (Resolume, ProPresenter subscriptions) and free church software (FreeShow/OpenLP) that lack BPM-synced visuals and kinetic typography.
- **Rollout Plan:** Dogfood during Christmas Eve & Christmas Day services first, then polish and publish publicly under MIT license (`LICENSE` already present) with multi-software lyric adapters (`internal/adapters/adapter.go`).

---

## 2. Church Production Setup & Hard Constraints
### Current Setup
- **PC ProPresenter 7.14.1 (`DESKTOP-VU7L5LT`):** Operated by the lyric operator (standard *next/next* workflow).
  - *Live Output* → HDMI Switcher → Main Stage LCD Screen (also acts as instant 1-button failover).
  - *Stage Output* → PC OBS Livestreaming (chroma-keyed onto live camera feed).
- **PC OBS Livestreaming:** Dedicated to livestreaming; can also be routed to Main Stage LCD via HDMI Switcher.
- **VJ Laptop (Lumina VJ):** Runs Lumina VJ (`/controller` on laptop screen; `/output` either sent directly from VJ Laptop to HDMI Switcher, or opened in Chrome on ProPresenter PC over LAN).

### Critical Constraints (DO NOT VIOLATE)
1. **Zero disruption to OBS Livestream:** Do **NOT** require putting markup (like `*HOLY*`) inside ProPresenter's main slide text (`current.text`), because that text feeds *Stage Output* and would leak onto OBS. Use ProPresenter **Slide Notes** (`current.notes` via `useSlideNotesOverride`) or an in-app override instead.
2. **Zero lag / safe misclick recovery:** Keep kinetic lyric reveals fast (`<= 420–450 ms` total, currently tuned to `<= 310 ms`), with instant slide replacement and **Panic: Static** fallback.
3. **100% Offline reliability:** Church PC/laptop may have no internet during service. Fonts and assets MUST be self-hosted locally before Christmas Eve.
4. **Asset licensing guardrail:** Third-party MP4 clips in `./media/` (50 clips currently present) MUST **NEVER** be committed to git (`.gitignore` excludes `media/*`). Note: directory is not initialized as a git repo yet.
5. **Tech stack:** Keep **Go (Echo)** backend + **Vue 3 (Vite, Vue Router, Tailwind CSS, daisyUI)** frontend. Do **NOT** migrate to React/Next.js.

---

## 3. Confirmed ProPresenter 7.14.1 Environment (Live-Verified 2026-12-15)
- **Confirmed Host/Port tested on LAN:** `192.168.110.148:1025`
- **`GET /version`** verified `200 OK`:
  ```json
  {"name":"DESKTOP-VU7L5LT","platform":"win","os_version":"10.0.26200","host_description":"ProPresenter 7.14.1","api_version":"v1"}
  ```
- **`GET /v1/status/slide`** verified `200 OK`:
  Returns `{"current":{"text":...,"notes":...,"uuid":...},"next":{...}}`.
- **`POST /v1/status/updates`** (body `["status/slide"]`) verified `200 OK`:
  - Sends multi-line JSON objects separated by `\r\n\r\n`.
  - Also emits `{"url":"timer/system_time","data":...}` every ~1s alongside `{"url":"status/slide","data":...}` — parser safely filters out non-`status/slide` URLs.
- **ProPresenter Network Reminder:** Port is configured in **ProPresenter → Settings/Preferences → Network → Enable Network** and must be allowed through Windows Firewall on the ProPresenter PC.

---

## 4. Implemented Codebase & Recent Updates

```text
lumina-vj/
├── main.go                       # newServer(), Echo (:8080), /media, /ws, /api/* (incl. /api/propresenter/test)
├── main_test.go                  # REST + WS + mock ProPresenter integration tests
├── embed_dev.go / embed_prod.go  # Dev stub vs -tags embed single-binary serving frontend/dist
├── Makefile                      # install, dev-backend, dev-frontend, build, build-win
├── scripts/compress-media.sh     # FFmpeg 1080p H.264 compressor (~8-10 Mbps, -an, +faststart)
├── internal/
│   ├── hub/
│   │   ├── hub.go                # LiveState, UpdateState, UpdateStateIf, SetOnPatch, WS hub
│   │   └── hub_test.go           # DefaultState, WS sync, clamps, fx_hit tests
│   ├── media/
│   │   ├── scanner.go            # Scans ./media, prefix category, flags >180 MB (heavyWarn)
│   │   └── scanner_test.go       # Scanner filtering, sorting, category, heavyWarn tests
│   └── adapters/
│       ├── adapter.go            # LyricAdapter interface (extensible for FreeShow/OpenLP)
│       ├── propresenter.go       # v7_http (7.9+) + v7_stagedisplay + SlideStatus + TestConnection
│       └── propresenter_test.go  # Parser, null-safety, notes override toggle, HTTP v1 & /version tests
└── frontend/
    ├── index.html                # Currently still loads Google Fonts CDN (needs self-hosting before D-Day)
    └── src/
        ├── style.css             # Low-latency @keyframes choppyIn (steps(3, start), 0.15s)
        ├── composables/useVjSocket.js
        ├── components/DualDeckPlayer.vue
        ├── components/ShapingOverlay.vue
        ├── components/KineticLyrics.vue
        └── views/
            ├── ControllerView.vue # Includes ProPresenter Bridge, Test /version, Slide Notes Override toggle
            └── OutputView.vue
```

### Completed in Last Session
1. **ProPresenter 7.14.1 Adapter & API Updates:**
   - Extended `parseSlideStatusJSON` to read `current.text`, `current.notes`, and `current.uuid`, with safe `null` guards on `current` and its nested fields (cleanly emits `""` on blank/media-only/Clear slides).
   - Added `useSlideNotesOverride` (default `true`): non-empty `current.notes` overrides `current.text` in Lumina VJ; live toggling via WebSocket immediately re-emits the active slide.
   - Added `adapters.TestConnection` + `POST /api/propresenter/test` (`GET /version` ping) and UI button + inline error/version display in `ControllerView.vue`.
   - Combined `LyricText` + `ProPresenterSlideUUID` updates into one atomic `stateHub.UpdateStateIf` broadcast (eliminating duplicate WS frames).
   - Disabled gzip compression on `streamHTTPv1`'s `http.Transport`.
2. **Kinetic Lyrics Latency Optimization:**
   - Updated `@keyframes choppyIn` (`style.css`) to `0.15s steps(3, start)` starting at `opacity: 0.2` (characters visible immediately on frame 1) and removed per-character `filter: blur(4px)`.
   - Reduced `maxRevealMs` from `420` to `160` (`<= 310 ms` total reveal), changed lyric watcher to `flush: 'post'` (removed `nextTick()` delay), and reduced SVG `seed` boil frequency to every 2nd jitter tick.
3. **Full Go Test Suite & Builds Verified:**
   - `go test -count=1 -v ./...` passes across all 4 packages (`main`, `internal/adapters`, `internal/hub`, `internal/media`).
   - `go test -tags embed -count=1 ./...` passes.
   - `frontend/dist` rebuilt cleanly (`cd frontend && node node_modules/vite/bin/vite.js build`).

---

## 5. Laptop Firewall & LAN Notes (Observed 2026-12-15)
- Laptop `wlan0` IP during testing was `192.168.110.66`.
- Laptop runs `firewalld` with `wlan0` in the `block` zone (`target: %%REJECT%%`). Ports `5173/tcp` (Vite dev) and `8080/tcp` (Go server) must be opened in `firewalld` whenever serving another PC over LAN.
- Remember: `go run .` does **not** auto-reload when `.go` files change—always restart the backend after Go edits.

---

## 6. Remaining Tasks Before Christmas Eve (Priority Order)

### P0 — Must Do Before 24 Dec 2026
1. **Self-Host Fonts for 100% Offline Reliability:**
   - `frontend/index.html` still loads `Instrument Serif` (regular + italic) and `Plus Jakarta Sans` (500, 600, 700) from `fonts.googleapis.com`.
   - Download `.woff2` font files into `frontend/public/fonts/`, add `@font-face` declarations to `frontend/src/style.css`, remove the Google Fonts `<link>` tags in `frontend/index.html`, and rebuild `frontend/dist`.
2. **Compress Oversized `MC - *.mp4` Clips (>180 MB):**
   - 4 clips in `media/` are 546–606 MB (`MC - Freezed.mp4`, `MC - Glow.mp4`, `MC - Intimate Snow.mp4`, `MC - Triangle Clean.mp4`).
   - Transcode them using `./scripts/compress-media.sh` (into 1080p H.264 `~8–10 Mbps`, `-an`, `+faststart`) to prevent stuttering when changing `playbackRate` or crossfading.
3. **D-Day Network & Failover Plan (Avoid Congregation Wi-Fi):**
   - Connect ProPresenter PC ↔ VJ Laptop via **wired Ethernet** (either a small booth gigabit switch or a direct Ethernet cable with static IPs, e.g., `192.168.50.10` / `192.168.50.20`).
   - Run the compiled single binary (`make build` → `./lumina-vj` on `:8080`) on the VJ Laptop and feed `/output` directly from the VJ Laptop into the **HDMI Switcher** (keeps heavy video playback local and eliminates Wi-Fi jitter/congestion).
   - Keep ProPresenter's Live Output on a separate HDMI Switcher input as a 1-button emergency fallback.

### P1 — Nice-to-Have Before / After Christmas
4. **Persist `ppForm` (`host`, `port`, `mode`) in `localStorage`** in `ControllerView.vue` so the VJ doesn't retype the ProPresenter IP after reopening the browser.
5. **In-App Slide Override Table (by `uuid`)** for highlighting specific words (e.g., `*HOLY*`) if the WL/band already uses ProPresenter Slide Notes for stage cues.
6. **Initialize Git Repo** (`git init`) when ready for version control / open-source prep—double-check `media/*` remains ignored before any commit/push.

---

## 7. Quick Commands Reference
```bash
# Run all Go tests (uncached)
go test -count=1 -v ./...
go test -tags embed -count=1 ./...

# Dev mode (2 terminals)
go run .
cd frontend && npm run dev -- --host   # or node node_modules/vite/bin/vite.js --host

# Build single binary (rebuild frontend first)
cd frontend && node node_modules/vite/bin/vite.js build && cd ..
go build -tags embed -ldflags="-s -w" -o lumina-vj .
./lumina-vj

# Windows cross-compile
GOOS=windows GOARCH=amd64 go build -tags embed -ldflags="-s -w" -o lumina-vj.exe .
```
