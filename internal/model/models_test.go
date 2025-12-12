package model

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestUser_ToResponse тестирует метод ToResponse структуры User
// Этот метод преобразует User в UserResponse, скрывая пароль
func TestUser_ToResponse(t *testing.T) {
	// Создаем тестового пользователя
	now := time.Now()
	user := &User{
		ID:        1,
		Username:  "testuser",
		Email:     "test@example.com",
		Password:  "hashedpassword", // Пароль должен быть скрыт в ответе
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Вызываем метод ToResponse
	response := user.ToResponse()

	// Проверяем, что все поля правильно скопированы, кроме пароля
	assert.Equal(t, user.ID, response.ID, "ID должен совпадать")
	assert.Equal(t, user.Username, response.Username, "Username должен совпадать")
	assert.Equal(t, user.Email, response.Email, "Email должен совпадать")
	assert.Equal(t, user.CreatedAt, response.CreatedAt, "CreatedAt должен совпадать")
}

// TestPost_CanBeEditedBy тестирует метод CanBeEditedBy структуры Post
// Этот метод проверяет, может ли пользователь редактировать пост (только автор)
func TestPost_CanBeEditedBy(t *testing.T) {
	tests := []struct {
		name     string
		post     *Post
		userID   int
		expected bool
	}{
		{
			name: "Пользователь является автором поста",
			post: &Post{
				ID:       1,
				AuthorID: 1, // Автор поста
			},
			userID:   1, // Тот же самый user
			expected: true,
		},
		{
			name: "Пользователь не является автором поста",
			post: &Post{
				ID:       1,
				AuthorID: 1, // Автор поста
			},
			userID:   2, // Другой user
			expected: false,
		},
		{
			name: "Пользователь с ID 0 (анонимный)",
			post: &Post{
				ID:       1,
				AuthorID: 1,
			},
			userID:   0,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.post.CanBeEditedBy(tt.userID)
			assert.Equal(t, tt.expected, result, "Результат должен совпадать с ожидаемым")
		})
	}
}

// TestPost_CanBeDeletedBy тестирует метод CanBeDeletedBy структуры Post
// Проверяет, может ли пользователь удалить пост (только автор)
func TestPost_CanBeDeletedBy(t *testing.T) {
	tests := []struct {
		name     string
		post     *Post
		userID   int
		expected bool
	}{
		{
			name: "Пользователь является автором поста",
			post: &Post{
				ID:       1,
				AuthorID: 1,
			},
			userID:   1,
			expected: true,
		},
		{
			name: "Пользователь не является автором поста",
			post: &Post{
				ID:       1,
				AuthorID: 1,
			},
			userID:   2,
			expected: false,
		},
		{
			name: "Пользователь с ID 0 (анонимный)",
			post: &Post{
				ID:       1,
				AuthorID: 1,
			},
			userID:   0,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.post.CanBeDeletedBy(tt.userID)
			assert.Equal(t, tt.expected, result, "Результат должен совпадать с ожидаемым")
		})
	}
}

// TestPost_IsScheduled тестирует метод IsScheduled структуры Post
// Проверка того, является ли пост отложенной публикацией
func TestPost_IsScheduled(t *testing.T) {
	now := time.Now()
	futureTime := now.Add(time.Hour)

	tests := []struct {
		name     string
		post     *Post
		expected bool
	}{
		{
			name: "Пост является черновиком с будущим временем публикации",
			post: &Post{
				Status:    PostStatusDraft,
				PublishAt: &futureTime,
			},
			expected: true,
		},
		{
			name: "Пост опубликован",
			post: &Post{
				Status:    PostStatusPublished,
				PublishAt: &futureTime,
			},
			expected: false,
		},
		{
			name: "Пост черновик без времени публикации",
			post: &Post{
				Status: PostStatusDraft,
			},
			expected: false,
		},
		{
			name: "Пост черновик с прошедшим временем публикации",
			post: &Post{
				Status:    PostStatusDraft,
				PublishAt: &now, // Текущее время
			},
			expected: false, // Время не в будущем
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.post.IsScheduled()
			assert.Equal(t, tt.expected, result, "Результат должен совпадать с ожидаемым")
		})
	}
}

// TestPost_ShouldPublishNow тестирует метод ShouldPublishNow структуры Post
// Проверяем, должен ли пост быть опубликован сейчас
func TestPost_ShouldPublishNow(t *testing.T) {
	now := time.Now()
	pastTime := now.Add(-time.Hour)
	futureTime := now.Add(time.Hour)

	tests := []struct {
		name     string
		post     *Post
		expected bool
	}{
		{
			name: "Пост черновик с прошедшим временем публикации",
			post: &Post{
				Status:    PostStatusDraft,
				PublishAt: &pastTime,
			},
			expected: true,
		},
		{
			name: "Пост черновик с будущим временем публикации",
			post: &Post{
				Status:    PostStatusDraft,
				PublishAt: &futureTime,
			},
			expected: false,
		},
		{
			name: "Пост опубликован",
			post: &Post{
				Status:    PostStatusPublished,
				PublishAt: &pastTime,
			},
			expected: false,
		},
		{
			name: "Пост черновик без времени публикации",
			post: &Post{
				Status: PostStatusDraft,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.post.ShouldPublishNow()
			assert.Equal(t, tt.expected, result, "Результат должен совпадать с ожидаемым")
		})
	}
}

