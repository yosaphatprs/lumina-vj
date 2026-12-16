package media

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestScanMissingDir(t *testing.T) {
	items, err := Scan(filepath.Join(t.TempDir(), "missing"))
	if err != nil {
		t.Fatalf("expected nil error for missing dir, got %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected 0 items, got %d", len(items))
	}
}

func TestScanFiltersCategorizesSortsAndFlagsHeavy(t *testing.T) {
	dir := t.TempDir()

	// Ignored files & subdirectory
	if err := os.Mkdir(filepath.Join(dir, "subdir"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, ignored := range []string{".gitkeep", "notes.txt", "cover.jpg"} {
		if err := os.WriteFile(filepath.Join(dir, ignored), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Valid clips
	files := []struct {
		name string
		size int64
	}{
		{"CMT - Berry.mp4", 10 * 1024 * 1024},
		{"alpha.MOV", 1024 * 1024},
		{"LongPrefixName - Clip.webm", 2 * 1024 * 1024},
		{"MC - Heavy Clip.mp4", 190 * 1024 * 1024},
	}

	for _, f := range files {
		p := filepath.Join(dir, f.name)
		fh, err := os.Create(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := fh.Truncate(f.size); err != nil {
			_ = fh.Close()
			t.Fatal(err)
		}
		_ = fh.Close()
	}

	items, err := Scan(dir)
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	if len(items) != 4 {
		t.Fatalf("got %d items, want 4: %+v", len(items), items)
	}

	// Sorted case-insensitively by Name: alpha, CMT - Berry, LongPrefixName - Clip, MC - Heavy Clip
	if items[0].Name != "alpha" || items[0].Category != "General" || items[0].HeavyWarn {
		t.Fatalf("unexpected items[0]: %+v", items[0])
	}
	if items[1].Name != "CMT - Berry" || items[1].Category != "CMT" || items[1].URL != "/media/CMT%20-%20Berry.mp4" || items[1].ThumbURL != "/api/media/thumb?file=CMT+-+Berry.mp4" {
		t.Fatalf("unexpected items[1]: %+v", items[1])
	}
	if items[2].Name != "LongPrefixName - Clip" || items[2].Category != "General" {
		t.Fatalf("unexpected items[2]: %+v", items[2])
	}
	if items[3].Name != "MC - Heavy Clip" || items[3].Category != "MC" || !items[3].HeavyWarn || items[3].SizeMB != 190.0 {
		t.Fatalf("unexpected items[3]: %+v", items[3])
	}
}

func TestThumbGeneratorValidationAndCache(t *testing.T) {
	dir := t.TempDir()
	clip := filepath.Join(dir, "GP - Rise.mp4")
	if err := os.WriteFile(clip, []byte("mp4data"), 0o644); err != nil {
		t.Fatal(err)
	}

	gen := NewThumbGenerator(dir)
	calls := 0
	gen.extractFn = func(ctx context.Context, srcPath, dstPath string) error {
		calls++
		return os.WriteFile(dstPath, []byte("jpeg-bytes"), 0o644)
	}

	// Path traversal / invalid extension must fail
	for _, bad := range []string{"", "../secret.mp4", "sub/a.mp4", "notes.txt"} {
		if _, err := gen.EnsureThumb(context.Background(), bad); !errors.Is(err, ErrInvalidMediaFile) {
			t.Fatalf("EnsureThumb(%q) err = %v, want ErrInvalidMediaFile", bad, err)
		}
	}

	// Missing file returns os.ErrNotExist
	if _, err := gen.EnsureThumb(context.Background(), "missing.mp4"); !os.IsNotExist(err) {
		t.Fatalf("EnsureThumb(missing.mp4) err = %v, want NotExist", err)
	}

	// First call extracts, second call uses disk cache
	p1, err := gen.EnsureThumb(context.Background(), "GP - Rise.mp4")
	if err != nil {
		t.Fatalf("first EnsureThumb failed: %v", err)
	}
	p2, err := gen.EnsureThumb(context.Background(), "GP - Rise.mp4")
	if err != nil {
		t.Fatalf("second EnsureThumb failed: %v", err)
	}
	if p1 != p2 || calls != 1 {
		t.Fatalf("expected cached thumb path %q with calls=1, got %q with calls=%d", p1, p2, calls)
	}
}
