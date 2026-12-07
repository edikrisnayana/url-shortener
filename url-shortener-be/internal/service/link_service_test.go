package service

import (
	"context"
	"errors"
	"testing"

	"url-shortener-be/internal/entity"
)

type fakeLinkRepository struct {
	createCalls int
	lastLimit   int
	lastOffset  int
	createErr   error
	getErr      error
	listErr     error
	updateErr   error
	deleteErr   error
	link        *entity.Link
}

func (f *fakeLinkRepository) Create(_ context.Context, link *entity.Link) error {
	f.createCalls++
	if f.createErr != nil {
		return f.createErr
	}
	link.ID = "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	f.link = link
	return nil
}

func (f *fakeLinkRepository) GetByID(_ context.Context, _ string) (*entity.Link, error) {
	return f.link, f.getErr
}

func (f *fakeLinkRepository) List(_ context.Context, limit, offset int) ([]entity.Link, error) {
	f.lastLimit = limit
	f.lastOffset = offset
	return nil, f.listErr
}

func (f *fakeLinkRepository) Update(_ context.Context, link *entity.Link) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	f.link = link
	return nil
}

func (f *fakeLinkRepository) Delete(_ context.Context, _ string) error {
	return f.deleteErr
}

func TestLinkServiceCreateValidatesBeforeRepository(t *testing.T) {
	repository := &fakeLinkRepository{}
	service := NewLinkService(repository)

	created, err := service.Create(context.Background(), "  https://example.com/path  ")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.ID == "" || created.OriginalURL != "https://example.com/path" || repository.createCalls != 1 {
		t.Fatalf("Create() result = %+v, repository calls = %d", created, repository.createCalls)
	}

	if _, err := service.Create(context.Background(), "javascript:alert(1)"); !errors.Is(err, entity.ErrValidation) {
		t.Fatalf("Create() invalid URL error = %v, want ErrValidation", err)
	}
	if repository.createCalls != 1 {
		t.Fatalf("repository called for invalid URL; calls = %d", repository.createCalls)
	}
}

func TestLinkServiceListBoundsPagination(t *testing.T) {
	repository := &fakeLinkRepository{}
	service := NewLinkService(repository)

	if _, err := service.List(context.Background(), 500, -4); err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if repository.lastLimit != 100 || repository.lastOffset != 0 {
		t.Fatalf("List() passed limit=%d offset=%d, want limit=100 offset=0", repository.lastLimit, repository.lastOffset)
	}
	if _, err := service.List(context.Background(), 0, 3); err != nil {
		t.Fatalf("List() with default limit error = %v", err)
	}
	if repository.lastLimit != 20 || repository.lastOffset != 3 {
		t.Fatalf("List() passed limit=%d offset=%d, want limit=20 offset=3", repository.lastLimit, repository.lastOffset)
	}
}

func TestLinkServiceRejectsInvalidID(t *testing.T) {
	repository := &fakeLinkRepository{}
	service := NewLinkService(repository)

	if _, err := service.Get(context.Background(), "not-a-uuid"); !errors.Is(err, entity.ErrValidation) {
		t.Fatalf("Get() error = %v, want ErrValidation", err)
	}
}
