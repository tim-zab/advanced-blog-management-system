package service

import (
	"advanced-blog-management-system/internal/errors/apperrors"
	"advanced-blog-management-system/internal/middleware"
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

func TestCommentService_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := repository.NewCommentRepo(db)
	service := NewCommentService(repo)
	ctx := context.Background()

	now := time.Now()
	validPostID := 1
	validUserID := 1
	validContent := "This is a great comment!"

	tests := []struct {
		name           string
		userID         int
		postID         int
		content        string
		mockSetup      func()
		expectedError  bool
		expectedOutput *model.Comment
	}{
		{
			name:    "Success - create comment",
			userID:  validUserID,
			postID:  validPostID,
			content: validContent,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id"}).AddRow(1)
				mock.ExpectQuery(`INSERT INTO comments \(post_id, author_id, content, created_at, updated_at\) VALUES \(\$1, \$2, \$3, \$4, \$5\) RETURNING id`).
					WithArgs(validPostID, validUserID, validContent, sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnRows(rows)
			},
			expectedError: false,
			expectedOutput: &model.Comment{
				ID:        1,
				PostID:    validPostID,
				AuthorID:  validUserID,
				Content:   validContent,
				CreatedAt: now,
				UpdatedAt: now,
			},
		},
		{
			name:    "Error - invalid post ID",
			userID:  validUserID,
			postID:  0,
			content: validContent,
			mockSetup: func() {
				// Обращение к DB не ожидается
			},
			expectedError:  true,
			expectedOutput: nil,
		},
		{
			name:    "Error - empty content",
			userID:  validUserID,
			postID:  validPostID,
			content: "",
			mockSetup: func() {
				// Обращение к DB не ожидается
			},
			expectedError:  true,
			expectedOutput: nil,
		},
		{
			name:    "Error - content too long",
			userID:  validUserID,
			postID:  validPostID,
			content: string(make([]byte, 1001)),
			mockSetup: func() {
				// Обращение к DB не ожидается
			},
			expectedError:  true,
			expectedOutput: nil,
		},
		{
			name:    "Error - database error",
			userID:  validUserID,
			postID:  validPostID,
			content: validContent,
			mockSetup: func() {
				mock.ExpectQuery(`INSERT INTO comments \(post_id, author_id, content, created_at, updated_at\) VALUES \(\$1, \$2, \$3, \$4, \$5\) RETURNING id`).
					WithArgs(validPostID, validUserID, validContent, sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError:  true,
			expectedOutput: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			comment, err := service.Create(ctx, tt.userID, tt.postID, tt.content)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, comment)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, comment)
				assert.Equal(t, tt.expectedOutput.PostID, comment.PostID)
				assert.Equal(t, tt.expectedOutput.AuthorID, comment.AuthorID)
				assert.Equal(t, tt.expectedOutput.Content, comment.Content)
				assert.Greater(t, comment.ID, 0)
				assert.WithinDuration(t, now, comment.CreatedAt, time.Second)
				assert.WithinDuration(t, now, comment.UpdatedAt, time.Second)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestCommentService_GetByPost(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := repository.NewCommentRepo(db)
	service := NewCommentService(repo)
	ctx := context.Background()

	tests := []struct {
		name           string
		postID         int
		limit          int
		offset         int
		mockSetup      func()
		expectedError  bool
		expectedCount  int
		expectedOutput []*model.Comment
	}{
		{
			name:   "Success - get comments with default pagination",
			postID: 1,
			limit:  10,
			offset: 0,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "content", "post_id", "author_id", "created_at", "updated_at"}).
					AddRow(1, "First comment", 1, 1, time.Now(), time.Now()).
					AddRow(2, "Second comment", 1, 2, time.Now(), time.Now())
				mock.ExpectQuery(`SELECT id, content, post_id, author_id, created_at, updated_at FROM comments WHERE post_id = \$1 ORDER BY created_at ASC LIMIT \$2 OFFSET \$3`).
					WithArgs(1, 10, 0).
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM comments WHERE post_id = \$1`).
					WithArgs(1).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
			},
			expectedError: false,
			expectedCount: 2,
			expectedOutput: []*model.Comment{
				{ID: 1, Content: "First comment", PostID: 1, AuthorID: 1},
				{ID: 2, Content: "Second comment", PostID: 1, AuthorID: 2},
			},
		},
		{
			name:   "Success - get comments with high limit",
			postID: 1,
			limit:  150,
			offset: 0,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "content", "post_id", "author_id", "created_at", "updated_at"}).
					AddRow(1, "Comment", 1, 1, time.Now(), time.Now())
				mock.ExpectQuery(`SELECT id, content, post_id, author_id, created_at, updated_at FROM comments WHERE post_id = \$1 ORDER BY created_at ASC LIMIT \$2 OFFSET \$3`).
					WithArgs(1, 100, 0). // Лимит ограничен 100
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM comments WHERE post_id = \$1`).
					WithArgs(1).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
			},
			expectedError: false,
			expectedCount: 1,
			expectedOutput: []*model.Comment{
				{ID: 1, Content: "Comment", PostID: 1, AuthorID: 1},
			},
		},
		{
			name:   "Success - get comments with negative limit",
			postID: 1,
			limit:  -1,
			offset: 0,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "content", "post_id", "author_id", "created_at", "updated_at"}).
					AddRow(1, "Comment", 1, 1, time.Now(), time.Now())
				mock.ExpectQuery(`SELECT id, content, post_id, author_id, created_at, updated_at FROM comments WHERE post_id = \$1 ORDER BY created_at ASC LIMIT \$2 OFFSET \$3`).
					WithArgs(1, 10, 0). // по умолчанию 10
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM comments WHERE post_id = \$1`).
					WithArgs(1).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
			},
			expectedError: false,
			expectedCount: 1,
			expectedOutput: []*model.Comment{
				{ID: 1, Content: "Comment", PostID: 1, AuthorID: 1},
			},
		},
		{
			name:   "Error - invalid post ID",
			postID: 0,
			limit:  10,
			offset: 0,
			mockSetup: func() {
				// Обращение к БД не ожидаем
			},
			expectedError:  true,
			expectedCount:  0,
			expectedOutput: nil,
		},
		{
			name:   "Error - database error on fetch",
			postID: 1,
			limit:  10,
			offset: 0,
			mockSetup: func() {
				mock.ExpectQuery(`SELECT id, content, post_id, author_id, created_at, updated_at FROM comments WHERE post_id = \$1 ORDER BY created_at ASC LIMIT \$2 OFFSET \$3`).
					WithArgs(1, 10, 0).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError:  true,
			expectedCount:  0,
			expectedOutput: nil,
		},
		{
			name:   "Error - database error on count",
			postID: 1,
			limit:  10,
			offset: 0,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "content", "post_id", "author_id", "created_at", "updated_at"}).
					AddRow(1, "Comment", 1, 1, time.Now(), time.Now())
				mock.ExpectQuery(`SELECT id, content, post_id, author_id, created_at, updated_at FROM comments WHERE post_id = \$1 ORDER BY created_at ASC LIMIT \$2 OFFSET \$3`).
					WithArgs(1, 10, 0).
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM comments WHERE post_id = \$1`).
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

			comments, total, err := service.GetByPost(ctx, tt.postID, tt.limit, tt.offset)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, comments)
				assert.Equal(t, 0, total)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, len(tt.expectedOutput), len(comments))
				assert.Equal(t, tt.expectedCount, total)

				for i, expected := range tt.expectedOutput {
					assert.Equal(t, expected.ID, comments[i].ID)
					assert.Equal(t, expected.Content, comments[i].Content)
					assert.Equal(t, expected.PostID, comments[i].PostID)
					assert.Equal(t, expected.AuthorID, comments[i].AuthorID)
				}
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestCommentService_CreateComment(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := repository.NewCommentRepo(db)
	service := NewCommentService(repo)
	ctx := context.Background()

	tests := []struct {
		name          string
		req           *model.CommentCreateRequest
		authorID      int
		mockSetup     func()
		expectedError bool
	}{
		{
			name: "Success - valid request",
			req: &model.CommentCreateRequest{
				Content: "Valid comment",
				PostID:  1,
			},
			authorID: 1,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id"}).AddRow(1)
				mock.ExpectQuery(`INSERT INTO comments \(post_id, author_id, content, created_at, updated_at\) VALUES \(\$1, \$2, \$3, \$4, \$5\) RETURNING id`).
					WithArgs(1, 1, "Valid comment", sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnRows(rows)
			},
			expectedError: false,
		},
		{
			name: "Error - invalid post ID",
			req: &model.CommentCreateRequest{
				Content: "Valid comment",
				PostID:  0,
			},
			authorID: 1,
			mockSetup: func() {
				// Обращение к БД не ожидаем
			},
			expectedError: true,
		},
		{
			name: "Error - empty content",
			req: &model.CommentCreateRequest{
				Content: "",
				PostID:  1,
			},
			authorID: 1,
			mockSetup: func() {
				// Обращение к БД не ожидаем
			},
			expectedError: true,
		},
		{
			name: "Error - content too long",
			req: &model.CommentCreateRequest{
				Content: string(make([]byte, 1001)),
				PostID:  1,
			},
			authorID: 1,
			mockSetup: func() {
				// Обращение к БД не ожидаем
			},
			expectedError: true,
		},
		{
			name: "Error - database error",
			req: &model.CommentCreateRequest{
				Content: "Valid comment",
				PostID:  1,
			},
			authorID: 1,
			mockSetup: func() {
				mock.ExpectQuery(`INSERT INTO comments \(post_id, author_id, content, created_at, updated_at\) VALUES \(\$1, \$2, \$3, \$4, \$5\) RETURNING id`).
					WithArgs(1, 1, "Valid comment", sqlmock.AnyArg(), sqlmock.AnyArg()).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			comment, err := service.CreateComment(ctx, tt.req, tt.authorID)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, comment)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, comment)
				assert.Equal(t, tt.req.PostID, comment.PostID)
				assert.Equal(t, tt.authorID, comment.AuthorID)
				assert.Equal(t, tt.req.Content, comment.Content)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestCommentService_GetCommentByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := repository.NewCommentRepo(db)
	service := NewCommentService(repo)
	ctx := context.Background()

	now := time.Now()

	tests := []struct {
		name           string
		id             int
		mockSetup      func()
		expectedError  bool
		expectedOutput *model.Comment
	}{
		{
			name: "Success - comment found",
			id:   1,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "post_id", "author_id", "content", "created_at", "updated_at"}).
					AddRow(1, 1, 1, "Found comment", now, now)
				mock.ExpectQuery(`SELECT id, post_id, author_id, content, created_at, updated_at FROM comments WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)
			},
			expectedError: false,
			expectedOutput: &model.Comment{
				ID:        1,
				PostID:    1,
				AuthorID:  1,
				Content:   "Found comment",
				CreatedAt: now,
				UpdatedAt: now,
			},
		},
		{
			name: "Error - comment not found",
			id:   999,
			mockSetup: func() {
				mock.ExpectQuery(`SELECT id, post_id, author_id, content, created_at, updated_at FROM comments WHERE id = \$1`).
					WithArgs(999).
					WillReturnError(sql.ErrNoRows)
			},
			expectedError:  true,
			expectedOutput: nil,
		},
		{
			name: "Error - database error",
			id:   1,
			mockSetup: func() {
				mock.ExpectQuery(`SELECT id, post_id, author_id, content, created_at, updated_at FROM comments WHERE id = \$1`).
					WithArgs(1).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError:  true,
			expectedOutput: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			comment, err := service.GetCommentByID(ctx, tt.id)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, comment)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, comment)
				assert.Equal(t, tt.expectedOutput.ID, comment.ID)
				assert.Equal(t, tt.expectedOutput.Content, comment.Content)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestCommentService_GetCommentsByPostID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := repository.NewCommentRepo(db)
	service := NewCommentService(repo)
	ctx := context.Background()

	now := time.Now()

	tests := []struct {
		name           string
		postID         int
		page           int
		limit          int
		mockSetup      func()
		expectedError  bool
		expectedCount  int
		expectedOutput []*model.Comment
	}{
		{
			name:   "Success - get comments with valid page and limit",
			postID: 1,
			page:   1,
			limit:  10,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "content", "post_id", "author_id", "created_at", "updated_at"}).
					AddRow(1, "Comment 1", 1, 1, now, now).
					AddRow(2, "Comment 2", 1, 1, now.Add(time.Minute), now.Add(time.Minute))
				mock.ExpectQuery(`SELECT id, content, post_id, author_id, created_at, updated_at FROM comments WHERE post_id = \$1 ORDER BY created_at ASC LIMIT \$2 OFFSET \$3`).
					WithArgs(1, 10, 0).
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM comments WHERE post_id = \$1`).
					WithArgs(1).
					WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
			},
			expectedError: false,
			expectedCount: 2,
			expectedOutput: []*model.Comment{
				{ID: 1, Content: "Comment 1", PostID: 1, AuthorID: 1},
				{ID: 2, Content: "Comment 2", PostID: 1, AuthorID: 1},
			},
		},
		{
			name:   "Error - invalid post ID",
			postID: 0,
			page:   1,
			limit:  10,
			mockSetup: func() {
				// Обращение к БД не ожидаем
			},
			expectedError:  true,
			expectedCount:  0,
			expectedOutput: nil,
		},
		{
			name:   "Error - database error on fetch",
			postID: 1,
			page:   1,
			limit:  10,
			mockSetup: func() {
				mock.ExpectQuery(`SELECT id, content, post_id, author_id, created_at, updated_at FROM comments WHERE post_id = \$1 ORDER BY created_at ASC LIMIT \$2 OFFSET \$3`).
					WithArgs(1, 10, 0).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError:  true,
			expectedCount:  0,
			expectedOutput: nil,
		},
		{
			name:   "Error - database error on count",
			postID: 1,
			page:   1,
			limit:  10,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "content", "post_id", "author_id", "created_at", "updated_at"}).
					AddRow(1, "Comment", 1, 1, now, now)
				mock.ExpectQuery(`SELECT id, content, post_id, author_id, created_at, updated_at FROM comments WHERE post_id = \$1 ORDER BY created_at ASC LIMIT \$2 OFFSET \$3`).
					WithArgs(1, 10, 0).
					WillReturnRows(rows)

				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM comments WHERE post_id = \$1`).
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

			comments, total, err := service.GetCommentsByPostID(ctx, tt.postID, tt.page, tt.limit)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, comments)
				assert.Equal(t, 0, total)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, len(tt.expectedOutput), len(comments))
				assert.Equal(t, tt.expectedCount, total)
				for i := range comments {
					assert.Equal(t, tt.expectedOutput[i].ID, comments[i].ID)
					assert.Equal(t, tt.expectedOutput[i].Content, comments[i].Content)
				}
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestCommentService_UpdateComment(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := repository.NewCommentRepo(db)
	service := NewCommentService(repo)
	ctx := context.Background()

	tests := []struct {
		name          string
		id            int
		req           *model.CommentUpdateRequest
		authorID      int
		mockSetup     func()
		expectedError bool
	}{
		{
			name: "Success - update comment",
			id:   1,
			req: &model.CommentUpdateRequest{
				Content: "Updated content",
			},
			authorID: 1,
			mockSetup: func() {
				// Сначала получаем комментарий
				rows := sqlmock.NewRows([]string{"id", "post_id", "author_id", "content", "created_at", "updated_at"}).
					AddRow(1, 1, 1, "Old content", time.Now(), time.Now())
				mock.ExpectQuery(`SELECT id, post_id, author_id, content, created_at, updated_at FROM comments WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)

				// Потом апдейтим
				mock.ExpectExec(`UPDATE comments SET content = \$1, updated_at = \$2 WHERE id = \$3 AND author_id = \$4`).
					WithArgs("Updated content", sqlmock.AnyArg(), 1, 1).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			expectedError: false,
		},
		{
			name: "Error - empty content",
			id:   1,
			req: &model.CommentUpdateRequest{
				Content: "",
			},
			authorID: 1,
			mockSetup: func() {
				// Обращение к ДБ не ожидаем
			},
			expectedError: true,
		},
		{
			name: "Error - content too long",
			id:   1,
			req: &model.CommentUpdateRequest{
				Content: string(make([]byte, 1001)),
			},
			authorID: 1,
			mockSetup: func() {
				// Обращение к ДБ не ожидаем
			},
			expectedError: true,
		},
		{
			name: "Error - comment not found",
			id:   999,
			req: &model.CommentUpdateRequest{
				Content: "Updated content",
			},
			authorID: 1,
			mockSetup: func() {
				mock.ExpectQuery(`SELECT id, post_id, author_id, content, created_at, updated_at FROM comments WHERE id = \$1`).
					WithArgs(999).
					WillReturnError(sql.ErrNoRows)
			},
			expectedError: true,
		},
		{
			name: "Error - unauthorized author",
			id:   1,
			req: &model.CommentUpdateRequest{
				Content: "Updated content",
			},
			authorID: 2,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "post_id", "author_id", "content", "created_at", "updated_at"}).
					AddRow(1, 1, 1, "Old content", time.Now(), time.Now())
				mock.ExpectQuery(`SELECT id, post_id, author_id, content, created_at, updated_at FROM comments WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)
			},
			expectedError: true,
		},
		{
			name: "Error - database update error",
			id:   1,
			req: &model.CommentUpdateRequest{
				Content: "Updated content",
			},
			authorID: 1,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "post_id", "author_id", "content", "created_at", "updated_at"}).
					AddRow(1, 1, 1, "Old content", time.Now(), time.Now())
				mock.ExpectQuery(`SELECT id, post_id, author_id, content, created_at, updated_at FROM comments WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)

				mock.ExpectExec(`UPDATE comments SET content = \$1, updated_at = \$2 WHERE id = \$3 AND author_id = \$4`).
					WithArgs("Updated content", sqlmock.AnyArg(), 1, 1).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			comment, err := service.UpdateComment(ctx, tt.id, tt.req, tt.authorID)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, comment)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, comment)
				assert.Equal(t, "Updated content", comment.Content)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestCommentService_DeleteComment(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := repository.NewCommentRepo(db)
	service := NewCommentService(repo)
	ctx := context.Background()

	tests := []struct {
		name          string
		id            int
		authorID      int
		mockSetup     func()
		expectedError bool
	}{
		{
			name:     "Success - delete comment",
			id:       1,
			authorID: 1,
			mockSetup: func() {
				mock.ExpectExec(`DELETE FROM comments WHERE id = \$1 AND author_id = \$2`).
					WithArgs(1, 1).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			expectedError: false,
		},
		{
			name:     "Error - comment not found",
			id:       999,
			authorID: 1,
			mockSetup: func() {
				mock.ExpectExec(`DELETE FROM comments WHERE id = \$1 AND author_id = \$2`).
					WithArgs(999, 1).
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectedError: true,
		},
		{
			name:     "Error - unauthorized delete",
			id:       1,
			authorID: 2,
			mockSetup: func() {
				mock.ExpectExec(`DELETE FROM comments WHERE id = \$1 AND author_id = \$2`).
					WithArgs(1, 2).
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectedError: true,
		},
		{
			name:     "Error - database error",
			id:       1,
			authorID: 1,
			mockSetup: func() {
				mock.ExpectExec(`DELETE FROM comments WHERE id = \$1 AND author_id = \$2`).
					WithArgs(1, 1).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			err := service.DeleteComment(ctx, tt.id, tt.authorID)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestParsePostIDFromURL(t *testing.T) {
	tests := []struct {
		name        string
		url         string
		expected    int
		expectError bool
	}{
		{
			name:        "Valid URL",
			url:         "/api/posts/123/comments",
			expected:    123,
			expectError: false,
		},
		{
			name:        "Invalid URL",
			url:         "/api/posts/abc/comments",
			expected:    0,
			expectError: true,
		},
		{
			name:        "No match",
			url:         "/api/users/123/posts",
			expected:    0,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := ParsePostIDFromURL(tt.url)

			if tt.expectError {
				assert.Error(t, err)
				assert.Equal(t, 0, id)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, id)
			}
		})
	}
}

func TestExtractUserIDFromToken(t *testing.T) {
	ctxWithUser := context.WithValue(context.Background(), middleware.UserIDKey, 123)
	ctxWithoutUser := context.Background()

	t.Run("Success - user ID present", func(t *testing.T) {
		id, err := ExtractUserIDFromToken(ctxWithUser)
		assert.NoError(t, err)
		assert.Equal(t, 123, id)
	})

	t.Run("Error - user ID missing or wrong type", func(t *testing.T) {
		id, err := ExtractUserIDFromToken(ctxWithoutUser)
		assert.Error(t, err)
		assert.Equal(t, 0, id)
		assert.ErrorIs(t, err, apperrors.ErrUnauthorized)
	})
}

func TestCommentService_Authorize(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := repository.NewCommentRepo(db)
	service := NewCommentService(repo)
	ctx := context.Background()

	tests := []struct {
		name          string
		commentID     int
		expectedAuth  int
		mockSetup     func()
		expectedError bool
	}{
		{
			name:         "Success - author matches",
			commentID:    1,
			expectedAuth: 1,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "post_id", "author_id", "content", "created_at", "updated_at"}).
					AddRow(1, 1, 1, "Comment", time.Now(), time.Now())
				mock.ExpectQuery(`SELECT id, post_id, author_id, content, created_at, updated_at FROM comments WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)
			},
			expectedError: false,
		},
		{
			name:         "Error - author mismatch",
			commentID:    1,
			expectedAuth: 2,
			mockSetup: func() {
				rows := sqlmock.NewRows([]string{"id", "post_id", "author_id", "content", "created_at", "updated_at"}).
					AddRow(1, 1, 1, "Comment", time.Now(), time.Now())
				mock.ExpectQuery(`SELECT id, post_id, author_id, content, created_at, updated_at FROM comments WHERE id = \$1`).
					WithArgs(1).
					WillReturnRows(rows)
			},
			expectedError: true,
		},
		{
			name:         "Error - comment not found",
			commentID:    999,
			expectedAuth: 1,
			mockSetup: func() {
				mock.ExpectQuery(`SELECT id, post_id, author_id, content, created_at, updated_at FROM comments WHERE id = \$1`).
					WithArgs(999).
					WillReturnError(sql.ErrNoRows)
			},
			expectedError: true,
		},
		{
			name:         "Error - database error",
			commentID:    1,
			expectedAuth: 1,
			mockSetup: func() {
				mock.ExpectQuery(`SELECT id, post_id, author_id, content, created_at, updated_at FROM comments WHERE id = \$1`).
					WithArgs(1).
					WillReturnError(sql.ErrConnDone)
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			err := service.Authorize(ctx, tt.commentID, tt.expectedAuth)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
