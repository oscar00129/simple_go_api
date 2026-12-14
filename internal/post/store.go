package post

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("post not found")

type Store interface {
	FindAll(ctx context.Context) ([]Post, error)
	FindByID(ctx context.Context, postId uint) (*Post, error)
	Create(ctx context.Context, post *Post) error
	Update(ctx context.Context, postId uint, post *Post) error
	Delete(ctx context.Context, postId uint) error
}

type GormStore struct {
	db *gorm.DB
}

func NewGormStore(db *gorm.DB) *GormStore {
	return &GormStore{
		db: db,
	}
}

func (s *GormStore) FindAll(ctx context.Context) ([]Post, error) {
	var posts []Post
	if err := s.db.WithContext(ctx).Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

func (s *GormStore) FindByID(ctx context.Context, postId uint) (*Post, error) {
	var post Post
	err := s.db.WithContext(ctx).First(&post, postId).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return &post, nil
}

func (s *GormStore) Create(ctx context.Context, post *Post) error {
	return s.db.WithContext(ctx).Create(post).Error
}

func (s *GormStore) Update(ctx context.Context, postId uint, post *Post) error {
	result := s.db.WithContext(ctx).
		Model(&Post{}).
		Where("id = ?", postId).
		Updates(map[string]interface{}{
			"title": post.Title,
			"body":  post.Body,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *GormStore) Delete(ctx context.Context, postId uint) error {
	result := s.db.WithContext(ctx).
		Delete(&Post{}, postId)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}
