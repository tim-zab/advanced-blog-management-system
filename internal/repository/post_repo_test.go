package repository

import (
	"advanced-blog-management-system/internal/model"
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestPostRepo_GetScheduledPosts(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewPostRepo(db)

	ctx := context.Background()
	now := time.Now()

	tests := []struct {
		name          string
		mockFn        func()
		expectedPosts []*model.Post
		expectError   bool
	}{
		{
			name: "Success - get scheduled posts",
			mockFn: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"}).
					AddRow(1, "Scheduled Post", "Content", 1, "draft", now, now, now).
					AddRow(2, "Another Post", "Content 2", 1, "draft", now.Add(time.Hour), now, now)

				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE status = 'draft' AND publish_at IS NOT NULL AND publish_at <= NOW()`).
					WillReturnRows(rows)
			},
			expectedPosts: []*model.Post{
				{
					ID:        1,
					Title:     "Scheduled Post",
					Content:   "Content",
					AuthorID:  1,
					Status:    "draft",
					PublishAt: &now,
					CreatedAt: now,
					UpdatedAt: now,
				},
				{
					ID:        2,
					Title:     "Another Post",
					Content:   "Content 2",
					AuthorID:  1,
					Status:    "draft",
					PublishAt: func() *time.Time { t := now.Add(time.Hour); return &t }(),
					CreatedAt: now,
					UpdatedAt: now,
				},
			},
			expectError: false,
		},
		{
			name: "Success - no scheduled posts",
			mockFn: func() {
				rows := sqlmock.NewRows([]string{"id", "title", "content", "author_id", "status", "publish_at", "created_at", "updated_at"})
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE status = 'draft' AND publish_at IS NOT NULL AND publish_at <= NOW()`).
					WillReturnRows(rows)
			},
			expectedPosts: []*model.Post{},
			expectError:   false,
		},
		{
			name: "Error - database error",
			mockFn: func() {
				mock.ExpectQuery(`SELECT id, title, content, author_id, status, publish_at, created_at, updated_at FROM posts WHERE status = 'draft' AND publish_at IS NOT NULL AND publish_at <= NOW()`).
					WillReturnError(sql.ErrConnDone)
			},
			expectedPosts: nil,
			expectError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockFn()

			posts, err := repo.GetScheduledPosts(ctx)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, posts)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, len(tt.expectedPosts), len(posts))

				for i, expectedPost := range tt.expectedPosts {
					assert.Equal(t, expectedPost.ID, posts[i].ID)
					assert.Equal(t, expectedPost.Title, posts[i].Title)
					assert.Equal(t, expectedPost.Status, posts[i].Status)
				}
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestPostRepo_PublishPost(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewPostRepo(db)

	ctx := context.Background()
	postID := 1

	tests := []struct {
		name        string
		mockFn      func()
		expectError bool
	}{
		{
			name: "Success - publish post",
			mockFn: func() {
				mock.ExpectExec(`UPDATE posts SET status = 'published', publish_at = NULL, updated_at = \$1 WHERE id = \$2`).
					WithArgs(sqlmock.AnyArg(), postID).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			expectError: false,
		},
		{
			name: "Error - post not found",
			mockFn: func() {
				mock.ExpectExec(`UPDATE posts SET status = 'published', publish_at = NULL, updated_at = \$1 WHERE id = \$2`).
					WithArgs(sqlmock.AnyArg(), postID).
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectError: true,
		},
		{
			name: "Error - database error",
			mockFn: func() {
				mock.ExpectExec(`UPDATE posts SET status = 'published', publish_at = NULL, updated_at = \$1 WHERE id = \$2`).
					WithArgs(sqlmock.AnyArg(), postID).
					WillReturnError(sql.ErrConnDone)
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockFn()

			err := repo.PublishPost(ctx, postID)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestPostRepo_CreateWithPublishAt(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("Failed to create mock: %v", err)
	}
	defer db.Close()

	repo := NewPostRepo(db)

	ctx := context.Background()
	now := time.Now()
	publishAt := now.Add(24 * time.Hour)

	post := &model.Post{
		Title:     "Scheduled Post",
		Content:   "Content",
		AuthorID:  1,
		Status:    "draft",
		PublishAt: &publishAt,
	}

	t.Run("Success - create post with publish_at", func(t *testing.T) {
		mock.ExpectQuery(`INSERT INTO posts \(title, content, author_id, status, publish_at, created_at, updated_at\) VALUES \(\$1, \$2, \$3, \$4, \$5, \$6, \$7\) RETURNING id`).
			WithArgs(post.Title, post.Content, post.AuthorID, post.Status, post.PublishAt, sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

		err := repo.Create(ctx, post)

		assert.NoError(t, err)
		assert.Equal(t, 1, post.ID)
		assert.NoError(t, mock.ExpectationsWereMet())
	})
}
