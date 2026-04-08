package service

import (
	"context"
	"errors"
	"ozon-posts-api/internal/domain"
	"ozon-posts-api/internal/repository"
	pg "ozon-posts-api/pkg/pagination"
)

const MaxCommentDepth = 20

type CommentService struct {
	commentRepo repository.CommentRepository
	postRepo    repository.PostRepository
}

func NewCommentService(commentRepo repository.CommentRepository, postRepo repository.PostRepository) *CommentService {
	return &CommentService{
		commentRepo: commentRepo,
		postRepo:    postRepo,
	}
}

func (s *CommentService) CreateComment(ctx context.Context, input domain.CreateCommentInput) (*domain.Comment, error) {
	if input.PostID == "" {
		return nil, errors.New("post_id is required")
	}
	if input.AuthorID == "" {
		return nil, errors.New("author_id is required")
	}
	if input.Content == "" {
		return nil, errors.New("content is required")
	}
	if len(input.Content) > 2000 {
		return nil, errors.New("comment content must not exceed 2000 characters")
	}

	post, err := s.postRepo.GetByID(ctx, input.PostID)
	if err != nil {
		return nil, err
	}

	if post.CommentsDisabled {
		return nil, errors.New("comments are disabled for this post")
	}

	if input.ParentID != nil {
		allComments, err := s.commentRepo.GetAllByPostID(ctx, input.PostID)
		if err != nil {
			return nil, errors.New("failed to verify parent comment")
		}

		parentDepth, found := s.getCommentDepth(allComments, *input.ParentID)
		if !found {
			return nil, errors.New("parent comment does not exist")
		}
		if parentDepth+1 >= MaxCommentDepth {
			return nil, errors.New("maximum comment depth exceeded")
		}
	}

	comment, err := s.commentRepo.Create(ctx, input)
	if err != nil {
		return nil, err
	}

	return comment, nil
}

func (s *CommentService) GetCommentsByPostID(ctx context.Context, postID string, pagination domain.PageInput) (*domain.CommentConnection, error) {
	if postID == "" {
		return nil, errors.New("post_id is required")
	}

	_, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return nil, err
	}

	allComments, err := s.commentRepo.GetAllByPostID(ctx, postID)
	if err != nil {
		return nil, err
	}

	commentMap := buildCommentTree(allComments)

	var rootComments []*domain.Comment
	for _, c := range allComments {
		if c.ParentID == nil {
			if children, ok := commentMap[c.ID]; ok {
				c.Children = children
			}
			rootComments = append(rootComments, c)
		}
	}

	first := pagination.First
	if first <= 0 {
		first = domain.DefaultPageSize
	}

	totalCount := len(rootComments)
	edges := []domain.CommentEdge{}

	startIdx := 0
	if pagination.After != nil {
		cursorStr := *pagination.After
		for i, c := range rootComments {
			if encodeCursor(c.ID) == cursorStr {
				startIdx = i + 1
				break
			}
		}
	}

	endIdx := startIdx + first
	if endIdx > len(rootComments) {
		endIdx = len(rootComments)
	}

	for _, c := range rootComments[startIdx:endIdx] {
		edges = append(edges, domain.CommentEdge{
			Cursor: encodeCursor(c.ID),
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

func buildCommentTree(comments []*domain.Comment) map[string][]domain.Comment {
	byParent := make(map[string][]*domain.Comment)
	commentMap := make(map[string]*domain.Comment)
	for _, c := range comments {
		commentMap[c.ID] = c
		if c.ParentID != nil {
			byParent[*c.ParentID] = append(byParent[*c.ParentID], c)
		}
	}

	var buildChildren func(parentID string) []domain.Comment
	buildChildren = func(parentID string) []domain.Comment {
		children := byParent[parentID]
		if len(children) == 0 {
			return nil
		}
		var result []domain.Comment
		for _, child := range children {
			copyComment := *child
			copyComment.Children = buildChildren(child.ID)
			result = append(result, copyComment)
		}
		return result
	}

	tree := make(map[string][]domain.Comment)
	for parentID := range byParent {
		tree[parentID] = buildChildren(parentID)
	}
	return tree
}

func (s *CommentService) getCommentDepth(comments []*domain.Comment, commentID string) (int, bool) {
	commentMap := make(map[string]*domain.Comment)
	for _, c := range comments {
		commentMap[c.ID] = c
	}

	// Поднимаемся по родителям, считая глубину
	depth := 0
	currentID := commentID
	visited := make(map[string]bool) // защита от циклов

	for {
		c, ok := commentMap[currentID]
		if !ok {
			return 0, false
		}
		if visited[currentID] {
			return depth, true
		}
		visited[currentID] = true

		if c.ParentID == nil {
			return depth, true
		}
		depth++
		currentID = *c.ParentID
	}
}

func encodeCursor(id string) string {
	return pg.EncodeCursor(id)
}
