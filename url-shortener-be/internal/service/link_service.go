package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"url-shortener-be/internal/entity"
)

type LinkRepository interface {
	Create(ctx context.Context, link *entity.Link) error
	GetByID(ctx context.Context, id string) (*entity.Link, error)
	List(ctx context.Context, limit, offset int) ([]entity.Link, error)
	Update(ctx context.Context, link *entity.Link) error
	Delete(ctx context.Context, id string) error
}

type LinkService interface {
	Create(ctx context.Context, originalURL string) (*entity.Link, error)
	Get(ctx context.Context, id string) (*entity.Link, error)
	List(ctx context.Context, limit, offset int) ([]entity.Link, error)
	Update(ctx context.Context, id, originalURL string) (*entity.Link, error)
	Delete(ctx context.Context, id string) error
}

type linkService struct {
	repository LinkRepository
}

func NewLinkService(repository LinkRepository) LinkService {
	return &linkService{repository: repository}
}

func (s *linkService) Create(ctx context.Context, originalURL string) (*entity.Link, error) {
	originalURL = strings.TrimSpace(originalURL)
	if err := entity.ValidateOriginalURL(originalURL); err != nil {
		return nil, err
	}

	link := &entity.Link{OriginalURL: originalURL}
	if err := s.repository.Create(ctx, link); err != nil {
		return nil, err
	}
	return link, nil
}

func (s *linkService) Get(ctx context.Context, id string) (*entity.Link, error) {
	if err := validateID(id); err != nil {
		return nil, err
	}
	return s.repository.GetByID(ctx, id)
}

func (s *linkService) List(ctx context.Context, limit, offset int) ([]entity.Link, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return s.repository.List(ctx, limit, offset)
}

func (s *linkService) Update(ctx context.Context, id, originalURL string) (*entity.Link, error) {
	if err := validateID(id); err != nil {
		return nil, err
	}
	originalURL = strings.TrimSpace(originalURL)
	if err := entity.ValidateOriginalURL(originalURL); err != nil {
		return nil, err
	}

	link := &entity.Link{ID: id, OriginalURL: originalURL}
	if err := s.repository.Update(ctx, link); err != nil {
		return nil, err
	}
	return link, nil
}

func (s *linkService) Delete(ctx context.Context, id string) error {
	if err := validateID(id); err != nil {
		return err
	}
	return s.repository.Delete(ctx, id)
}

func validateID(id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return fmt.Errorf("%w: id must be a valid UUID", entity.ErrValidation)
	}
	return nil
}
