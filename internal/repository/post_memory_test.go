package repository

import (
	"context"
	"testing"

	"ozon-posts-api/internal/domain"
)

func TestPostMemoryRepo_Create(t *testing.T) {
	repo := NewPostMemoryRepo()

	post, err := repo.Create(context.Background(), domain.CreatePostInput{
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
	if post.Content != "Test Content" {
		t.Errorf("expected content 'Test Content', got '%s'", post.Content)
	}
	if post.AuthorID != "author-1" {
		t.Errorf("expected authorId 'author-1', got '%s'", post.AuthorID)
	}
	if post.ID == "" {
		t.Error("expected non-empty ID")
	}
	if post.CreatedAt.IsZero() {
		t.Error("expected non-zero CreatedAt")
	}
}

func TestPostMemoryRepo_GetByID(t *testing.T) {
	repo := NewPostMemoryRepo()

	created, _ := repo.Create(context.Background(), domain.CreatePostInput{
		Title:    "Test Post",
		Content:  "Test Content",
		AuthorID: "author-1",
	})

	post, err := repo.GetByID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if post.ID != created.ID {
		t.Errorf("expected ID '%s', got '%s'", created.ID, post.ID)
	}
	if post.Title != "Test Post" {
		t.Errorf("expected title 'Test Post', got '%s'", post.Title)
	}
}

func TestPostMemoryRepo_GetByID_NotFound(t *testing.T) {
	repo := NewPostMemoryRepo()

	_, err := repo.GetByID(context.Background(), "nonexistent-id")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "post not found" {
		t.Errorf("expected 'post not found', got '%v'", err)
	}
}

func TestPostMemoryRepo_List(t *testing.T) {
	repo := NewPostMemoryRepo()

	repo.Create(context.Background(), domain.CreatePostInput{
		Title:    "Post 1",
		Content:  "Content 1",
		AuthorID: "author-1",
	})
	repo.Create(context.Background(), domain.CreatePostInput{
		Title:    "Post 2",
		Content:  "Content 2",
		AuthorID: "author-2",
	})

	posts, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(posts) != 2 {
		t.Errorf("expected 2 posts, got %d", len(posts))
	}
}

func TestPostMemoryRepo_List_Empty(t *testing.T) {
	repo := NewPostMemoryRepo()

	posts, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(posts) != 0 {
		t.Errorf("expected 0 posts, got %d", len(posts))
	}
}

func TestPostMemoryRepo_Update(t *testing.T) {
	repo := NewPostMemoryRepo()

	created, _ := repo.Create(context.Background(), domain.CreatePostInput{
		Title:            "Test Post",
		Content:          "Test Content",
		AuthorID:         "author-1",
		CommentsDisabled: false,
	})

	updated, err := repo.Update(context.Background(), created.ID, map[string]interface{}{
		"comments_disabled": true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !updated.CommentsDisabled {
		t.Error("expected comments to be disabled")
	}
}

func TestPostMemoryRepo_Update_NotFound(t *testing.T) {
	repo := NewPostMemoryRepo()

	_, err := repo.Update(context.Background(), "nonexistent-id", map[string]interface{}{
		"comments_disabled": true,
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "post not found" {
		t.Errorf("expected 'post not found', got '%v'", err)
	}
}

func TestPostMemoryRepo_Update_Partial(t *testing.T) {
	repo := NewPostMemoryRepo()

	created, _ := repo.Create(context.Background(), domain.CreatePostInput{
		Title:            "Test Post",
		Content:          "Test Content",
		AuthorID:         "author-1",
		CommentsDisabled: false,
	})

	_, err := repo.Update(context.Background(), created.ID, map[string]interface{}{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
