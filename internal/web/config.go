package web

import (
	"context"

	"lerss/internal/domain"
)

// Config agrupa dependências HTTP.
type Config struct {
	EntryRepo  domain.EntryRepository
	SourceRepo domain.SourceRepository
	FeedRepo   domain.FeedRepository
	Ingester   Ingester
	MediaRoot  string
}

// Ingester permite disparar um poll logo após subscrever um feed.
type Ingester interface {
	Execute(ctx context.Context, feedID string) error
}
