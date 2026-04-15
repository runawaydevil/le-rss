package scheduler

import (
	"context"
	"log"
	"time"

	"lerss/internal/domain"
	"lerss/internal/pipeline"
)

type Scheduler struct {
	feedRepo domain.FeedRepository
	ingester *pipeline.Ingester
}

func NewScheduler(fr domain.FeedRepository, ingester *pipeline.Ingester) *Scheduler {
	return &Scheduler{
		feedRepo: fr,
		ingester: ingester,
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.pollFeeds(ctx)
		}
	}
}

func (s *Scheduler) pollFeeds(ctx context.Context) {
	feeds, err := s.feedRepo.GetFeedsToPoll(ctx, 100)
	if err != nil {
		log.Printf("[Scheduler] Error fetching feeds: %v", err)
		return
	}

	if len(feeds) == 0 {
		return
	}

	for _, feed := range feeds {
		log.Printf("[Scheduler] Executing pipeline for feed %s", feed.ID)
		if err := s.ingester.Execute(ctx, feed.ID); err != nil {
			log.Printf("[Scheduler] Failed for feed %s: %v", feed.ID, err)
		}
	}
}
