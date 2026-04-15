package rssutil

import (
	"regexp"
	"strings"

	"github.com/mmcdole/gofeed"
)

var reImgSrc = regexp.MustCompile(`(?is)<img[^>]+src\s*=\s*["']([^"']+)["']`)

// ItemImageURL devolve o melhor URL de imagem para o item (capa RSS, enclosure imagem, primeiro img no HTML).
func ItemImageURL(item *gofeed.Item) *string {
	if item.Image != nil && strings.TrimSpace(item.Image.URL) != "" {
		u := strings.TrimSpace(item.Image.URL)
		return &u
	}
	for _, e := range item.Enclosures {
		if e == nil || e.URL == "" {
			continue
		}
		if strings.HasPrefix(strings.ToLower(e.Type), "image/") {
			u := strings.TrimSpace(e.URL)
			return &u
		}
	}
	html := item.Content
	if strings.TrimSpace(html) == "" {
		html = item.Description
	}
	if m := reImgSrc.FindStringSubmatch(html); len(m) > 1 {
		u := strings.TrimSpace(m[1])
		if u != "" {
			return &u
		}
	}
	return nil
}
