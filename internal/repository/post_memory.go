package repository

import (
	"context"
	"errors"
	"ozon-posts-api/internal/domain"
	"sync"
	"time"

	"github.com/google/uuid"
)

type PostMemoryRepo struct {
	mu    sync.RWMutex
	posts map[string]*domain.Post
}

func NewPostMemoryRepo() *PostMemoryRepo {
	return &PostMemoryRepo{
		posts: make(map[string]*domain.Post),
	}
}

func (r *PostMemoryRepo) Create(ctx context.Context, input domain.CreatePostInput) (*domain.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	post := &domain.Post{
		ID:               uuid.New().String(),
		Title:            input.Title,
		Content:          input.Content,
		AuthorID:         input.AuthorID,
		CommentsDisabled: input.CommentsDisabled,
		CreatedAt:        time.Now(),
	}

	r.posts[post.ID] = post
	return post, nil
}

func (r *PostMemoryRepo) GetByID(ctx context.Context, id string) (*domain.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	post, exists := r.posts[id]
	if !exists {
		return nil, errors.New("post not found")
	}

	return post, nil
}

func (r *PostMemoryRepo) List(ctx context.Context) ([]*domain.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	posts := make([]*domain.Post, 0, len(r.posts))
	for _, post := range r.posts {
		posts = append(posts, post)
	}

	return posts, nil
}

func (r *PostMemoryRepo) Update(ctx context.Context, id string, updates map[string]interface{}) (*domain.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	post, exists := r.posts[id]
	if !exists {
		return nil, errors.New("post not found")
	}

	if val, ok := updates["comments_disabled"].(bool); ok {
		post.CommentsDisabled = val
	}

	return post, nil
}
