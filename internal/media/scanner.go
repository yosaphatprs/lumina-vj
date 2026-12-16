package media

import (
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type MediaItem struct {
	Name      string  `json:"name"`
	Filename  string  `json:"filename"`
	Category  string  `json:"category"`
	URL       string  `json:"url"`
	ThumbURL  string  `json:"thumbUrl"`
	SizeBytes int64   `json:"sizeBytes"`
	SizeMB    float64 `json:"sizeMb"`
	HeavyWarn bool    `json:"heavyWarn"`
}

var allowedExt = map[string]bool{
	".mp4":  true,
	".webm": true,
	".mov":  true,
}

func Scan(mediaDir string) ([]MediaItem, error) {
	entries, err := os.ReadDir(mediaDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []MediaItem{}, nil
		}
		return nil, err
	}

	items := make([]MediaItem, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if !allowedExt[ext] {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		rawName := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		category := "General"
		if parts := strings.SplitN(rawName, " - ", 2); len(parts) == 2 && len(parts[0]) <= 8 {
			category = strings.TrimSpace(parts[0])
		}

		sizeMB := float64(info.Size()) / (1024.0 * 1024.0)
		items = append(items, MediaItem{
			Name:      rawName,
			Filename:  entry.Name(),
			Category:  category,
			URL:       "/media/" + url.PathEscape(entry.Name()),
			ThumbURL:  "/api/media/thumb?file=" + url.QueryEscape(entry.Name()),
			SizeBytes: info.Size(),
			SizeMB:    float64(int(sizeMB*10)) / 10.0,
			HeavyWarn: sizeMB > 180.0,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	return items, nil
}
