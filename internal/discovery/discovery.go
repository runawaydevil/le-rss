package discovery

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"lerss/internal/domain"
)

type Service struct {
	client *http.Client
}

func NewService() *Service {
	return &Service{
		client: &http.Client{},
	}
}

func (s *Service) FindFeeds(ctx context.Context, targetURL string) ([]domain.FeedCandidate, error) {
	if !strings.HasPrefix(targetURL, "http://") && !strings.HasPrefix(targetURL, "https://") {
		targetURL = "https://" + targetURL
	}

	req, err := http.NewRequestWithContext(ctx, "GET", targetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Le-RSS Discovery Engine/1.0")

	res, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("http error: %d %s", res.StatusCode, res.Status)
	}

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return nil, err
	}

	var candidates []domain.FeedCandidate
	baseURL := res.Request.URL

	// Procuramos nos links do cabecalho se eles se auto-declaram como feed
	doc.Find("link[rel='alternate']").Each(func(i int, sel *goquery.Selection) {
		t, _ := sel.Attr("type")
		if strings.Contains(t, "rss") || strings.Contains(t, "atom") || strings.Contains(t, "json") {
			href, _ := sel.Attr("href")
			title, _ := sel.Attr("title")
			if title == "" {
				title = "Discovered Feed"
			}
			
			if parsedHref, err := url.Parse(href); err == nil {
				resolvedHref := baseURL.ResolveReference(parsedHref).String()
				candidates = append(candidates, domain.FeedCandidate{
					URL:    resolvedHref,
					Format: t,
					Title:  title,
					Score:  10, // Alternates tem o peso oficial maior
				})
			}
		}
	})

	// Heuristica bruta final: a propria URL já podia ser o feed
	if len(candidates) == 0 {
		if strings.HasSuffix(targetURL, ".xml") || strings.HasSuffix(targetURL, ".rss") {
			candidates = append(candidates, domain.FeedCandidate{
				URL:    targetURL,
				Format: "unknown",
				Title:  "Direct Feed Link",
				Score:  5,
			})
		}
	}

	return candidates, nil
}
