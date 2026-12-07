package repository

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"url-shortener-be/internal/entity"
)

func TestPostgresLinkRepositoryCRUD(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("create PostgreSQL pool: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}

	repository := NewPostgresLinkRepository(pool)
	link := &entity.Link{OriginalURL: "https://example.com/repository-test"}
	if err := repository.Create(ctx, link); err != nil {
		t.Fatalf("create link: %v", err)
	}
	defer func() {
		_ = repository.Delete(context.Background(), link.ID)
	}()
	if link.ID == "" || link.CreatedAt.IsZero() || link.UpdatedAt.IsZero() {
		t.Fatalf("create did not populate database fields: %+v", link)
	}

	got, err := repository.GetByID(ctx, link.ID)
	if err != nil {
		t.Fatalf("get link: %v", err)
	}
	if got.OriginalURL != link.OriginalURL {
		t.Fatalf("GetByID() original URL = %q, want %q", got.OriginalURL, link.OriginalURL)
	}

	links, err := repository.List(ctx, 100, 0)
	if err != nil {
		t.Fatalf("list links: %v", err)
	}
	found := false
	for _, listed := range links {
		if listed.ID == link.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("List() did not return created link %s", link.ID)
	}

	link.OriginalURL = "https://example.org/updated"
	if err := repository.Update(ctx, link); err != nil {
		t.Fatalf("update link: %v", err)
	}
	got, err = repository.GetByID(ctx, link.ID)
	if err != nil {
		t.Fatalf("get updated link: %v", err)
	}
	if got.OriginalURL != link.OriginalURL {
		t.Fatalf("updated original URL = %q, want %q", got.OriginalURL, link.OriginalURL)
	}

	if err := repository.Delete(ctx, link.ID); err != nil {
		t.Fatalf("delete link: %v", err)
	}
	if _, err := repository.GetByID(ctx, link.ID); !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("GetByID() after delete error = %v, want ErrNotFound", err)
	}
}
