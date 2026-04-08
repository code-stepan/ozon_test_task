package service

import (
	"context"
	"errors"
	"ozon-posts-api/internal/domain"
	"ozon-posts-api/internal/repository"
)

type PostService struct {
	postRepo repository.PostRepository
}

func NewPostService(postRepo repository.PostRepository) *PostService {
	return &PostService{postRepo: postRepo}
}

func (s *PostService) CreatePost(ctx context.Context, input domain.CreatePostInput) (*domain.Post, error) {
	if input.Title == "" {
		return nil, errors.New("title is required")
	}
	if input.Content == "" {
		return nil, errors.New("content is required")
	}
	if input.AuthorID == "" {
		return nil, errors.New("author_id is required")
	}

	return s.postRepo.Create(ctx, input)
}

func (s *PostService) GetPost(ctx context.Context, id string) (*domain.Post, error) {
	if id == "" {
		return nil, errors.New("post id is required")
	}

	return s.postRepo.GetByID(ctx, id)
}

func (s *PostService) ListPosts(ctx context.Context) ([]*domain.Post, error) {
	return s.postRepo.List(ctx)
}

func (s *PostService) DisableComments(ctx context.Context, postID string, authorID string) (*domain.Post, error) {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return nil, err
	}

	if post.AuthorID != authorID {
		return nil, errors.New("only post author can disable comments")
	}

	_, err = s.postRepo.Update(ctx, postID, map[string]interface{}{
		"comments_disabled": true,
	})
	if err != nil {
		return nil, err
	}

	return s.postRepo.GetByID(ctx, postID)
}

func (s *PostService) EnableComments(ctx context.Context, postID string, authorID string) (*domain.Post, error) {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return nil, err
	}

	if post.AuthorID != authorID {
		return nil, errors.New("only post author can enable comments")
	}

	_, err = s.postRepo.Update(ctx, postID, map[string]interface{}{
		"comments_disabled": false,
	})
	if err != nil {
		return nil, err
	}

	return s.postRepo.GetByID(ctx, postID)
}
