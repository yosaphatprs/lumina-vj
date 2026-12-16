package media

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	ErrInvalidMediaFile = errors.New("invalid media filename")
	ErrFFmpegMissing    = errors.New("ffmpeg not installed")
)

type ThumbGenerator struct {
	mediaDir  string
	thumbDir  string
	sem       chan struct{}
	mu        sync.Mutex
	fileLocks map[string]*sync.Mutex
	extractFn func(ctx context.Context, srcPath, dstPath string) error
}

func NewThumbGenerator(mediaDir string) *ThumbGenerator {
	return &ThumbGenerator{
		mediaDir:  mediaDir,
		thumbDir:  filepath.Join(mediaDir, ".thumbs"),
		sem:       make(chan struct{}, 3),
		fileLocks: make(map[string]*sync.Mutex),
		extractFn: extractThumbFFmpeg,
	}
}

func (g *ThumbGenerator) lockFor(name string) *sync.Mutex {
	g.mu.Lock()
	defer g.mu.Unlock()
	l, ok := g.fileLocks[name]
	if !ok {
		l = &sync.Mutex{}
		g.fileLocks[name] = l
	}
	return l
}

// EnsureThumb mengembalikan path file JPEG thumbnail yang di-cache di media/.thumbs.
func (g *ThumbGenerator) EnsureThumb(ctx context.Context, filename string) (string, error) {
	if filename == "" || filename != filepath.Base(filename) || strings.ContainsAny(filename, `/\`) {
		return "", ErrInvalidMediaFile
	}
	ext := strings.ToLower(filepath.Ext(filename))
	if !allowedExt[ext] {
		return "", ErrInvalidMediaFile
	}

	srcPath := filepath.Join(g.mediaDir, filename)
	srcInfo, err := os.Stat(srcPath)
	if err != nil {
		return "", err
	}
	if srcInfo.IsDir() {
		return "", ErrInvalidMediaFile
	}

	fl := g.lockFor(filename)
	fl.Lock()
	defer fl.Unlock()

	thumbPath := filepath.Join(g.thumbDir, filename+".jpg")
	if thumbInfo, err := os.Stat(thumbPath); err == nil && thumbInfo.Size() > 0 {
		if !thumbInfo.ModTime().Before(srcInfo.ModTime()) {
			return thumbPath, nil
		}
	}

	if err := os.MkdirAll(g.thumbDir, 0o755); err != nil {
		return "", err
	}

	select {
	case g.sem <- struct{}{}:
		defer func() { <-g.sem }()
	case <-ctx.Done():
		return "", ctx.Err()
	}

	tmpPath := thumbPath + ".tmp.jpg"
	_ = os.Remove(tmpPath)

	extractCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	if err := g.extractFn(extractCtx, srcPath, tmpPath); err != nil {
		_ = os.Remove(tmpPath)
		return "", err
	}

	if err := os.Rename(tmpPath, thumbPath); err != nil {
		_ = os.Remove(tmpPath)
		return "", err
	}

	return thumbPath, nil
}

func extractThumbFFmpeg(ctx context.Context, srcPath, dstPath string) error {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return ErrFFmpegMissing
	}

	for _, seek := range []string{"00:00:01", "00:00:00"} {
		cmd := exec.CommandContext(
			ctx,
			"ffmpeg",
			"-y",
			"-ss", seek,
			"-i", srcPath,
			"-frames:v", "1",
			"-vf", "scale=320:-2",
			"-q:v", "5",
			"-an", "-sn", "-dn",
			dstPath,
		)
		if err := cmd.Run(); err == nil {
			if info, statErr := os.Stat(dstPath); statErr == nil && info.Size() > 0 {
				return nil
			}
		}
	}

	return fmt.Errorf("ffmpeg failed to extract thumbnail for %s", filepath.Base(srcPath))
}
