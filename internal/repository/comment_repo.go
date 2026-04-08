package repository

import (
	"context"
	"ozon-posts-api/internal/domain"
)

type CommentRepository interface {
	Create(ctx context.Context, input domain.CreateCommentInput) (*domain.Comment, error)
	GetByPostID(ctx context.Context, postID string, pagination domain.PageInput) (*domain.CommentConnection, error)
	GetByParentID(ctx context.Context, parentID string) ([]*domain.Comment, error)
	// Возвращает плоским списком
	GetAllByPostID(ctx context.Context, postID string) ([]*domain.Comment, error)
}