// TestComment_CanBeEditedBy тестирует метод CanBeEditedBy структуры Comment
// Проверка: может ли пользователь редактировать комментарий (только автор)
func TestComment_CanBeEditedBy(t *testing.T) {
	tests := []struct {
		name     string
		comment  *Comment
		userID   int
		expected bool
	}{
		{
			name: "Пользователь является автором комментария",
			comment: &Comment{
				ID:       1,
				AuthorID: 1,
			},
			userID:   1,
			expected: true,
		},
		{
			name: "Пользователь не является автором комментария",
			comment: &Comment{
				ID:       1,
				AuthorID: 1,
			},
			userID:   2,
			expected: false,
		},
		{
			name: "Пользователь с ID 0 (анонимный)",
			comment: &Comment{
				ID:       1,
				AuthorID: 1,
			},
			userID:   0,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.comment.CanBeEditedBy(tt.userID)
			assert.Equal(t, tt.expected, result, "Результат должен совпадать с ожидаемым")
		})
	}
}

// TestComment_CanBeDeletedBy тестирует метод CanBeDeletedBy структуры Comment
// Проверяет, может ли пользователь удалить комментарий (только автор)
func TestComment_CanBeDeletedBy(t *testing.T) {
	tests := []struct {
		name     string
		comment  *Comment
		userID   int
		expected bool
	}{
		{
			name: "Пользователь является автором комментария",
			comment: &Comment{
				ID:       1,
				AuthorID: 1,
			},
			userID:   1,
			expected: true,
		},
		{
			name: "Пользователь не является автором комментария",
			comment: &Comment{
				ID:       1,
				AuthorID: 1,
			},
			userID:   2,
			expected: false,
		},
		{
			name: "Пользователь с ID 0 (анонимный)",
			comment: &Comment{
				ID:       1,
				AuthorID: 1,
			},
			userID:   0,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.comment.CanBeDeletedBy(tt.userID)
			assert.Equal(t, tt.expected, result, "Результат должен совпадать с ожидаемым")
		})
	}
}

// TestUserCreateRequest_Validate тестирует метод Validate структуры UserCreateRequest
// Валидирует данные для создания пользователя
func TestUserCreateRequest_Validate(t *testing.T) {
	tests := []struct {
		name        string
		request     *UserCreateRequest
		expectError bool
	}{
		{
			name: "Валидные данные",
			request: &UserCreateRequest{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "password123",
			},
			expectError: false,
		},
		{
			name: "Пустое имя пользователя",
			request: &UserCreateRequest{
				Username: "",
				Email:    "test@example.com",
				Password: "password123",
			},
			expectError: true,
		},
		{
			name: "Слишком короткое имя пользователя",
			request: &UserCreateRequest{
				Username: "ab",
				Email:    "test@example.com",
				Password: "password123",
			},
			expectError: true,
		},
		{
			name: "Слишком длинное имя пользователя",
			request: &UserCreateRequest{
				Username: "thisusernameistoolongandshouldfailvalidationbecauseitsexceedsthemaximumallowedlengthoffiftycharacters", // 101 символ
				Email:    "test@example.com",
				Password: "password123",
			},
			expectError: true,
		},
		{
			name: "Невалидный email",
			request: &UserCreateRequest{
				Username: "testuser",
				Email:    "invalid-email",
				Password: "password123",
			},
			expectError: true,
		},
		{
			name: "Пустой email",
			request: &UserCreateRequest{
				Username: "testuser",
				Email:    "",
				Password: "password123",
			},
			expectError: true,
		},
		{
			name: "Слишком короткий пароль",
			request: &UserCreateRequest{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "123",
			},
			expectError: true,
		},
		{
			name: "Пустой пароль",
			request: &UserCreateRequest{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if tt.expectError {
				assert.Error(t, err, "Должна быть ошибка валидации")
			} else {
				assert.NoError(t, err, "Валидация должна пройти успешно")
			}
		})
	}
}

// TestUserLoginRequest_Validate тестирует метод Validate структуры UserLoginRequest
// Метод валидирует данные для входа пользователя
func TestUserLoginRequest_Validate(t *testing.T) {
	tests := []struct {
		name        string
		request     *UserLoginRequest
		expectError bool
	}{
		{
			name: "Валидные данные",
			request: &UserLoginRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			expectError: false,
		},
		{
			name: "Невалидный email",
			request: &UserLoginRequest{
				Email:    "invalid-email",
				Password: "password123",
			},
			expectError: true,
		},
		{
			name: "Пустой email",
			request: &UserLoginRequest{
				Email:    "",
				Password: "password123",
			},
			expectError: true,
		},
		{
			name: "Пустой пароль",
			request: &UserLoginRequest{
				Email:    "test@example.com",
				Password: "",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if tt.expectError {
				assert.Error(t, err, "Должна быть ошибка валидации")
			} else {
				assert.NoError(t, err, "Валидация должна пройти успешно")
			}
		})
	}
}

