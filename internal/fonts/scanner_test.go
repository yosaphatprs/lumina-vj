package fonts

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanMissingDirReturnsEmpty(t *testing.T) {
	items, err := Scan(filepath.Join(t.TempDir(), "does-not-exist"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected 0 items, got %d", len(items))
	}
}

func TestScanFiltersSortsAndParsesMetadata(t *testing.T) {
	dir := t.TempDir()
	files := []string{
		"InstrumentSerif-Italic.woff2",
		"PlusJakartaSans-Bold.ttf",
		"MyFont.otf",
		"readme.txt",
		"ignored.woff",
	}
	for _, name := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("fontdata"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "subdir.ttf"), 0o755); err != nil {
		t.Fatal(err)
	}

	items, err := Scan(dir)
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 font items, got %d: %+v", len(items), items)
	}

	// Sorted alphabetically
	if items[0].Filename != "InstrumentSerif-Italic.woff2" || items[0].Style != "italic" || items[0].Format != "woff2" || items[0].Family != "InstrumentSerif" {
		t.Fatalf("unexpected item[0]: %+v", items[0])
	}
	if items[1].Filename != "MyFont.otf" || items[1].Style != "normal" || items[1].Weight != "400" || items[1].Format != "opentype" {
		t.Fatalf("unexpected item[1]: %+v", items[1])
	}
	if items[2].Filename != "PlusJakartaSans-Bold.ttf" || items[2].Weight != "700" || items[2].Format != "truetype" || items[2].URL != "/fonts/PlusJakartaSans-Bold.ttf" {
		t.Fatalf("unexpected item[2]: %+v", items[2])
	}
}
