package adapters

import (
	"context"
	"fmt"
	"sync"

	"lerss/internal/domain"
)

type Registry struct {
	mu       sync.RWMutex
	adapters []domain.Adapter
}

func NewRegistry() *Registry {
	return &Registry{
		adapters: make([]domain.Adapter, 0),
	}
}

func (r *Registry) Register(a domain.Adapter) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.adapters = append(r.adapters, a)
}

func (r *Registry) GetAdapterForURL(url string) (domain.Adapter, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, a := range r.adapters {
		if a.CanHandle(url) {
			return a, nil
		}
	}
	return nil, fmt.Errorf("no adapter found for url: %s", url)
}

func (r *Registry) Discover(ctx context.Context, siteURL string) ([]domain.FeedCandidate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var allCandidates []domain.FeedCandidate
	for _, a := range r.adapters {
		if candidates, err := a.Discover(ctx, siteURL); err == nil && len(candidates) > 0 {
			allCandidates = append(allCandidates, candidates...)
		}
	}
	return allCandidates, nil
}
