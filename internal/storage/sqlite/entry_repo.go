package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"lerss/internal/domain"
)

type EntryRepo struct {
	db *DB
}

func NewEntryRepo(db *DB) domain.EntryRepository {
	return &EntryRepo{db: db}
}

func (r *EntryRepo) UpsertEntries(ctx context.Context, entries []*domain.Entry) error {
	if len(entries) == 0 {
		return nil
	}
	
	// Begin transaction to ensure atomicity
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO entries (
			id, feed_id, source_id, external_id, url, canonical_url, domain,
			title, summary, content_text, content_html, author_name, published_at, fetched_at,
			image_url, thumbnail_path, favicon_url, reading_time_estimate,
			raw_hash, normalized_hash, score, is_read, is_starred, is_archived
		) VALUES (
			:id, :feed_id, :source_id, :external_id, :url, :canonical_url, :domain,
			:title, :summary, :content_text, :content_html, :author_name, :published_at, :fetched_at,
			:image_url, :thumbnail_path, :favicon_url, :reading_time_estimate,
			:raw_hash, :normalized_hash, :score, :is_read, :is_starred, :is_archived
		)
		ON CONFLICT(feed_id, external_id) DO UPDATE SET
			url = excluded.url,
			canonical_url = excluded.canonical_url,
			title = excluded.title,
			summary = excluded.summary,
			content_text = excluded.content_text,
			content_html = excluded.content_html,
			image_url = excluded.image_url,
			favicon_url = excluded.favicon_url,
			raw_hash = excluded.raw_hash,
			normalized_hash = excluded.normalized_hash,
			fetched_at = excluded.fetched_at
		WHERE excluded.normalized_hash != entries.normalized_hash;
	`
	
	for _, entry := range entries {
		if _, err := tx.NamedExec(query, entry); err != nil {
			return err
		}
	}
	
	return tx.Commit()
}

func (r *EntryRepo) GetEntriesByFeed(ctx context.Context, feedID string, limit int, offset int) ([]*domain.Entry, error) {
	var entries []*domain.Entry
	query := `
		SELECT * FROM entries 
		WHERE feed_id = ? 
		ORDER BY published_at DESC 
		LIMIT ? OFFSET ?
	`
	if err := r.db.SelectContext(ctx, &entries, query, feedID, limit, offset); err != nil {
		return nil, err
	}
	return entries, nil
}

func (r *EntryRepo) GetTopEntries(ctx context.Context, limit int, offset int) ([]*domain.Entry, error) {
	var entries []*domain.Entry
	query := `
		SELECT * FROM entries 
		WHERE is_archived = 0
		ORDER BY score DESC, published_at DESC 
		LIMIT ? OFFSET ?
	`
	if err := r.db.SelectContext(ctx, &entries, query, limit, offset); err != nil {
		return nil, err
	}
	return entries, nil
}

func (r *EntryRepo) GetUnreadEntries(ctx context.Context, limit int, offset int) ([]*domain.Entry, error) {
	var entries []*domain.Entry
	query := `
		SELECT * FROM entries 
		WHERE is_archived = 0 AND is_read = 0
		ORDER BY COALESCE(published_at, fetched_at) DESC 
		LIMIT ? OFFSET ?
	`
	if err := r.db.SelectContext(ctx, &entries, query, limit, offset); err != nil {
		return nil, err
	}
	return entries, nil
}

func (r *EntryRepo) GetStarredEntries(ctx context.Context, limit int, offset int) ([]*domain.Entry, error) {
	var entries []*domain.Entry
	query := `
		SELECT * FROM entries 
		WHERE is_archived = 0 AND is_starred = 1
		ORDER BY COALESCE(published_at, fetched_at) DESC 
		LIMIT ? OFFSET ?
	`
	if err := r.db.SelectContext(ctx, &entries, query, limit, offset); err != nil {
		return nil, err
	}
	return entries, nil
}

func (r *EntryRepo) GetByID(ctx context.Context, id string) (*domain.Entry, error) {
	var e domain.Entry
	query := `SELECT * FROM entries WHERE id = ?`
	if err := r.db.GetContext(ctx, &e, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &e, nil
}

func (r *EntryRepo) SetRead(ctx context.Context, id string, read bool) error {
	query := `UPDATE entries SET is_read = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, read, id)
	return err
}

func (r *EntryRepo) SetThumbnailPath(ctx context.Context, id string, path string) error {
	query := `UPDATE entries SET thumbnail_path = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, path, id)
	return err
}
