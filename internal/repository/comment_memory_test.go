package repository

import (
	"context"
	"testing"

	"ozon-posts-api/internal/domain"
)

func TestCommentMemoryRepo_Create(t *testing.T) {
	repo := NewCommentMemoryRepo()

	comment, err := repo.Create(context.Background(), domain.CreateCommentInput{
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
	if comment.ID == "" {
		t.Error("expected non-empty ID")
	}
}

func TestCommentMemoryRepo_GetByPostID(t *testing.T) {
	repo := NewCommentMemoryRepo()

	repo.Create(context.Background(), domain.CreateCommentInput{
		PostID:   "post-1",
		AuthorID: "author-1",
		Content:  "Comment 1",
	})
	repo.Create(context.Background(), domain.CreateCommentInput{
		PostID:   "post-1",
		AuthorID: "author-2",
		Content:  "Comment 2",
	})

	conn, err := repo.GetByPostID(context.Background(), "post-1", domain.PageInput{First: 10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if conn.TotalCount != 2 {
		t.Errorf("expected 2 comments, got %d", conn.TotalCount)
	}
	if conn.PageInfo.HasNextPage {
		t.Error("expected hasNextPage to be false")
	}
}

func TestCommentMemoryRepo_Pagination(t *testing.T) {
	repo := NewCommentMemoryRepo()

	for i := 0; i < 5; i++ {
		repo.Create(context.Background(), domain.CreateCommentInput{
			PostID:   "post-1",
			AuthorID: "author-1",
			Content:  "Comment",
		})
	}

	conn, err := repo.GetByPostID(context.Background(), "post-1", domain.PageInput{First: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conn.Edges) != 2 {
		t.Errorf("expected 2 edges, got %d", len(conn.Edges))
	}
	if !conn.PageInfo.HasNextPage {
		t.Error("expected hasNextPage")
	}
}

func TestCommentMemoryRepo_GetByParentID(t *testing.T) {
	repo := NewCommentMemoryRepo()

	parentID := "parent-1"
	repo.Create(context.Background(), domain.CreateCommentInput{
		PostID:   "post-1",
		AuthorID: "author-1",
		Content:  "Parent",
	})

	repo.Create(context.Background(), domain.CreateCommentInput{
		PostID:   "post-1",
		AuthorID: "author-2",
		ParentID: &parentID,
		Content:  "Child",
	})

	children, err := repo.GetByParentID(context.Background(), parentID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(children) != 1 {
		t.Errorf("expected 1 child, got %d", len(children))
	}
	if children[0].Content != "Child" {
		t.Errorf("expected child content 'Child', got '%s'", children[0].Content)
	}
}
