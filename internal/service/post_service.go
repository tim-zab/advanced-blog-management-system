package service

import (
	"advanced-blog-management-system/internal/errors/apperrors"
	"advanced-blog-management-system/internal/model"
	"advanced-blog-management-system/internal/repository"
	"context"
	"fmt"
	"time"
)

type PostService struct {
	postRepo repository.PostRepository
	userRepo repository.UserRepository
}

func NewPostService(postRepo repository.PostRepository, userRepo repository.UserRepository) *PostService {
	return &PostService{
		postRepo: postRepo,
		userRepo: userRepo,
	}
}

func (s *PostService) Create(ctx context.Context, userID int, req *model.PostCreateRequest) (*model.Post, error) {
	if err := req.Validate(); err != nil {
		return nil, apperrors.ValidationError{Err: err}
	}

	// Определяем статус поста
	status := model.PostStatusPublished
	var publishAt *time.Time

	if req.PublishAt != nil {
		if req.PublishAt.After(time.Now()) {
			status = model.PostStatusDraft
			publishAt = req.PublishAt
		} else {
			// Если время публикации в прошлом, то устанавливаем как published и игнорируем publish_at
			status = model.PostStatusPublished
		}
	}

	post := &model.Post{
		Title:     req.Title,
		Content:   req.Content,
		AuthorID:  userID,
		Status:    status,
		PublishAt: publishAt,
	}

	if err := s.postRepo.Create(ctx, post); err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}

	return post, nil
}

// GetByID получает пост по ID. Для черновиков (draft) проверяет то, что запрашивает именно автор
// userID может быть 0 для неаутентифицированных пользователей
func (s *PostService) GetByID(ctx context.Context, id int, requestorID int) (*model.Post, error) {
	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Если пост является черновиком, то проверяем права доступа
	if post.Status == model.PostStatusDraft {
		// Неаутентифицированные пользователи не могут видеть черновики
		if requestorID == 0 {
			return nil, apperrors.ErrPostNotFound // Скрываем существование черновика
		}

		// Проверяем, является ли запрашивающий пользователь автором поста
		if post.AuthorID != requestorID {
			return nil, apperrors.ErrPostNotFound // Скрываем существование черновика от других пользователей
		}
	}

	return post, nil
}

func (s *PostService) GetAll(ctx context.Context, limit, offset int) ([]*model.Post, int, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	posts, err := s.postRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get posts: %w", err)
	}

	total, err := s.postRepo.GetTotalCount(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get total post count: %w", err)
	}

	return posts, total, nil
}

func (s *PostService) Update(ctx context.Context, id int, userID int, req *model.PostUpdateRequest) (*model.Post, error) {
	if err := req.Validate(); err != nil {
		return nil, apperrors.ValidationError{Err: err}
	}

	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if !post.CanBeEditedBy(userID) {
		return nil, apperrors.ErrForbidden
	}

	post.Title = req.Title
	post.Content = req.Content

	// Обновляем статус и время публикации, если переданы
	if req.Status != "" {
		post.Status = req.Status
	}
	if req.PublishAt != nil {
		post.PublishAt = req.PublishAt
	}

	if err := s.postRepo.Update(ctx, post); err != nil {
		return nil, err
	}

	return post, nil
}

func (s *PostService) Delete(ctx context.Context, id int, userID int) error {
	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if !post.CanBeDeletedBy(userID) {
		return apperrors.ErrForbidden
	}

	if err := s.postRepo.Delete(ctx, id); err != nil {
		return err
	}

	return nil
}

func (s *PostService) GetByAuthor(ctx context.Context, authorID int, limit, offset int) ([]*model.Post, int, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	posts, err := s.postRepo.GetByAuthorID(ctx, authorID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get posts by author: %w", err)
	}

	total, err := s.postRepo.GetTotalCountByAuthorID(ctx, authorID)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get total post count by author: %w", err)
	}

	return posts, total, nil
}

// GetScheduledPosts получает отложенные посты (для админов)
func (s *PostService) GetScheduledPosts(ctx context.Context) ([]*model.Post, error) {
	return s.postRepo.GetScheduledPosts(ctx)
}
