package service

import (
	"context"
	"testing"

	"ozon-posts-api/internal/domain"
)

type MockCommentRepo struct {
	createFunc       func(ctx context.Context, input domain.CreateCommentInput) (*domain.Comment, error)
	getByPostIDFunc  func(ctx context.Context, postID string, pagination domain.PageInput) (*domain.CommentConnection, error)
	getByParentIDFunc func(ctx context.Context, parentID string) ([]*domain.Comment, error)
	getAllByPostIDFunc func(ctx context.Context, postID string) ([]*domain.Comment, error)
}

func (m *MockCommentRepo) Create(ctx context.Context, input domain.CreateCommentInput) (*domain.Comment, error) {
	return m.createFunc(ctx, input)
}

func (m *MockCommentRepo) GetByPostID(ctx context.Context, postID string, pagination domain.PageInput) (*domain.CommentConnection, error) {
	return m.getByPostIDFunc(ctx, postID, pagination)
}

func (m *MockCommentRepo) GetByParentID(ctx context.Context, parentID string) ([]*domain.Comment, error) {
	return m.getByParentIDFunc(ctx, parentID)
}

func (m *MockCommentRepo) GetAllByPostID(ctx context.Context, postID string) ([]*domain.Comment, error) {
	if m.getAllByPostIDFunc != nil {
		return m.getAllByPostIDFunc(ctx, postID)
	}
	return nil, nil
}

func TestCreateComment_Success(t *testing.T) {
	postRepo := &MockPostRepo{
		getFunc: func(ctx context.Context, id string) (*domain.Post, error) {
			return &domain.Post{
				ID:               id,
				CommentsDisabled: false,
			}, nil
		},
	}

	commentRepo := &MockCommentRepo{
		createFunc: func(ctx context.Context, input domain.CreateCommentInput) (*domain.Comment, error) {
			return &domain.Comment{
				ID:      "comment-1",
				Content: input.Content,
			}, nil
		},
	}

	svc := NewCommentService(commentRepo, postRepo)
	comment, err := svc.CreateComment(context.Background(), domain.CreateCommentInput{
		PostID:   "post-1",
		AuthorID: "author-1",
		Content:  "Test comment",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if comment.Content != "Test comment" {
		t.Errorf("expected content 'Test comment', got '%s'", comment.Content)
	}
}

func TestCreateComment_Disabled(t *testing.T) {
	postRepo := &MockPostRepo{
		getFunc: func(ctx context.Context, id string) (*domain.Post, error) {
			return &domain.Post{
				ID:               id,
				CommentsDisabled: true,
			}, nil
		},
	}

	svc := NewCommentService(&MockCommentRepo{}, postRepo)
	_, err := svc.CreateComment(context.Background(), domain.CreateCommentInput{
		PostID:   "post-1",
		AuthorID: "author-1",
		Content:  "Test comment",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "comments are disabled for this post" {
		t.Errorf("expected 'comments are disabled for this post', got '%v'", err)
	}
}

func TestCreateComment_TooLong(t *testing.T) {
	postRepo := &MockPostRepo{
		getFunc: func(ctx context.Context, id string) (*domain.Post, error) {
			return &domain.Post{CommentsDisabled: false}, nil
		},
	}

	svc := NewCommentService(&MockCommentRepo{}, postRepo)
	_, err := svc.CreateComment(context.Background(), domain.CreateCommentInput{
		PostID:   "post-1",
		AuthorID: "author-1",
		Content:  string(make([]byte, 2001)),
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCreateComment_EmptyContent(t *testing.T) {
	svc := NewCommentService(&MockCommentRepo{}, &MockPostRepo{})
	_, err := svc.CreateComment(context.Background(), domain.CreateCommentInput{
		PostID:   "post-1",
		AuthorID: "author-1",
		Content:  "",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "content is required" {
		t.Errorf("expected 'content is required', got '%v'", err)
	}
}

func TestCreateComment_EmptyPostID(t *testing.T) {
	svc := NewCommentService(&MockCommentRepo{}, &MockPostRepo{})
	_, err := svc.CreateComment(context.Background(), domain.CreateCommentInput{
		PostID:   "",
		AuthorID: "author-1",
		Content:  "Test",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "post_id is required" {
		t.Errorf("expected 'post_id is required', got '%v'", err)
	}
}

func TestCreateComment_EmptyAuthorID(t *testing.T) {
	svc := NewCommentService(&MockCommentRepo{}, &MockPostRepo{})
	_, err := svc.CreateComment(context.Background(), domain.CreateCommentInput{
		PostID:   "post-1",
		AuthorID: "",
		Content:  "Test",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "author_id is required" {
		t.Errorf("expected 'author_id is required', got '%v'", err)
	}
}
