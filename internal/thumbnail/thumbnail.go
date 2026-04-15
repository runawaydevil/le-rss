package thumbnail

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"lerss/internal/domain"
)

var fetchClient = &http.Client{Timeout: 25 * time.Second}

// CacheFromURL descarrega a imagem para mediaRoot/thumbnails/{id}.img e actualiza a entrada.
func CacheFromURL(ctx context.Context, mediaRoot string, er domain.EntryRepository, entryID string, imageURL string) {
	if mediaRoot == "" || imageURL == "" {
		return
	}
	dir := filepath.Join(mediaRoot, "thumbnails")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", "LeRSS/1.0")

	resp, err := fetchClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if !strings.HasPrefix(ct, "image/") && ct != "" && ct != "application/octet-stream" {
		return
	}

	ext := ".img"
	switch {
	case strings.Contains(ct, "jpeg"), strings.Contains(ct, "jpg"):
		ext = ".jpg"
	case strings.Contains(ct, "png"):
		ext = ".png"
	case strings.Contains(ct, "webp"):
		ext = ".webp"
	case strings.Contains(ct, "gif"):
		ext = ".gif"
	}

	rel := "thumbnails/" + entryID + ext
	full := filepath.Join(mediaRoot, rel)
	f, err := os.Create(full)
	if err != nil {
		return
	}
	defer f.Close()

	if _, err := io.Copy(f, io.LimitReader(resp.Body, 3<<20)); err != nil {
		_ = os.Remove(full)
		return
	}
	_ = f.Close()

	if err := er.SetThumbnailPath(context.Background(), entryID, rel); err != nil {
		_ = os.Remove(full)
	}
}

// Schedule downloads em background (não bloqueia o poll).
func Schedule(mediaRoot string, er domain.EntryRepository, entries []*domain.Entry) {
	if mediaRoot == "" {
		return
	}
	for _, e := range entries {
		e := e
		if e == nil || e.ImageURL == nil || *e.ImageURL == "" {
			continue
		}
		if e.ThumbnailPath != nil && *e.ThumbnailPath != "" {
			continue
		}
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			CacheFromURL(ctx, mediaRoot, er, e.ID, *e.ImageURL)
		}()
	}
}
