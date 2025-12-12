package service

import (
	"advanced-blog-management-system/internal/errors/apperrors"
	"advanced-blog-management-system/internal/model"
	"advanced-blog-management-system/internal/repository"
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostService_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	postRepo := repository.NewPostRepo(db)
	userRepo := repository.NewUserRepo(db)
	service := NewPostService(postRepo, userRepo)
	ctx := context.Background()

	tests := []struct {
		name          string
		userID        int
		req           *model.PostCreateRequest
		mockSetup     func()
		expectedError bool
	}{
		{
			name:   "Success - create published post",
			userID: 1,
			req: &model.PostCreateRequest{
				Title:   "Published Post",
				Content: "Content",
			},
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id"}).AddRow(1)
				mock.ExpectQuery(`INSERT INTO posts \(title, content, author_id, status, publish_at, created_at, updated_at\) VALUES \(\$1, \$2, \$3, \$4, \$5, \$6, \$7\) RETURNING id`).
					WithArgs("Published Post", "Content", 1, "published", nil, sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnRows(rows)
			},
			expectedError: false,
		},
		{
			name:   "Success - create scheduled post",
			userID: 1,
			req: &model.PostCreateRequest{
				Title:     "Scheduled Post",
				Content:   "Content",
				PublishAt: func() *time.Time { t := time.Now().Add(24 * time.Hour); return &t }(),
			},
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id"}).AddRow(1)
				mock.ExpectQuery(`INSERT INTO posts \(title, content, author_id, status, publish_at, created_at, updated_at\) VALUES \(\$1, \$2, \$3, \$4, \$5, \$6, \$7\) RETURNING id`).
					WithArgs("Scheduled Post", "Content", 1, "draft", sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnRows(rows)
			},
			expectedError: false,
		},
		{
			name:   "Success - create post with past publish_at becomes published",
			userID: 1,
			req: &model.PostCreateRequest{
				Title:     "Past Scheduled Post",
				Content:   "Content",
				PublishAt: func() *time.Time { t := time.Now().Add(-1 * time.Hour); return &t }(),
			},
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id"}).AddRow(1)
				mock.ExpectQuery(`INSERT INTO posts \(title, content, author_id, status, publish_at, created_at, updated_at\) VALUES \(\$1, \$2, \$3, \$4, \$5, \$6, \$7\) RETURNING id`).
					WithArgs("Past Scheduled Post", "Content", 1, "published", nil, sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnRows(rows)
			},
			expectedError: false,
		},
		{
			name:   "Error - invalid title (empty)",
			userID: 1,
			req: &model.PostCreateRequest{
				Title:   "",
				Content: "Content",
			},
			mockSetup:     func() {},
			expectedError: true,
		},
		{
			name:   "Error - invalid content (empty)",
			userID: 1,
			req: &model.PostCreateRequest{
				Title:   "Valid Title",
				Content: "",
			},
			mockSetup:     func() {},
			expectedError: true,
		},
		{
			name:   "Error - database error",
			userID: 1,
			req: &model.PostCreateRequest{
				Title:   "Error Post",
				Content: "Content",
			},
			mockSetup: func() {
				mock.ExpectQuery(`INSERT INTO posts \(title, content, author_id, status, publish_at, created_at, updated_at\) VALUES \(\$1, \$2, \$3, \$4, \$5, \$6, \$7\) RETURNING id`).
					WithArgs("Error Post", "Content", 1, "published", nil, sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			post, err := service.Create(ctx, tt.userID, tt.req)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, post)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, post)
				assert.Equal(t, tt.req.Title, post.Title)
				assert.Equal(t, tt.req.Content, post.Content)
				assert.Equal(t, tt.userID, post.AuthorID)
				assert.Greater(t, post.ID, 0)
				assert.WithinDuration(t, time.Now(), post.CreatedAt, time.Second)
				assert.WithinDuration(t, time.Now(), post.UpdatedAt, time.Second)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestPostService_GetByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	postRepo := repository.NewPostRepo(db)
	userRepo := repository.NewUserRepo(db)
	service := NewPostService(postRepo, userRepo)
	ctx := context.Background()
	now := time.Now()

	tests := []struct {
		name             string
		id               int
		requestorID      int
		postStatus       string
		postAuthorID     int
		mockSetup        func()
		expectedError    bool
		expectedNotFound bool
	}{
		{
			name:         "Success - get published post",
			id:           1,
			requestorID:  0,
			postStatus:   "published",
			postAuthorID: 1,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Published Post", "Content", 1, "published", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)
			},
			expectedError:    false,
			expectedNotFound: false,
		},
		{
			name:         "Success - get draft post as author",
			id:           1,
			requestorID:  1,
			postStatus:   "draft",
			postAuthorID: 1,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Draft Post", "Content", 1, "draft", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)
			},
			expectedError:    false,
			expectedNotFound: false,
		},
		{
			name:         "Error - get draft post as different user",
			id:           1,
			requestorID:  2,
			postStatus:   "draft",
			postAuthorID: 1,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Draft Post", "Content", 1, "draft", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)
			},
			expectedError:    true,
			expectedNotFound: true,
		},
		{
			name:         "Error - get draft post as anonymous",
			id:           1,
			requestorID:  0,
			postStatus:   "draft",
			postAuthorID: 1,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Draft Post", "Content", 1, "draft", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)
			},
			expectedError:    true,
			expectedNotFound: true,
		},
		{
			name:         "Error - post not found",
			id:           999,
			requestorID:  0,
			postStatus:   "",
			postAuthorID: 0,
			mockSetup: func() {
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE id = \$1`).
					WithArgs(999).
					WillReturnError(sql.ErrNoRows)
			},
			expectedError:    true,
			expectedNotFound: true,
		},
		{
			name:         "Error - database error",
			id:           1,
			requestorID:  0,
			postStatus:   "published",
			postAuthorID: 1,
			mockSetup: func() {
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE id = \$1`).
					WithArgs(1).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError:    true,
			expectedNotFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			post, err := service.GetByID(ctx, tt.id, tt.requestorID)

			if tt.expectedNotFound {
				assert.Nil(t, post)
				if tt.expectedError {
					assert.Error(t, err)
					assert.ErrorIs(t, err, apperrors.ErrPostNotFound)
				}
			} else {
				if tt.expectedError {
					assert.Error(t, err)
					assert.Nil(t, post)
				} else {
					assert.NoError(t, err)
					assert.NotNil(t, post)
					assert.Equal(t, tt.id, post.ID)
				}
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestPostService_GetAll(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	postRepo := repository.NewPostRepo(db)
	userRepo := repository.NewUserRepo(db)
	service := NewPostService(postRepo, userRepo)
	ctx := context.Background()
	now := time.Now()

	tests := []struct {
		name           string
		limit          int
		offset         int
		mockSetup      func()
		expectedError  bool
		expectedCount  int
		expectedOutput []*model.Post
	}{
		{
			name:   "Success - get published posts",
			limit:  10,
			offset: 0,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Post 1", "Content 1", 1, "published", nil, now, now).
					AddRow(2, "Post 2", "Content 2", 1, "published", nil, now.Add(time.Hour), now.Add(time.Hour))
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE status = 'published' ORDER BY created_at DESC LIMIT \$1 OFFSET \$2`).
					WithArgs(10, 0).
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM posts WHERE status = 'published'`).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
			},
			expectedError: false,
			expectedCount: 2,
			expectedOutput: []*model.Post{
				{ID: 1, Title: "Post 1", Content: "Content 1", AuthorID: 1},
				{ID: 2, Title: "Post 2", Content: "Content 2", AuthorID: 1},
			},
		},
		{
			name:   "Success - get posts with high limit",
			limit:  150,
			offset: 0,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Post", "Content", 1, "published", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE status = 'published' ORDER BY created_at DESC LIMIT \$1 OFFSET \$2`).
					WithArgs(100, 0). // лимит 100
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM posts WHERE status = 'published'`).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
			},
			expectedError: false,
			expectedCount: 1,
			expectedOutput: []*model.Post{
				{ID: 1, Title: "Post", Content: "Content", AuthorID: 1},
			},
		},
		{
			name:   "Success - get posts with negative limit",
			limit:  -1,
			offset: 0,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Post", "Content", 1, "published", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE status = 'published' ORDER BY created_at DESC LIMIT \$1 OFFSET \$2`).
					WithArgs(10, 0). // дефолт 10
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM posts WHERE status = 'published'`).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
			},
			expectedError: false,
			expectedCount: 1,
			expectedOutput: []*model.Post{
				{ID: 1, Title: "Post", Content: "Content", AuthorID: 1},
			},
		},
		{
			name:   "Success - get posts with negative offset",
			limit:  10,
			offset: -5,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Post", "Content", 1, "published", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE status = 'published' ORDER BY created_at DESC LIMIT \$1 OFFSET \$2`).
					WithArgs(10, 0). // дефолт 0
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM posts WHERE status = 'published'`).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
			},
			expectedError: false,
			expectedCount: 1,
			expectedOutput: []*model.Post{
				{ID: 1, Title: "Post", Content: "Content", AuthorID: 1},
			},
		},
		{
			name:   "Error - database error on fetch",
			limit:  10,
			offset: 0,
			mockSetup: func() {
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE status = 'published' ORDER BY created_at DESC LIMIT \$1 OFFSET \$2`).
					WithArgs(10, 0).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError:  true,
			expectedCount:  0,
			expectedOutput: nil,
		},
		{
			name:   "Error - database error on count",
			limit:  10,
			offset: 0,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Post", "Content", 1, "published", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE status = 'published' ORDER BY created_at DESC LIMIT \$1 OFFSET \$2`).
					WithArgs(10, 0).
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM posts WHERE status = 'published'`).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError:  true,
			expectedCount:  0,
			expectedOutput: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			posts, total, err := service.GetAll(ctx, tt.limit, tt.offset)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, posts)
				assert.Equal(t, 0, total)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, len(tt.expectedOutput), len(posts))
				assert.Equal(t, tt.expectedCount, total)

				for i, expected := range tt.expectedOutput {
					assert.Equal(t, expected.ID, posts[i].ID)
					assert.Equal(t, expected.Title, posts[i].Title)
					assert.Equal(t, expected.Content, posts[i].Content)
					assert.Equal(t, expected.AuthorID, posts[i].AuthorID)
				}
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestPostService_Update(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	postRepo := repository.NewPostRepo(db)
	userRepo := repository.NewUserRepo(db)
	service := NewPostService(postRepo, userRepo)
	ctx := context.Background()
	now := time.Now()

	tests := []struct {
		name          string
		id            int
		userID        int
		req           *model.PostUpdateRequest
		postAuthorID  int
		mockSetup     func()
		expectedError bool
	}{
		{
			name:   "Success - update post",
			id:     1,
			userID: 1,
			req: &model.PostUpdateRequest{
				Title:   "Updated Title",
				Content: "Updated Content",
			},
			postAuthorID: 1,
			mockSetup: func() {
				// First: Get post
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Old Title", "Old Content", 1, "published", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)

				// Then: Update
				mock.ExpectExec(`UPDATE posts SET title = \$1, content = \$2, status = \$3, publish_at = \$4, updated_at = \$5 WHERE id = \$6`).
					WithArgs("Updated Title", "Updated Content", "published", nil, sqlmock.AnyArg(), 1).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			expectedError: false,
		},
		{
			name:   "Success - update post with status and publish_at",
			id:     1,
			userID: 1,
			req: &model.PostUpdateRequest{
				Title:     "Updated Title",
				Content:   "Updated Content",
				Status:    "draft",
				PublishAt: func() *time.Time { t := time.Now().Add(24 * time.Hour); return &t }(),
			},
			postAuthorID: 1,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Old Title", "Old Content", 1, "published", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)

				mock.ExpectExec(`UPDATE posts SET title = \$1, content = \$2, status = \$3, publish_at = \$4, updated_at = \$5 WHERE id = \$6`).
					WithArgs("Updated Title", "Updated Content", "draft", sqlmock.AnyArg(), sqlmock.AnyArg(), 1).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			expectedError: false,
		},
		{
			name:   "Error - invalid title",
			id:     1,
			userID: 1,
			req: &model.PostUpdateRequest{
				Title:   "",
				Content: "Content",
			},
			postAuthorID:  1,
			mockSetup:     func() {},
			expectedError: true,
		},
		{
			name:   "Error - invalid content",
			id:     1,
			userID: 1,
			req: &model.PostUpdateRequest{
				Title:   "Title",
				Content: "",
			},
			postAuthorID:  1,
			mockSetup:     func() {},
			expectedError: true,
		},
		{
			name:   "Error - post not found",
			id:     999,
			userID: 1,
			req: &model.PostUpdateRequest{
				Title:   "Updated Title",
				Content: "Updated Content",
			},
			postAuthorID: 1,
			mockSetup: func() {
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE id = \$1`).
					WithArgs(999).
					WillReturnError(sql.ErrNoRows)
			},
			expectedError: true,
		},
		{
			name:   "Error - unauthorized user",
			id:     1,
			userID: 2,
			req: &model.PostUpdateRequest{
				Title:   "Updated Title",
				Content: "Updated Content",
			},
			postAuthorID: 1,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Title", "Content", 1, "published", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)
			},
			expectedError: true,
		},
		{
			name:   "Error - database update error",
			id:     1,
			userID: 1,
			req: &model.PostUpdateRequest{
				Title:   "Updated Title",
				Content: "Updated Content",
			},
			postAuthorID: 1,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Old Title", "Old Content", 1, "published", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)

				mock.ExpectExec(`UPDATE posts SET title = \$1, content = \$2, status = \$3, publish_at = \$4, updated_at = \$5 WHERE id = \$6`).
					WithArgs("Updated Title", "Updated Content", "published", nil, sqlmock.AnyArg(), 1).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			post, err := service.Update(ctx, tt.id, tt.userID, tt.req)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, post)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, post)
				assert.Equal(t, tt.req.Title, post.Title)
				assert.Equal(t, tt.req.Content, post.Content)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestPostService_Delete(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	postRepo := repository.NewPostRepo(db)
	userRepo := repository.NewUserRepo(db)
	service := NewPostService(postRepo, userRepo)
	ctx := context.Background()

	tests := []struct {
		name          string
		id            int
		userID        int
		postAuthorID  int
		mockSetup     func()
		expectedError bool
	}{
		{
			name:         "Success - delete post",
			id:           1,
			userID:       1,
			postAuthorID: 1,
			mockSetup: func() {
				// 1. получаем пост
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Post", "Content", 1, "published", nil, time.Now(), time.Now())
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)

				// 2. потом удаляем
				mock.ExpectExec(`DELETE FROM posts WHERE id = \$1`).
					WithArgs(1).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			expectedError: false,
		},
		{
			name:         "Error - post not found",
			id:           999,
			userID:       1,
			postAuthorID: 1,
			mockSetup: func() {
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE id = \$1`).
					WithArgs(999).
					WillReturnError(sql.ErrNoRows)
			},
			expectedError: true,
		},
		{
			name:         "Error - unauthorized user",
			id:           1,
			userID:       2,
			postAuthorID: 1,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Post", "Content", 1, "published", nil, time.Now(), time.Now())
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)
			},
			expectedError: true,
		},
		{
			name:         "Error - database delete error",
			id:           1,
			userID:       1,
			postAuthorID: 1,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Post", "Content", 1, "published", nil, time.Now(), time.Now())
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)

				mock.ExpectExec(`DELETE FROM posts WHERE id = \$1`).
					WithArgs(1).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			err := service.Delete(ctx, tt.id, tt.userID)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestPostService_GetByAuthor(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	postRepo := repository.NewPostRepo(db)
	userRepo := repository.NewUserRepo(db)
	service := NewPostService(postRepo, userRepo)
	ctx := context.Background()
	now := time.Now()

	tests := []struct {
		name           string
		authorID       int
		limit          int
		offset         int
		mockSetup      func()
		expectedError  bool
		expectedCount  int
		expectedOutput []*model.Post
	}{
		{
			name:     "Success - get posts by author",
			authorID: 1,
			limit:    10,
			offset:   0,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Post 1", "Content 1", 1, "published", nil, now, now).
					AddRow(2, "Post 2", "Content 2", 1, "published", nil, now.Add(time.Hour), now.Add(time.Hour))
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE author_id = \$1 AND status = 'published' ORDER BY created_at DESC LIMIT \$2 OFFSET \$3`).
					WithArgs(1, 10, 0).
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM posts WHERE author_id = \$1 AND status = 'published'`).
					WithArgs(1).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
			},
			expectedError: false,
			expectedCount: 2,
			expectedOutput: []*model.Post{
				{ID: 1, Title: "Post 1", Content: "Content 1", AuthorID: 1},
				{ID: 2, Title: "Post 2", Content: "Content 2", AuthorID: 1},
			},
		},
		{
			name:     "Success - get posts by author with high limit",
			authorID: 1,
			limit:    150,
			offset:   0,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Post", "Content", 1, "published", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE author_id = \$1 AND status = 'published' ORDER BY created_at DESC LIMIT \$2 OFFSET \$3`).
					WithArgs(1, 100, 0). // лимит 100
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM posts WHERE author_id = \$1 AND status = 'published'`).
					WithArgs(1).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
			},
			expectedError: false,
			expectedCount: 1,
			expectedOutput: []*model.Post{
				{ID: 1, Title: "Post", Content: "Content", AuthorID: 1},
			},
		},
		{
			name:     "Success - get posts by author with negative limit",
			authorID: 1,
			limit:    -1,
			offset:   0,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Post", "Content", 1, "published", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE author_id = \$1 AND status = 'published' ORDER BY created_at DESC LIMIT \$2 OFFSET \$3`).
					WithArgs(1, 10, 0). // дефолт 10
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM posts WHERE author_id = \$1 AND status = 'published'`).
					WithArgs(1).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
			},
			expectedError: false,
			expectedCount: 1,
			expectedOutput: []*model.Post{
				{ID: 1, Title: "Post", Content: "Content", AuthorID: 1},
			},
		},
		{
			name:     "Success - get posts by author with negative offset",
			authorID: 1,
			limit:    10,
			offset:   -5,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Post", "Content", 1, "published", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE author_id = \$1 AND status = 'published' ORDER BY created_at DESC LIMIT \$2 OFFSET \$3`).
					WithArgs(1, 10, 0). // дефолт 0
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM posts WHERE author_id = \$1 AND status = 'published'`).
					WithArgs(1).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
			},
			expectedError: false,
			expectedCount: 1,
			expectedOutput: []*model.Post{
				{ID: 1, Title: "Post", Content: "Content", AuthorID: 1},
			},
		},
		{
			name:     "Error - database error on fetch",
			authorID: 1,
			limit:    10,
			offset:   0,
			mockSetup: func() {
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE author_id = \$1 AND status = 'published' ORDER BY created_at DESC LIMIT \$2 OFFSET \$3`).
					WithArgs(1, 10, 0).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError:  true,
			expectedCount:  0,
			expectedOutput: nil,
		},
		{
			name:     "Error - database error on count",
			authorID: 1,
			limit:    10,
			offset:   0,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Post", "Content", 1, "published", nil, now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE author_id = \$1 AND status = 'published' ORDER BY created_at DESC LIMIT \$2 OFFSET \$3`).
					WithArgs(1, 10, 0).
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM posts WHERE author_id = \$1 AND status = 'published'`).
					WithArgs(1).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError:  true,
			expectedCount:  0,
			expectedOutput: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			posts, total, err := service.GetByAuthor(ctx, tt.authorID, tt.limit, tt.offset)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, posts)
				assert.Equal(t, 0, total)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, len(tt.expectedOutput), len(posts))
				assert.Equal(t, tt.expectedCount, total)

				for i, expected := range tt.expectedOutput {
					assert.Equal(t, expected.ID, posts[i].ID)
					assert.Equal(t, expected.Title, posts[i].Title)
					assert.Equal(t, expected.Content, posts[i].Content)
					assert.Equal(t, expected.AuthorID, posts[i].AuthorID)
				}
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestPostService_GetScheduledPosts(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	postRepo := repository.NewPostRepo(db)
	userRepo := repository.NewUserRepo(db)
	service := NewPostService(postRepo, userRepo)
	ctx := context.Background()
	now := time.Now()

	tests := []struct {
		name           string
		mockSetup      func()
		expectedError  bool
		expectedOutput []*model.Post
	}{
		{
			name: "Success - get scheduled posts",
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Scheduled Post", "Content", 1, "draft", now, now, now).
					AddRow(2, "Another Post", "Content 2", 1, "draft", now.Add(time.Hour), now, now)
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE status = 'draft' AND publish_at IS NOT NULL AND publish_at <= NOW\(\) ORDER BY publish_at ASC`).
					WillReturnRows(rows)
			},
			expectedError: false,
			expectedOutput: []*model.Post{
				{ID: 1, Title: "Scheduled Post", Content: "Content", AuthorID: 1, Status: "draft", PublishAt: &now},
				{ID: 2, Title: "Another Post", Content: "Content 2", AuthorID: 1, Status: "draft", PublishAt: func() *time.Time { t := now.Add(time.Hour); return &t }()},
			},
		},
		{
			name: "Success - no scheduled posts",
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"})
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE status = 'draft' AND publish_at IS NOT NULL AND publish_at <= NOW\(\) ORDER BY publish_at ASC`).
					WillReturnRows(rows)
			},
			expectedError:  false,
			expectedOutput: []*model.Post{}, // Ожидаем пустой срез
		},
		{
			name: "Error - database error",
			mockSetup: func() {
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE status = 'draft' AND publish_at IS NOT NULL AND publish_at <= NOW\(\) ORDER BY publish_at ASC`).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError:  true,
			expectedOutput: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			posts, err := service.GetScheduledPosts(ctx)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, posts)
			} else {
				assert.NoError(t, err)
				// Здесь не проверяем на nil, т.к. метод может вернуть пустой срез вместо nil
				assert.Equal(t, len(tt.expectedOutput), len(posts))

				for i, expected := range tt.expectedOutput {
					assert.Equal(t, expected.ID, posts[i].ID)
					assert.Equal(t, expected.Title, posts[i].Title)
					assert.Equal(t, expected.Status, posts[i].Status)
					if expected.PublishAt != nil && posts[i].PublishAt != nil {
						assert.WithinDuration(t, *expected.PublishAt, *posts[i].PublishAt, time.Second)
					} else {
						assert.Equal(t, expected.PublishAt, posts[i].PublishAt)
					}
				}
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
