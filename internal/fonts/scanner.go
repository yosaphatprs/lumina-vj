package fonts

import (
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type FontItem struct {
	Name     string `json:"name"`
	Family   string `json:"family"`
	Filename string `json:"filename"`
	URL      string `json:"url"`
	Format   string `json:"format"` // woff2 | truetype | opentype
	Weight   string `json:"weight"` // e.g. 400, 700, 100 900
	Style    string `json:"style"`  // normal | italic
	SizeKB   int64  `json:"sizeKb"`
}

var allowedFontExt = map[string]string{
	".woff2": "woff2",
	".ttf":   "truetype",
	".otf":   "opentype",
}

func inferStyleAndWeight(rawName string) (style string, weight string) {
	lower := strings.ToLower(rawName)
	style = "normal"
	if strings.Contains(lower, "italic") || strings.Contains(lower, "oblique") {
		style = "italic"
	}

	switch {
	case strings.Contains(lower, "variable") || strings.Contains(lower, "[wght]"):
		weight = "100 900"
	case strings.Contains(lower, "black") || strings.Contains(lower, "heavy"):
		weight = "900"
	case strings.Contains(lower, "extrabold") || strings.Contains(lower, "extra-bold") || strings.Contains(lower, "extra_bold") || strings.Contains(lower, "ultrabold"):
		weight = "800"
	case strings.Contains(lower, "semibold") || strings.Contains(lower, "semi-bold") || strings.Contains(lower, "semi_bold") || strings.Contains(lower, "demibold"):
		weight = "600"
	case strings.Contains(lower, "bold"):
		weight = "700"
	case strings.Contains(lower, "medium"):
		weight = "500"
	case strings.Contains(lower, "extralight") || strings.Contains(lower, "extra-light") || strings.Contains(lower, "ultralight"):
		weight = "200"
	case strings.Contains(lower, "thin") || strings.Contains(lower, "hairline"):
		weight = "100"
	case strings.Contains(lower, "light"):
		weight = "300"
	default:
		weight = "400"
	}
	return style, weight
}

func deriveFamily(rawName string) string {
	family := rawName
	if idx := strings.IndexAny(family, "-["); idx > 0 {
		family = family[:idx]
	}
	family = strings.ReplaceAll(family, "_", " ")
	family = strings.TrimSpace(family)
	if family == "" {
		return rawName
	}
	return family
}

func Scan(fontsDir string) ([]FontItem, error) {
	entries, err := os.ReadDir(fontsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []FontItem{}, nil
		}
		return nil, err
	}

	items := make([]FontItem, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		format, ok := allowedFontExt[ext]
		if !ok {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		rawName := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		style, weight := inferStyleAndWeight(rawName)
		family := deriveFamily(rawName)
		sizeKB := (info.Size() + 1023) / 1024

		items = append(items, FontItem{
			Name:     rawName,
			Family:   family,
			Filename: entry.Name(),
			URL:      "/fonts/" + url.PathEscape(entry.Name()),
			Format:   format,
			Weight:   weight,
			Style:    style,
			SizeKB:   sizeKB,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	return items, nil
}
