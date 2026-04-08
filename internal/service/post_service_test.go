package service

import (
	"context"
	"errors"
	"testing"

	"ozon-posts-api/internal/domain"
)

type MockPostRepo struct {
	createFunc func(ctx context.Context, input domain.CreatePostInput) (*domain.Post, error)
	getFunc    func(ctx context.Context, id string) (*domain.Post, error)
	listFunc   func(ctx context.Context) ([]*domain.Post, error)
	updateFunc func(ctx context.Context, id string, updates map[string]interface{}) (*domain.Post, error)
}

func (m *MockPostRepo) Create(ctx context.Context, input domain.CreatePostInput) (*domain.Post, error) {
	return m.createFunc(ctx, input)
}

func (m *MockPostRepo) GetByID(ctx context.Context, id string) (*domain.Post, error) {
	return m.getFunc(ctx, id)
}

func (m *MockPostRepo) List(ctx context.Context) ([]*domain.Post, error) {
	return m.listFunc(ctx)
}

func (m *MockPostRepo) Update(ctx context.Context, id string, updates map[string]interface{}) (*domain.Post, error) {
	return m.updateFunc(ctx, id, updates)
}

func TestCreatePost_Success(t *testing.T) {
	mockRepo := &MockPostRepo{
		createFunc: func(ctx context.Context, input domain.CreatePostInput) (*domain.Post, error) {
			return &domain.Post{
				ID:       "test-id",
				Title:    input.Title,
				Content:  input.Content,
				AuthorID: input.AuthorID,
			}, nil
		},
	}

	svc := NewPostService(mockRepo)
	post, err := svc.CreatePost(context.Background(), domain.CreatePostInput{
		Title:    "Test Post",
		Content:  "Test Content",
		AuthorID: "author-1",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if post.Title != "Test Post" {
		t.Errorf("expected title 'Test Post', got '%s'", post.Title)
	}
}

func TestCreatePost_EmptyTitle(t *testing.T) {
	svc := NewPostService(&MockPostRepo{})
	_, err := svc.CreatePost(context.Background(), domain.CreatePostInput{
		Title:    "",
		Content:  "Content",
		AuthorID: "author-1",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "title is required" {
		t.Errorf("expected 'title is required', got '%v'", err)
	}
}

func TestCreatePost_EmptyContent(t *testing.T) {
	svc := NewPostService(&MockPostRepo{})
	_, err := svc.CreatePost(context.Background(), domain.CreatePostInput{
		Title:    "Title",
		Content:  "",
		AuthorID: "author-1",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "content is required" {
		t.Errorf("expected 'content is required', got '%v'", err)
	}
}

func TestCreatePost_EmptyAuthorID(t *testing.T) {
	svc := NewPostService(&MockPostRepo{})
	_, err := svc.CreatePost(context.Background(), domain.CreatePostInput{
		Title:    "Title",
		Content:  "Content",
		AuthorID: "",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "author_id is required" {
		t.Errorf("expected 'author_id is required', got '%v'", err)
	}
}

func TestGetPost_EmptyID(t *testing.T) {
	svc := NewPostService(&MockPostRepo{})
	_, err := svc.GetPost(context.Background(), "")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "post id is required" {
		t.Errorf("expected 'post id is required', got '%v'", err)
	}
}

func TestDisableComments_Success(t *testing.T) {
	updated := false
	mockRepo := &MockPostRepo{
		getFunc: func(ctx context.Context, id string) (*domain.Post, error) {
			return &domain.Post{
				ID:               id,
				AuthorID:         "author-1",
				CommentsDisabled: updated,
			}, nil
		},
		updateFunc: func(ctx context.Context, id string, updates map[string]interface{}) (*domain.Post, error) {
			updated = true
			return &domain.Post{
				ID:               id,
				AuthorID:         "author-1",
				CommentsDisabled: true,
			}, nil
		},
	}

	svc := NewPostService(mockRepo)
	post, err := svc.DisableComments(context.Background(), "post-1", "author-1")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !post.CommentsDisabled {
		t.Error("expected comments to be disabled")
	}
	if !updated {
		t.Error("expected Update to be called")
	}
}

func TestDisableComments_WrongAuthor(t *testing.T) {
	mockRepo := &MockPostRepo{
		getFunc: func(ctx context.Context, id string) (*domain.Post, error) {
			return &domain.Post{
				ID:       id,
				AuthorID: "author-1",
			}, nil
		},
	}

	svc := NewPostService(mockRepo)
	_, err := svc.DisableComments(context.Background(), "post-1", "author-2")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "only post author can disable comments" {
		t.Errorf("expected 'only post author can disable comments', got '%v'", err)
	}
}

func TestDisableComments_PostNotFound(t *testing.T) {
	mockRepo := &MockPostRepo{
		getFunc: func(ctx context.Context, id string) (*domain.Post, error) {
			return nil, errors.New("post not found")
		},
	}

	svc := NewPostService(mockRepo)
	_, err := svc.DisableComments(context.Background(), "nonexistent", "author-1")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
