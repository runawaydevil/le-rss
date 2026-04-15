package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"lerss/internal/domain"
)

type SourceRepo struct {
	db *DB
}

func NewSourceRepo(db *DB) domain.SourceRepository {
	return &SourceRepo{db: db}
}

func (r *SourceRepo) Create(ctx context.Context, s *domain.Source) error {
	query := `
		INSERT INTO sources (id, type, canonical_url, site_url, display_name, description, status, created_at, updated_at)
		VALUES (:id, :type, :canonical_url, :site_url, :display_name, :description, :status, :created_at, :updated_at)
	`
	_, err := r.db.NamedExecContext(ctx, query, s)
	return err
}

func (r *SourceRepo) GetByID(ctx context.Context, id string) (*domain.Source, error) {
	var s domain.Source
	query := `SELECT * FROM sources WHERE id = ?`
	if err := r.db.GetContext(ctx, &s, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // Return nil on empty query result
		}
		return nil, err
	}
	return &s, nil
}

func (r *SourceRepo) List(ctx context.Context) ([]*domain.Source, error) {
	var sources []*domain.Source
	query := `SELECT * FROM sources ORDER BY display_name ASC`
	if err := r.db.SelectContext(ctx, &sources, query); err != nil {
		return nil, err
	}
	return sources, nil
}

func (r *SourceRepo) Update(ctx context.Context, s *domain.Source) error {
	query := `
		UPDATE sources SET
			type = :type,
			canonical_url = :canonical_url,
			site_url = :site_url,
			display_name = :display_name,
			description = :description,
			status = :status,
			last_checked_at = :last_checked_at,
			last_success_at = :last_success_at,
			updated_at = :updated_at
		WHERE id = :id
	`
	_, err := r.db.NamedExecContext(ctx, query, s)
	return err
}

func (r *SourceRepo) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM sources WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
