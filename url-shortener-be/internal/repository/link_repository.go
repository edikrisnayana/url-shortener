package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"url-shortener-be/internal/entity"
)

type PostgresLinkRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresLinkRepository(pool *pgxpool.Pool) *PostgresLinkRepository {
	return &PostgresLinkRepository{pool: pool}
}

func (r *PostgresLinkRepository) Create(ctx context.Context, link *entity.Link) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO links (original_url)
		VALUES ($1)
		RETURNING id::text, original_url, created_at, updated_at`, link.OriginalURL,
	).Scan(&link.ID, &link.OriginalURL, &link.CreatedAt, &link.UpdatedAt)
}

func (r *PostgresLinkRepository) GetByID(ctx context.Context, id string) (*entity.Link, error) {
	link := &entity.Link{}
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, original_url, created_at, updated_at
		FROM links
		WHERE id = $1::uuid`, id,
	).Scan(&link.ID, &link.OriginalURL, &link.CreatedAt, &link.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return link, nil
}

func (r *PostgresLinkRepository) List(ctx context.Context, limit, offset int) ([]entity.Link, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, original_url, created_at, updated_at
		FROM links
		ORDER BY created_at DESC, id
		LIMIT $1 OFFSET $2`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	links := make([]entity.Link, 0)
	for rows.Next() {
		var link entity.Link
		if err := rows.Scan(&link.ID, &link.OriginalURL, &link.CreatedAt, &link.UpdatedAt); err != nil {
			return nil, err
		}
		links = append(links, link)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return links, nil
}

func (r *PostgresLinkRepository) Update(ctx context.Context, link *entity.Link) error {
	err := r.pool.QueryRow(ctx, `
		UPDATE links
		SET original_url = $2, updated_at = NOW()
		WHERE id = $1::uuid
		RETURNING id::text, original_url, created_at, updated_at`, link.ID, link.OriginalURL,
	).Scan(&link.ID, &link.OriginalURL, &link.CreatedAt, &link.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.ErrNotFound
	}
	return err
}

func (r *PostgresLinkRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM links WHERE id = $1::uuid`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return entity.ErrNotFound
	}
	return nil
}
