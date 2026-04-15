package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"lerss/internal/domain"
)

type FeedRepo struct {
	db *DB
}

func NewFeedRepo(db *DB) domain.FeedRepository {
	return &FeedRepo{db: db}
}

func (r *FeedRepo) Create(ctx context.Context, f *domain.Feed) error {
	query := `
		INSERT INTO feeds (
			id, source_id, feed_url, site_url, format, title, language,
			etag, last_modified, polling_interval_minutes, next_poll_at,
			health_status, error_count, last_error, is_active, favicon_url,
			created_at, updated_at
		) VALUES (
			:id, :source_id, :feed_url, :site_url, :format, :title, :language,
			:etag, :last_modified, :polling_interval_minutes, :next_poll_at,
			:health_status, :error_count, :last_error, :is_active, :favicon_url,
			:created_at, :updated_at
		)
	`
	_, err := r.db.NamedExecContext(ctx, query, f)
	return err
}

func (r *FeedRepo) GetByFeedURL(ctx context.Context, feedURL string) (*domain.Feed, error) {
	var f domain.Feed
	query := `SELECT * FROM feeds WHERE feed_url = ? LIMIT 1`
	if err := r.db.GetContext(ctx, &f, query, feedURL); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &f, nil
}

func (r *FeedRepo) GetByID(ctx context.Context, id string) (*domain.Feed, error) {
	var f domain.Feed
	query := `SELECT * FROM feeds WHERE id = ?`
	if err := r.db.GetContext(ctx, &f, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // Return nil on empty query result
		}
		return nil, err
	}
	return &f, nil
}

func (r *FeedRepo) Update(ctx context.Context, f *domain.Feed) error {
	query := `
		UPDATE feeds SET
			feed_url = :feed_url,
			site_url = :site_url,
			format = :format,
			title = :title,
			language = :language,
			etag = :etag,
			last_modified = :last_modified,
			polling_interval_minutes = :polling_interval_minutes,
			next_poll_at = :next_poll_at,
			health_status = :health_status,
			error_count = :error_count,
			last_error = :last_error,
			is_active = :is_active,
			favicon_url = :favicon_url,
			updated_at = :updated_at
		WHERE id = :id
	`
	_, err := r.db.NamedExecContext(ctx, query, f)
	return err
}

func (r *FeedRepo) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM feeds WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *FeedRepo) GetFeedsToPoll(ctx context.Context, limit int) ([]*domain.Feed, error) {
	var feeds []*domain.Feed
	query := `
		SELECT * FROM feeds 
		WHERE is_active = 1 AND next_poll_at <= datetime('now') 
		ORDER BY next_poll_at ASC 
		LIMIT ?
	`
	if err := r.db.SelectContext(ctx, &feeds, query, limit); err != nil {
		return nil, err
	}
	return feeds, nil
}

func (r *FeedRepo) List(ctx context.Context) ([]*domain.Feed, error) {
	var feeds []*domain.Feed
	query := `SELECT * FROM feeds ORDER BY COALESCE(title, feed_url) ASC`
	if err := r.db.SelectContext(ctx, &feeds, query); err != nil {
		return nil, err
	}
	return feeds, nil
}
