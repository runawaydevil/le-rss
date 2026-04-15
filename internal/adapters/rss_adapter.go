package adapters

import (
	"context"
	"time"

	"github.com/mmcdole/gofeed"
	"lerss/internal/domain"
	"lerss/internal/rssutil"
)

type RSSAdapter struct {
	parser *gofeed.Parser
}

func NewRSSAdapter() *RSSAdapter {
	return &RSSAdapter{
		parser: gofeed.NewParser(),
	}
}

func (a *RSSAdapter) Name() string {
	return "generic_rss"
}

func (a *RSSAdapter) CanHandle(url string) bool {
	// Simple fallback: assumes it covers standard HTTP URLs
	return true
}

func (a *RSSAdapter) Discover(ctx context.Context, sourceURL string) ([]domain.FeedCandidate, error) {
	return []domain.FeedCandidate{
		{
			URL:    sourceURL,
			Format: "rss",
			Title:  "Discovered Feed",
			Score:  10,
		},
	}, nil
}

func (a *RSSAdapter) Fetch(ctx context.Context, feed *domain.Feed) (*domain.FetchResult, error) {
	parsedFeed, err := a.parser.ParseURLWithContext(feed.FeedURL, ctx)
	if err != nil {
		return nil, err
	}

	var entries []domain.RawEntry
	for _, item := range parsedFeed.Items {
		guid := item.GUID
		if guid == "" {
			guid = item.Link
		}

		var pubTime *time.Time
		if item.PublishedParsed != nil {
			pubTime = item.PublishedParsed
		} else if item.UpdatedParsed != nil {
			pubTime = item.UpdatedParsed
		} else {
			now := time.Now()
			pubTime = &now
		}

		var authorName *string
		if len(item.Authors) > 0 {
			authorName = &item.Authors[0].Name
		} else if parsedFeed.Author != nil {
			authorName = &parsedFeed.Author.Name
		}

		vSummary := item.Description
		vContent := item.Content
		img := rssutil.ItemImageURL(item)

		entries = append(entries, domain.RawEntry{
			ExternalID:  guid,
			URL:         item.Link,
			Title:       item.Title,
			Summary:     &vSummary,
			ContentHTML: &vContent,
			Author:      authorName,
			PublishedAt: pubTime,
			ImageURL:    img,
		})
	}

	return &domain.FetchResult{
		Entries: entries,
	}, nil
}
