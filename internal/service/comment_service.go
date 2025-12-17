package service

import (
	"advanced-blog-management-system/internal/errors/apperrors"
	"advanced-blog-management-system/internal/middleware"
	"advanced-blog-management-system/internal/model"
	"advanced-blog-management-system/internal/repository"
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type CommentService struct {
	repo *repository.CommentRepo
}

func NewCommentService(repo *repository.CommentRepo) *CommentService {
	return &CommentService{repo: repo}
}

// Create — обёртка для совместимости с handler
func (s *CommentService) Create(ctx context.Context, userID, postID int, content string) (*model.Comment, error) {
	req := &model.CommentCreateRequest{
		PostID:  postID,
		Content: content,
	}
	return s.CreateComment(ctx, req, userID)
}

// GetByPost — обёртка для совместимости с handler
func (s *CommentService) GetByPost(ctx context.Context, postID, limit, offset int) ([]*model.Comment, int, error) {
	if postID <= 0 {
		return nil, 0, apperrors.ErrInvalidPostID
	}

	// Ограничиваем limit
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	// Преобразуем offset в page: page = offset/limit + 1
	var page int
	if limit > 0 {
		page = offset/limit + 1
	} else {
		page = 1
	}

	return s.GetCommentsByPostID(ctx, postID, page, limit)
}

func (s *CommentService) CreateComment(ctx context.Context, req *model.CommentCreateRequest, authorID int) (*model.Comment, error) {
	if req.PostID <= 0 {
		return nil, apperrors.ErrInvalidPostID
	}

	content := strings.TrimSpace(req.Content)
	if content == "" {
		return nil, apperrors.ValidationError{Err: fmt.Errorf("content cannot be empty")}
	}
	if len(content) > 1000 {
		return nil, apperrors.ValidationError{Err: fmt.Errorf("content exceeds 1000 characters")}
	}

	comment := &model.Comment{
		PostID:   req.PostID,
		AuthorID: authorID,
		Content:  content,
	}

	if err := s.repo.Create(ctx, comment); err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	return comment, nil
}

func (s *CommentService) GetCommentByID(ctx context.Context, id int) (*model.Comment, error) {
	comment, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return comment, nil
}

func (s *CommentService) GetCommentsByPostID(ctx context.Context, postID int, page, limit int) ([]*model.Comment, int, error) {
	if postID <= 0 {
		return nil, 0, apperrors.ErrInvalidPostID
	}

	if limit > 100 {
		limit = 100
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit

	comments, err := s.repo.GetByPostID(ctx, postID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get comments: %w", err)
	}

	total, err := s.repo.GetCountByPostID(ctx, postID)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get total count: %w", err)
	}

	return comments, total, nil
}

func (s *CommentService) UpdateComment(ctx context.Context, id int, req *model.CommentUpdateRequest, authorID int) (*model.Comment, error) {
	content := strings.TrimSpace(req.Content)
	if content == "" {
		return nil, apperrors.ValidationError{Err: fmt.Errorf("content cannot be empty")}
	}
	if len(content) > 1000 {
		return nil, apperrors.ValidationError{Err: fmt.Errorf("content exceeds 1000 characters")}
	}

	comment, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if comment.AuthorID != authorID {
		return nil, apperrors.ErrForbidden
	}

	comment.Content = content
	if err := s.repo.Update(ctx, comment); err != nil {
		return nil, err
	}

	return comment, nil
}

func (s *CommentService) DeleteComment(ctx context.Context, id, authorID int) error {
	if err := s.repo.Delete(ctx, id, authorID); err != nil {
		return err
	}
	return nil
}

func ParsePostIDFromURL(path string) (int, error) {
	re := regexp.MustCompile(`/posts/(\d+)/comments`)
	matches := re.FindStringSubmatch(path)
	if len(matches) < 2 {
		return 0, apperrors.ErrInvalidPostID
	}
	return strconv.Atoi(matches[1])
}

func ExtractUserIDFromToken(ctx context.Context) (int, error) {
	userID, ok := ctx.Value(middleware.UserIDKey).(int)
	if !ok || userID <= 0 {
		return 0, apperrors.ErrUnauthorized
	}
	return userID, nil
}

func (s *CommentService) Authorize(ctx context.Context, commentID, expectedAuthorID int) error {
	comment, err := s.repo.GetByID(ctx, commentID)
	if err != nil {
		return err
	}

	if comment.AuthorID != expectedAuthorID {
		return apperrors.ErrForbidden
	}

	return nil
}