// TestPostCreateRequest_Validate тестирует метод Validate структуры PostCreateRequest
// Валидирует данные для создания поста
func TestPostCreateRequest_Validate(t *testing.T) {
	tests := []struct {
		name        string
		request     *PostCreateRequest
		expectError bool
	}{
		{
			name: "Валидные данные",
			request: &PostCreateRequest{
				Title:   "Test Title",
				Content: "Test content",
			},
			expectError: false,
		},
		{
			name: "Пустой заголовок",
			request: &PostCreateRequest{
				Title:   "",
				Content: "Test content",
			},
			expectError: true,
		},
		{
			name: "Слишком длинный заголовок",
			request: &PostCreateRequest{
				Title:   "This title is way too long and should fail validation because it exceeds the maximum allowed length of 200 characters. Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur.", // >200 символов
				Content: "Test content",
			},
			expectError: true,
		},
		{
			name: "Пустое содержимое",
			request: &PostCreateRequest{
				Title:   "Test Title",
				Content: "",
			},
			expectError: true,
		},
		{
			name: "Время публикации в будущем (валидно)",
			request: &PostCreateRequest{
				Title:     "Test Title",
				Content:   "Test content",
				PublishAt: func() *time.Time { t := time.Now().Add(time.Hour); return &t }(),
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if tt.expectError {
				assert.Error(t, err, "Должна быть ошибка валидации")
			} else {
				assert.NoError(t, err, "Валидация должна пройти успешно")
			}
		})
	}
}

// TestPostUpdateRequest_Validate тестирует метод Validate структуры PostUpdateRequest
// Этот метод валидирует данные для обновления поста
func TestPostUpdateRequest_Validate(t *testing.T) {
	tests := []struct {
		name        string
		request     *PostUpdateRequest
		expectError bool
	}{
		{
			name: "Валидные данные",
			request: &PostUpdateRequest{
				Title:   "Updated Title",
				Content: "Updated content",
			},
			expectError: false,
		},
		{
			name: "Пустой заголовок",
			request: &PostUpdateRequest{
				Title:   "",
				Content: "Updated content",
			},
			expectError: true,
		},
		{
			name: "Слишком длинный заголовок",
			request: &PostUpdateRequest{
				Title:   "This title is way too long and should fail validation because it exceeds the maximum allowed length of 200 characters. Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur.", // >200 символов
				Content: "Updated content",
			},
			expectError: true,
		},
		{
			name: "Пустое содержимое",
			request: &PostUpdateRequest{
				Title:   "Updated Title",
				Content: "",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if tt.expectError {
				assert.Error(t, err, "Должна быть ошибка валидации")
			} else {
				assert.NoError(t, err, "Валидация должна пройти успешно")
			}
		})
	}
}

// TestCommentCreateRequest_Validate тестирует метод Validate структуры CommentCreateRequest
// Метод валидирует данные для создания комментария
func TestCommentCreateRequest_Validate(t *testing.T) {
	tests := []struct {
		name        string
		request     *CommentCreateRequest
		expectError bool
	}{
		{
			name: "Валидные данные",
			request: &CommentCreateRequest{
				Content: "This is a valid comment",
				PostID:  1,
			},
			expectError: false,
		},
		{
			name: "Пустое содержимое",
			request: &CommentCreateRequest{
				Content: "",
				PostID:  1,
			},
			expectError: true,
		},
		{
			name: "Невалидный PostID (0)",
			request: &CommentCreateRequest{
				Content: "Valid content",
				PostID:  0,
			},
			expectError: true,
		},
		{
			name: "Отрицательный PostID",
			request: &CommentCreateRequest{
				Content: "Valid content",
				PostID:  -1,
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if tt.expectError {
				assert.Error(t, err, "Должна быть ошибка валидации")
			} else {
				assert.NoError(t, err, "Валидация должна пройти успешно")
			}
		})
	}
}

// TestCommentUpdateRequest_Validate тестирует метод Validate структуры CommentUpdateRequest
// Валидирует данные для обновления комментария
func TestCommentUpdateRequest_Validate(t *testing.T) {
	tests := []struct {
		name        string
		request     *CommentUpdateRequest
		expectError bool
	}{
		{
			name: "Валидные данные",
			request: &CommentUpdateRequest{
				Content: "Updated comment content",
			},
			expectError: false,
		},
		{
			name: "Пустое содержимое",
			request: &CommentUpdateRequest{
				Content: "",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			if tt.expectError {
				assert.Error(t, err, "Должна быть ошибка валидации")
			} else {
				assert.NoError(t, err, "Валидация должна пройти успешно")
			}
		})
	}
}
