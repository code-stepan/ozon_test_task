package repository

import (
	"context"
	"database/sql"
	"fmt"
	"ozon-posts-api/internal/domain"
	pg "ozon-posts-api/pkg/pagination"
	"time"

	"github.com/google/uuid"
)

type CommentPostgresRepo struct {
	db *sql.DB
}

func NewCommentPostgresRepo(db *sql.DB) *CommentPostgresRepo {
	return &CommentPostgresRepo{db: db}
}

func (r *CommentPostgresRepo) Create(ctx context.Context, input domain.CreateCommentInput) (*domain.Comment, error) {
	id := uuid.New().String()
	now := time.Now()

	query := `
		INSERT INTO comments (id, post_id, parent_id, author_id, content, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, post_id, parent_id, author_id, content, created_at
	`

	comment := &domain.Comment{}
	var parentID sql.NullString
	if input.ParentID != nil {
		parentID = sql.NullString{String: *input.ParentID, Valid: true}
	}

	err := r.db.QueryRowContext(ctx, query, id, input.PostID, parentID, input.AuthorID, input.Content, now).Scan(
		&comment.ID, &comment.PostID, &parentID, &comment.AuthorID, &comment.Content, &comment.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	if parentID.Valid {
		comment.ParentID = &parentID.String
	}

	return comment, nil
}

func (r *CommentPostgresRepo) GetByPostID(ctx context.Context, postID string, pagination domain.PageInput) (*domain.CommentConnection, error) {
	first := pagination.First
	if first <= 0 {
		first = domain.DefaultPageSize
	}

	query := `
		SELECT id, post_id, parent_id, author_id, content, created_at
		FROM comments
		WHERE post_id = $1 AND parent_id IS NULL
		ORDER BY created_at ASC
		LIMIT $2
	`

	args := []interface{}{postID, first + 1}
	if pagination.After != nil {
		cursorID, err := pg.DecodeCursor(*pagination.After)
		if err != nil {
			return nil, err
		}

		query = `
			SELECT id, post_id, parent_id, author_id, content, created_at
			FROM comments
			WHERE post_id = $1 AND parent_id IS NULL AND created_at > (SELECT created_at FROM comments WHERE id = $2)
			ORDER BY created_at ASC
			LIMIT $3
		`
		args = []interface{}{postID, cursorID, first + 1}
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query comments: %w", err)
	}
	defer rows.Close()

	var comments []*domain.Comment
	for rows.Next() {
		c := &domain.Comment{}
		var parentID sql.NullString
		err := rows.Scan(&c.ID, &c.PostID, &parentID, &c.AuthorID, &c.Content, &c.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan comment: %w", err)
		}
		if parentID.Valid {
			c.ParentID = &parentID.String
		}
		comments = append(comments, c)
	}

	hasNextPage := len(comments) > first
	if hasNextPage {
		comments = comments[:first]
	}

	edges := make([]domain.CommentEdge, 0, len(comments))
	for _, c := range comments {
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

	totalCount, _ := r.countByPostID(ctx, postID)

	return &domain.CommentConnection{
		Edges:      edges,
		PageInfo:   domain.PageInfo{HasNextPage: hasNextPage, EndCursor: endCursor},
		TotalCount: totalCount,
	}, nil
}

func (r *CommentPostgresRepo) GetByParentID(ctx context.Context, parentID string) ([]*domain.Comment, error) {
	query := `
		SELECT id, post_id, parent_id, author_id, content, created_at
		FROM comments
		WHERE parent_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, parentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query child comments: %w", err)
	}
	defer rows.Close()

	var comments []*domain.Comment
	for rows.Next() {
		c := &domain.Comment{}
		var pID sql.NullString
		err := rows.Scan(&c.ID, &c.PostID, &pID, &c.AuthorID, &c.Content, &c.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan comment: %w", err)
		}
		if pID.Valid {
			c.ParentID = &pID.String
		}
		comments = append(comments, c)
	}

	return comments, nil
}

func (r *CommentPostgresRepo) countByPostID(ctx context.Context, postID string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM comments WHERE post_id = $1`, postID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *CommentPostgresRepo) GetAllByPostID(ctx context.Context, postID string) ([]*domain.Comment, error) {
	query := `
		SELECT id, post_id, parent_id, author_id, content, created_at
		FROM comments
		WHERE post_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to query all comments: %w", err)
	}
	defer rows.Close()

	var comments []*domain.Comment
	for rows.Next() {
		c := &domain.Comment{}
		var parentID sql.NullString
		err := rows.Scan(&c.ID, &c.PostID, &parentID, &c.AuthorID, &c.Content, &c.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan comment: %w", err)
		}
		if parentID.Valid {
			c.ParentID = &parentID.String
		}
		comments = append(comments, c)
	}

	return comments, nil
}
