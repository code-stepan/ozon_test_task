package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"ozon-posts-api/internal/domain"
	"time"

	"github.com/google/uuid"
)

type PostPostgresRepo struct {
	db *sql.DB
}

func NewPostPostgresRepo(db *sql.DB) *PostPostgresRepo {
	return &PostPostgresRepo{db: db}
}

func (r *PostPostgresRepo) Create(ctx context.Context, input domain.CreatePostInput) (*domain.Post, error) {
	id := uuid.New().String()
	now := time.Now()

	query := `
		INSERT INTO posts (id, title, content, author_id, comments_disabled, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, title, content, author_id, comments_disabled, created_at
	`

	post := &domain.Post{}
	err := r.db.QueryRowContext(ctx, query, id, input.Title, input.Content, input.AuthorID, input.CommentsDisabled, now).Scan(
		&post.ID, &post.Title, &post.Content, &post.AuthorID, &post.CommentsDisabled, &post.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}

	return post, nil
}

func (r *PostPostgresRepo) GetByID(ctx context.Context, id string) (*domain.Post, error) {
	query := `SELECT id, title, content, author_id, comments_disabled, created_at FROM posts WHERE id = $1`

	post := &domain.Post{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&post.ID, &post.Title, &post.Content, &post.AuthorID, &post.CommentsDisabled, &post.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("post not found")
		}
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	return post, nil
}

func (r *PostPostgresRepo) List(ctx context.Context) ([]*domain.Post, error) {
	query := `SELECT id, title, content, author_id, comments_disabled, created_at FROM posts ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list posts: %w", err)
	}
	defer rows.Close()

	var posts []*domain.Post
	for rows.Next() {
		post := &domain.Post{}
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.AuthorID, &post.CommentsDisabled, &post.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post: %w", err)
		}
		posts = append(posts, post)
	}

	return posts, nil
}

func (r *PostPostgresRepo) Update(ctx context.Context, id string, updates map[string]interface{}) (*domain.Post, error) {
	disabled := false
	if val, ok := updates["comments_disabled"].(bool); ok {
		disabled = val
	}

	query := `UPDATE posts SET comments_disabled = $1 WHERE id = $2`

	result, err := r.db.ExecContext(ctx, query, disabled, id)
	if err != nil {
		return nil, fmt.Errorf("failed to update post: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return nil, errors.New("post not found")
	}

	return r.GetByID(ctx, id)
}
