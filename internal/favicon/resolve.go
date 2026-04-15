package favicon

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

var client = &http.Client{Timeout: 8 * time.Second}

// ResolveFromPage obtém um URL absoluto de favicon a partir da página do site.
func ResolveFromPage(ctx context.Context, siteURL string) string {
	if siteURL == "" {
		return ""
	}
	base, err := url.Parse(siteURL)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return ""
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, siteURL, nil)
	if err != nil {
		return tryDefaultIcon(base)
	}
	req.Header.Set("User-Agent", "LeRSS/1.0 (+https://github.com)")

	resp, err := client.Do(req)
	if err != nil {
		return tryDefaultIcon(base)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return tryDefaultIcon(base)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return tryDefaultIcon(base)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return tryDefaultIcon(base)
	}
	var href string
	doc.Find(`link[rel~="icon"], link[rel="shortcut icon"]`).Each(func(i int, s *goquery.Selection) {
		if href != "" {
			return
		}
		if h, ok := s.Attr("href"); ok && h != "" {
			href = strings.TrimSpace(h)
		}
	})
	if href == "" {
		return tryDefaultIcon(base)
	}
	u, err := base.Parse(href)
	if err != nil || u.Scheme == "" {
		return tryDefaultIcon(base)
	}
	if u.Scheme != "data" && u.Host == "" {
		return tryDefaultIcon(base)
	}
	return u.String()
}

func tryDefaultIcon(base *url.URL) string {
	u := *base
	u.Path = "/favicon.ico"
	u.RawQuery = ""
	return u.String()
}
