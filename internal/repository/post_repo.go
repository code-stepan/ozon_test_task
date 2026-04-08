package repository

import (
	"context"
	"ozon-posts-api/internal/domain"
)

type PostRepository interface {
	Create(ctx context.Context, input domain.CreatePostInput) (*domain.Post, error)
	GetByID(ctx context.Context, id string) (*domain.Post, error)
	List(ctx context.Context) ([]*domain.Post, error)
	Update(ctx context.Context, id string, updates map[string]interface{}) (*domain.Post, error)
}
