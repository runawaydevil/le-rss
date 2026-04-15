package domain

import "context"

// Adapter defines the contract for source parsers (e.g., RSS, Reddit, GitHub)
type Adapter interface {
	// Name returns the identifier of this adapter (e.g., "generic_site", "reddit")
	Name() string
	
	// CanHandle returns true if the adapter can process the given URL
	CanHandle(url string) bool
	
	// Discover finds viable feeds from a base URL
	Discover(ctx context.Context, sourceURL string) ([]FeedCandidate, error)
	
	// Fetch retrieves the latest normalized items from the feed
	Fetch(ctx context.Context, feed *Feed) (*FetchResult, error)
}

type SourceRepository interface {
	Create(ctx context.Context, source *Source) error
	GetByID(ctx context.Context, id string) (*Source, error)
	List(ctx context.Context) ([]*Source, error)
	Update(ctx context.Context, source *Source) error
	Delete(ctx context.Context, id string) error
}

type FeedRepository interface {
	Create(ctx context.Context, feed *Feed) error
	GetByID(ctx context.Context, id string) (*Feed, error)
	GetByFeedURL(ctx context.Context, feedURL string) (*Feed, error)
	Update(ctx context.Context, feed *Feed) error
	Delete(ctx context.Context, id string) error
	GetFeedsToPoll(ctx context.Context, limit int) ([]*Feed, error)
	List(ctx context.Context) ([]*Feed, error)
}

type EntryRepository interface {
	UpsertEntries(ctx context.Context, entries []*Entry) error
	GetEntriesByFeed(ctx context.Context, feedID string, limit int, offset int) ([]*Entry, error)
	GetTopEntries(ctx context.Context, limit int, offset int) ([]*Entry, error)
	GetUnreadEntries(ctx context.Context, limit int, offset int) ([]*Entry, error)
	GetStarredEntries(ctx context.Context, limit int, offset int) ([]*Entry, error)
	GetByID(ctx context.Context, id string) (*Entry, error)
	SetRead(ctx context.Context, id string, read bool) error
	SetThumbnailPath(ctx context.Context, id string, path string) error
}

