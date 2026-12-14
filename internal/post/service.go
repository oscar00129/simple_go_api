package post

import (
	"context"
	"strings"
)

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{
		store: store,
	}
}

func (s *Service) GetMany(ctx context.Context) ([]Post, error) {
	return s.store.FindAll(ctx)
}

func (s *Service) GetOne(ctx context.Context, postId uint) (*Post, error) {
	return s.store.FindByID(ctx, postId)
}

func (s *Service) Create(ctx context.Context, title, body string) (*Post, error) {
	post := &Post{
		Title: strings.TrimSpace(title),
		Body:  strings.TrimSpace(body),
	}

	if err := s.store.Create(ctx, post); err != nil {
		return nil, err
	}

	return post, nil
}

func (s *Service) Update(ctx context.Context, postId uint, title, body string) error {
	post := &Post{
		Title: title,
		Body:  body,
	}

	return s.store.Update(ctx, postId, post)
}

func (s *Service) Delete(ctx context.Context, postId uint) error {
	return s.store.Delete(ctx, postId)
}
