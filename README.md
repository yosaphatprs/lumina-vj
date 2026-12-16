# Lumina VJ — Open-Source Church VJ & Kinetic Lyrics Engine

Companion Web VJ & Kinetic Lyrics Engine ringan yang dirancang untuk multimedia gereja.
Dibangun dengan arsitektur **Single Binary** (**Go + Echo** & **Vue 3 + Vite + Tailwind/daisyUI**) sehingga mudah dijalankan oleh relawan multimedia tanpa perlu setup rumit.

## Fitur Utama (MVP)
- **Dual-Deck Video Player + Crossfade & BPM Sync**: Sinkronisasi kecepatan klip dasar (misal 100 BPM) ke tempo lagu live (`playbackRate = targetBPM / baseBPM`) lengkap dengan **Tap Tempo (`Space`)**.
- **Built-in Procedural Ambient**: Latar cahaya/bintang prosedural bawaan sehingga langsung siap dites walau folder `media/` masih kosong.
- **Shaping Mask & One-Shot FX Hits**: Overlay panel vertikal, arch, bars, dan circular ala visual modern + tombol efek sekali tembak (`Q`, `W`, `E`, `R`) untuk *drummer fill* / masuk *chorus*.
- **Retro / Used Kinetic Lyrics**:
  - Animasi muncul per karakter dengan efek patah-patah (`steps(4, end)`), durasi otomatis dibatasi (< 0.45s) agar tidak pernah telat saat ibadah live.
  - Efek pinggiran agak geripis & *film boil* via SVG Filter + font retro miring (*Instrument Serif*) dan mode campuran (*Mix* dengan tanda `*kata*`).
  - Mode *jitter* patah-patah berbasis FPS (6–8 FPS) atau sinkron dengan ketukan BPM.
  - Tombol darurat **Static Mode**, **Clear Lyrics**, dan **Blackout**.
- **ProPresenter 7 Bridge Adapter**: Menarik lirik aktif secara *real-time* dari PC ProPresenter 7 lewat jaringan LAN (mendukung API v7.9+ HTTP Streaming maupun v7.0–7.8 Stage Display WebSocket) tanpa mengganggu output *Stage/Chroma Key* ke PC OBS Livestreaming.

---

## Struktur Proyek
```text
lumina-vj/
├── main.go                     # Server Echo + static /media + WebSocket + API
├── embed_dev.go / embed_prod.go# Mode dev vs single-binary embed frontend/dist
├── internal/
│   ├── hub/                    # WebSocket Hub & state sinkronisasi real-time
│   ├── media/                  # Scanner folder ./media
│   └── adapters/               # Interface LyricAdapter + ProPresenter 7 bridge
├── frontend/                   # Vue 3 + Vite + Vue Router + Tailwind + daisyUI
├── media/                      # Letakkan file video MP4 (1080p) di sini
└── scripts/compress-media.sh   # Script FFmpeg untuk kompres video >200MB
```

---

## Cara Menjalankan (Mode Development)

### Prasyarat
- **Go 1.22+**
- **Node.js 20+**

### 1. Install Dependencies
```bash
go mod tidy
cd frontend && npm install
```

### 2. Jalankan Backend & Frontend (2 Terminal)
Terminal 1 (Backend Go di port `8080`):
```bash
go run .
```

Terminal 2 (Frontend Vite di port `5173`):
```bash
cd frontend && npm run dev
```

### 3. Buka di Browser
- **Dashboard VJ (Laptopmu):** `http://localhost:5173/controller`
- **Output Layar Penuh (LCD / Proyektor / OBS Browser Source):** `http://localhost:5173/output`

---

## Build Single Binary (Siap Distribusikan ke Gereja Lain)
```bash
# Linux / macOS
make build

# Cross-compile untuk Windows (.exe)
make build-win
```
Setelah jadi, cukup salin 1 file `lumina-vj` (atau `lumina-vj.exe`) beserta folder `media/` berisi klip MP4 ke PC/laptop gereja, jalankan, lalu buka `http://localhost:8080/controller` dan `http://localhost:8080/output`.

---

## Menyiapkan Video Background (Penting!)
1. Salin video versi **HD 1080p (.mp4 H.264)** ke folder `media/` (hindari 4K agar dekoder browser tetap ringan saat crossfade).
2. Jika ada klip HD yang ukurannya sangat besar (>200 MB, misal 500–600 MB), jalankan `scripts/compress-media.sh` terlebih dahulu agar tidak *stutter* saat `playbackRate` diubah.
3. **Lisensi Aset**: Jangan pernah meng-commit aset video berbayar/pihak ketiga ke repository GitHub publik. Folder `media/` sudah otomatis diabaikan oleh `.gitignore`.

## Self-Host Font untuk Offline di Gereja
Di `frontend/index.html`, font `Instrument Serif` dan `Plus Jakarta Sans` sementara dimuat dari Google Fonts. Sebelum hari-H ibadah (jika PC/laptop tanpa internet):
1. Unduh file `.woff2` kedua font tersebut ke `frontend/public/fonts/`.
2. Tambahkan `@font-face` di `frontend/src/style.css` dan hapus tag `<link>` Google Fonts di `index.html`.
