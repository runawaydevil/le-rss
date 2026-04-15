package pipeline

import (
	"context"
	"crypto/md5"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"lerss/internal/adapters"
	"lerss/internal/domain"
	"lerss/internal/htmlutil"
	"lerss/internal/thumbnail"
)

type Ingester struct {
	feedRepo   domain.FeedRepository
	entryRepo  domain.EntryRepository
	registry   *adapters.Registry
	mediaRoot  string
}

func NewIngester(fr domain.FeedRepository, er domain.EntryRepository, reg *adapters.Registry, mediaRoot string) *Ingester {
	return &Ingester{
		feedRepo:  fr,
		entryRepo: er,
		registry:  reg,
		mediaRoot: mediaRoot,
	}
}

func (i *Ingester) Execute(ctx context.Context, feedID string) error {
	feed, err := i.feedRepo.GetByID(ctx, feedID)
	if err != nil {
		return fmt.Errorf("failed to get feed: %w", err)
	}
	if feed == nil {
		return fmt.Errorf("feed not found")
	}

	adapter, err := i.registry.GetAdapterForURL(feed.FeedURL)
	if err != nil {
		return err
	}

	fetchResult, err := adapter.Fetch(ctx, feed)
	if err != nil {
		feed.ErrorCount++
		errMsg := err.Error()
		feed.LastError = &errMsg
		feed.NextPollAt = time.Now().Add(time.Duration(feed.PollingIntervalMinutes) * time.Minute * 2)
		_ = i.feedRepo.Update(ctx, feed)
		return fmt.Errorf("fetch failed: %w", err)
	}

	var finalEntries []*domain.Entry
	now := time.Now()

	var feedFavicon *string
	if feed.FaviconURL != nil && *feed.FaviconURL != "" {
		feedFavicon = feed.FaviconURL
	}

	for _, raw := range fetchResult.Entries {
		cleanURL := raw.URL
		if u, err := url.Parse(raw.URL); err == nil {
			q := u.Query()
			q.Del("utm_source")
			q.Del("utm_medium")
			q.Del("utm_campaign")
			u.RawQuery = q.Encode()
			cleanURL = u.String()
		}

		var domainStr *string
		if u, err := url.Parse(cleanURL); err == nil && u.Host != "" {
			h := u.Hostname()
			domainStr = &h
		}

		contentSrc := ""
		if raw.ContentHTML != nil {
			contentSrc = *raw.ContentHTML
		}
		if strings.TrimSpace(contentSrc) == "" && raw.Summary != nil {
			contentSrc = *raw.Summary
		}
		safeHTML := htmlutil.SanitizeArticleHTML(contentSrc)
		plain := htmlutil.ToPlainText(safeHTML)

		var summary *string
		if raw.Summary != nil && strings.TrimSpace(*raw.Summary) != "" {
			ex := htmlutil.ToPlainText(*raw.Summary)
			summary = truncateExcerptPtr(ex, 500)
		} else if plain != "" {
			summary = truncateExcerptPtr(plain, 500)
		} else {
			t := raw.Title
			summary = &t
		}
		if summary != nil && strings.TrimSpace(*summary) == "" {
			t := raw.Title
			summary = &t
		}

		var contentText *string
		if plain != "" {
			contentText = &plain
		}
		var contentHTML *string
		if safeHTML != "" {
			contentHTML = &safeHTML
		}

		imgStr := ""
		if raw.ImageURL != nil {
			imgStr = *raw.ImageURL
		}

		rawHashInput := fmt.Sprintf("%s|%s|%s", raw.ExternalID, safeHTML, imgStr)
		rawHash := fmt.Sprintf("%x", md5.Sum([]byte(rawHashInput)))

		pubAtStr := ""
		if raw.PublishedAt != nil {
			pubAtStr = raw.PublishedAt.Format(time.RFC3339)
		}
		normHashInput := fmt.Sprintf("%s|%s|%s|%s|%s", raw.Title, pubAtStr, cleanURL, imgStr, safeHTML)
		normHash := fmt.Sprintf("%x", md5.Sum([]byte(normHashInput)))

		var imageURL *string
		if raw.ImageURL != nil && *raw.ImageURL != "" {
			imageURL = raw.ImageURL
		}

		rt := readingMinutes(plain)

		finalEntries = append(finalEntries, &domain.Entry{
			ID:                  ulid.Make().String(),
			FeedID:              feed.ID,
			SourceID:            feed.SourceID,
			ExternalID:          raw.ExternalID,
			URL:                 cleanURL,
			Domain:              domainStr,
			Title:               raw.Title,
			Summary:             summary,
			ContentText:         contentText,
			ContentHTML:         contentHTML,
			AuthorName:          raw.Author,
			PublishedAt:         raw.PublishedAt,
			FetchedAt:           now,
			ImageURL:            imageURL,
			FaviconURL:          feedFavicon,
			ReadingTimeEstimate: &rt,
			RawHash:             rawHash,
			NormalizedHash:      normHash,
		})
	}

	if err := i.entryRepo.UpsertEntries(ctx, finalEntries); err != nil {
		return fmt.Errorf("upsert failed: %w", err)
	}

	thumbnail.Schedule(i.mediaRoot, i.entryRepo, finalEntries)

	feed.ErrorCount = 0
	feed.LastError = nil
	feed.HealthStatus = "healthy"
	feed.NextPollAt = time.Now().Add(time.Duration(feed.PollingIntervalMinutes) * time.Minute)
	if fetchResult.ETag != nil {
		feed.ETag = fetchResult.ETag
	}
	if fetchResult.Modified != nil {
		feed.LastModified = fetchResult.Modified
	}

	return i.feedRepo.Update(ctx, feed)
}

func truncateExcerptPtr(s string, maxRunes int) *string {
	if s == "" {
		empty := ""
		return &empty
	}
	r := []rune(s)
	if len(r) <= maxRunes {
		out := string(r)
		return &out
	}
	out := string(r[:maxRunes]) + "…"
	return &out
}

func readingMinutes(plain string) int {
	words := len(strings.Fields(plain))
	if words == 0 {
		return 1
	}
	mins := (words + 199) / 200
	if mins < 1 {
		return 1
	}
	if mins > 120 {
		return 120
	}
	return mins
}
