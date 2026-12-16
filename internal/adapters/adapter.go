package adapters

import "context"

// LyricCallback dipanggil setiap kali adapter menerima perubahan teks slide live.
type LyricCallback func(text string)

// StatusCallback dipanggil ketika status koneksi adapter berubah.
type StatusCallback func(connected bool, errMsg string)

// LyricAdapter adalah antarmuka standar agar mudah menambah dukungan
// FreeShow, OpenLP, EasyWorship, dll. di fase open-source berikutnya.
type LyricAdapter interface {
	Name() string
	Start(ctx context.Context, onLyric LyricCallback, onStatus StatusCallback) error
}
