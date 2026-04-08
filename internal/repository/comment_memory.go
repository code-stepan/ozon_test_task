package repository

import (
	"context"
	"ozon-posts-api/internal/domain"
	pg "ozon-posts-api/pkg/pagination"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

type CommentMemoryRepo struct {
	mu       sync.RWMutex
	comments map[string]*domain.Comment
}

func NewCommentMemoryRepo() *CommentMemoryRepo {
	return &CommentMemoryRepo{
		comments: make(map[string]*domain.Comment),
	}
}

func (r *CommentMemoryRepo) Create(ctx context.Context, input domain.CreateCommentInput) (*domain.Comment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	comment := &domain.Comment{
		ID:        uuid.New().String(),
		PostID:    input.PostID,
		ParentID:  input.ParentID,
		AuthorID:  input.AuthorID,
		Content:   input.Content,
		CreatedAt: time.Now(),
	}

	r.comments[comment.ID] = comment
	return comment, nil
}

func (r *CommentMemoryRepo) GetByPostID(ctx context.Context, postID string, pagination domain.PageInput) (*domain.CommentConnection, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var all []*domain.Comment
	for _, c := range r.comments {
		if c.PostID == postID && c.ParentID == nil {
			all = append(all, c)
		}
	}

	// Сортируем по времени создания
	sort.Slice(all, func(i, j int) bool {
		return all[i].CreatedAt.Before(all[j].CreatedAt)
	})

	totalCount := len(all)
	edges := []domain.CommentEdge{}

	first := pagination.First
	if first <= 0 {
		first = domain.DefaultPageSize
	}

	startIdx := 0
	if pagination.After != nil {
		cursorStr := *pagination.After
		for i, c := range all {
			if pg.EncodeCursor(c.ID) == cursorStr {
				startIdx = i + 1
				break
			}
		}
	}

	endIdx := startIdx + first
	if endIdx > len(all) {
		endIdx = len(all)
	}

	for _, c := range all[startIdx:endIdx] {
		edges = append(edges, domain.CommentEdge{
			Cursor: pg.EncodeCursor(c.ID),
			Node:   *c,
		})
	}

	var endCursor *string
	if len(edges) > 0 {
		cursor := edges[len(edges)-1].Cursor
		endCursor = &cursor
	}

	return &domain.CommentConnection{
		Edges: edges,
		PageInfo: domain.PageInfo{
			HasNextPage: endIdx < totalCount,
			EndCursor:   endCursor,
		},
		TotalCount: totalCount,
	}, nil
}

func (r *CommentMemoryRepo) GetByParentID(ctx context.Context, parentID string) ([]*domain.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*domain.Comment
	for _, c := range r.comments {
		if c.ParentID != nil && *c.ParentID == parentID {
			result = append(result, c)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})

	return result, nil
}

func (r *CommentMemoryRepo) GetAllByPostID(ctx context.Context, postID string) ([]*domain.Comment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*domain.Comment
	for _, c := range r.comments {
		if c.PostID == postID {
			result = append(result, c)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})

	return result, nil
}
