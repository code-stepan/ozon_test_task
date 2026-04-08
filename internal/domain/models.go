package domain

import "time"

const DefaultPageSize = 20

type Post struct {
	ID               string    `json:"id"`
	Title            string    `json:"title"`
	Content          string    `json:"content"`
	AuthorID         string    `json:"author_id"`
	CommentsDisabled bool      `json:"comments_disabled"`
	CreatedAt        time.Time `json:"created_at"`
}

type Comment struct {
	ID        string    `json:"id"`
	PostID    string    `json:"post_id"`
	ParentID  *string   `json:"parent_id,omitempty"`
	AuthorID  string    `json:"author_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	Children  []Comment `json:"children,omitempty"`
}

type CreatePostInput struct {
	Title            string `json:"title"`
	Content          string `json:"content"`
	AuthorID         string `json:"author_id"`
	CommentsDisabled bool   `json:"comments_disabled"`
}

type CreateCommentInput struct {
	PostID   string  `json:"post_id"`
	ParentID *string `json:"parent_id,omitempty"`
	AuthorID string  `json:"author_id"`
	Content  string  `json:"content"`
}

type PageInput struct {
	First int     `json:"first"`
	After *string `json:"after,omitempty"`
}

type PageInfo struct {
	HasNextPage bool    `json:"has_next_page"`
	EndCursor   *string `json:"end_cursor"`
}

type CommentEdge struct {
	Cursor string  `json:"cursor"`
	Node   Comment `json:"node"`
}

type CommentConnection struct {
	Edges      []CommentEdge `json:"edges"`
	PageInfo   PageInfo      `json:"page_info"`
	TotalCount int           `json:"total_count"`
}
