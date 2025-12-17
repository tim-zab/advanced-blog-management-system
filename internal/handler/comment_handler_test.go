package handler

import (
	"advanced-blog-management-system/internal/errors/apperrors"
	"advanced-blog-management-system/internal/middleware"
	"advanced-blog-management-system/internal/model"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockCommentService - мок для CommentServiceInterface
type MockCommentService struct {
	mock.Mock
}

func (m *MockCommentService) Create(ctx context.Context, userID, postID int, content string) (*model.Comment, error) {
	args := m.Called(ctx, userID, postID, content)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Comment), args.Error(1)
}

func (m *MockCommentService) GetByPost(ctx context.Context, postID, limit, offset int) ([]*model.Comment, int, error) {
	args := m.Called(ctx, postID, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Int(1), args.Error(2)
	}
	return args.Get(0).([]*model.Comment), args.Int(1), args.Error(2)
}

func TestCommentHandler_Create(t *testing.T) {
	// Настройка мока сервиса
	mockService := new(MockCommentService)
	handler := NewCommentHandler(mockService)

	// Фиктивные данные для тестов
	userID := 1
	postID := 1
	content := "Test comment"
	comment := &model.Comment{
		ID:        1,
		Content:   content,
		PostID:    postID,
		AuthorID:  userID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	tests := []struct {
		name           string
		method         string
		url            string
		body           interface{}
		setupAuth      func(r *http.Request)
		mockSetup      func()
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name:   "Успешное создание комментария",
			method: "POST",
			url:    "/api/posts/1/comments",
			body: map[string]interface{}{
				"content": content,
			},
			setupAuth: func(r *http.Request) {
				// Имитация аутентифицированного пользователя
				ctx := context.WithValue(r.Context(), middleware.UserIDKey, userID)
				*r = *r.WithContext(ctx)
			},
			mockSetup: func() {
				mockService.On("Create", mock.Anything, userID, postID, content).Return(comment, nil).Once()
			},
			expectedStatus: http.StatusCreated,
			expectedBody: map[string]interface{}{
				"id":         float64(1),
				"content":    content,
				"post_id":    float64(postID),
				"author_id":  float64(userID),
				"created_at": comment.CreatedAt.Format(time.RFC3339Nano),
				"updated_at": comment.UpdatedAt.Format(time.RFC3339Nano),
			},
		},
		{
			name:   "Неверный HTTP-метод",
			method: "GET",
			url:    "/api/posts/1/comments",
			body:   nil,
			setupAuth: func(r *http.Request) {
				ctx := context.WithValue(r.Context(), middleware.UserIDKey, userID)
				*r = *r.WithContext(ctx)
			},
			mockSetup:      func() {},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody: map[string]interface{}{
				"error":   "Method Not Allowed",
				"message": "Method not allowed",
			},
		},
		{
			name:   "Пользователь не аутентифицирован",
			method: "POST",
			url:    "/api/posts/1/comments",
			body: map[string]interface{}{
				"content": content,
			},
			setupAuth:      func(r *http.Request) {}, // Нет аутентификации
			mockSetup:      func() {},
			expectedStatus: http.StatusUnauthorized,
			expectedBody: map[string]interface{}{
				"error":   "Unauthorized",
				"message": "Unauthorized",
			},
		},
		{
			name:   "Неверный ID поста",
			method: "POST",
			url:    "/api/posts/invalid/comments",
			body: map[string]interface{}{
				"content": content,
			},
			setupAuth: func(r *http.Request) {
				ctx := context.WithValue(r.Context(), middleware.UserIDKey, userID)
				*r = *r.WithContext(ctx)
			},
			mockSetup:      func() {},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"error":   "Bad Request",
				"message": "Invalid post ID",
			},
		},
		{
			name:   "Неверное тело запроса (не JSON)",
			method: "POST",
			url:    "/api/posts/1/comments",
			body:   "invalid json",
			setupAuth: func(r *http.Request) {
				ctx := context.WithValue(r.Context(), middleware.UserIDKey, userID)
				*r = *r.WithContext(ctx)
			},
			mockSetup:      func() {},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"error":   "Bad Request",
				"message": "Invalid request body",
			},
		},
		{
			name:   "Пустой контент",
			method: "POST",
			url:    "/api/posts/1/comments",
			body: map[string]interface{}{
				"content": "",
			},
			setupAuth: func(r *http.Request) {
				ctx := context.WithValue(r.Context(), middleware.UserIDKey, userID)
				*r = *r.WithContext(ctx)
			},
			mockSetup: func() {
				mockService.On("Create", mock.Anything, userID, postID, "").Return(nil, apperrors.ValidationError{Err: fmt.Errorf("content cannot be empty")}).Once()
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"error":   "Bad Request",
				"message": "content cannot be empty",
			},
		},
		{
			name:   "Контент слишком длинный",
			method: "POST",
			url:    "/api/posts/1/comments",
			body: map[string]interface{}{
				"content": string(make([]byte, 1001)), // 1001 символ
			},
			setupAuth: func(r *http.Request) {
				ctx := context.WithValue(r.Context(), middleware.UserIDKey, userID)
				*r = *r.WithContext(ctx)
			},
			mockSetup: func() {
				longContent := string(make([]byte, 1001))
				mockService.On("Create", mock.Anything, userID, postID, longContent).Return(nil, apperrors.ValidationError{Err: fmt.Errorf("content exceeds 1000 characters")}).Once()
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"error":   "Bad Request",
				"message": "content exceeds 1000 characters",
			},
		},
		{
			name:   "Ошибка сервиса при создании",
			method: "POST",
			url:    "/api/posts/1/comments",
			body: map[string]interface{}{
				"content": content,
			},
			setupAuth: func(r *http.Request) {
				ctx := context.WithValue(r.Context(), middleware.UserIDKey, userID)
				*r = *r.WithContext(ctx)
			},
			mockSetup: func() {
				mockService.On("Create", mock.Anything, userID, postID, content).Return(nil, errors.New("service error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "Internal server error",
			},
		},
		{
			name:   "Ошибка сервиса: пост не найден",
			method: "POST",
			url:    "/api/posts/1/comments",
			body: map[string]interface{}{
				"content": content,
			},
			setupAuth: func(r *http.Request) {
				ctx := context.WithValue(r.Context(), middleware.UserIDKey, userID)
				*r = *r.WithContext(ctx)
			},
			mockSetup: func() {
				mockService.On("Create", mock.Anything, userID, postID, content).Return(nil, apperrors.ErrPostNotFound).Once()
			},
			expectedStatus: http.StatusNotFound,
			expectedBody: map[string]interface{}{
				"error":   "Not Found",
				"message": "Post not found",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Настройка мока
			tt.mockSetup()

			// Создание тела запроса
			var body bytes.Buffer
			if str, ok := tt.body.(string); ok {
				body.WriteString(str)
			} else if tt.body != nil {
				json.NewEncoder(&body).Encode(tt.body)
			}

			// Создание запроса
			req := httptest.NewRequest(tt.method, tt.url, &body)
			req.Header.Set("Content-Type", "application/json")

			// Извлечение postId из URL и установка в контекст
			chiCtx := chi.NewRouteContext()
			if strings.Contains(tt.url, "/api/posts/") {
				parts := strings.Split(tt.url, "/")
				if len(parts) >= 4 {
					postId := parts[3]
					chiCtx.URLParams.Add("postId", postId)
				}
			}
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, chiCtx))

			// Настройка аутентификации
			tt.setupAuth(req)

			// Создание рекордера для ответа
			w := httptest.NewRecorder()

			// Выполнение хендлера
			handler.Create(w, req)

			// Проверка статуса
			assert.Equal(t, tt.expectedStatus, w.Code)

			// Проверка тела ответа
			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)
			if tt.expectedBody != nil {
				for k, v := range tt.expectedBody {
					assert.Equal(t, v, response[k])
				}
			}

			// Проверка вызовов мока
			mockService.AssertExpectations(t)
		})
	}
}

func TestCommentHandler_GetByPost(t *testing.T) {
	// Настройка мока сервиса
	mockService := new(MockCommentService)
	handler := NewCommentHandler(mockService)

	// Фиктивные данные для тестов
	postID := 1
	limit := 20
	offset := 0
	comments := []*model.Comment{
		{
			ID:        1,
			Content:   "Comment 1",
			PostID:    postID,
			AuthorID:  1,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}
	total := 1

	tests := []struct {
		name           string
		method         string
		url            string
		queryParams    map[string]string
		mockSetup      func()
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name:   "Успешное получение комментариев",
			method: "GET",
			url:    "/api/posts/1/comments",
			queryParams: map[string]string{
				"limit":  "20",
				"offset": "0",
			},
			mockSetup: func() {
				mockService.On("GetByPost", mock.Anything, postID, limit, offset).Return(comments, total, nil).Once()
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"comments": []interface{}{
					map[string]interface{}{
						"id":         float64(1),
						"content":    "Comment 1",
						"post_id":    float64(postID),
						"author_id":  float64(1),
						"created_at": comments[0].CreatedAt.Format(time.RFC3339Nano),
						"updated_at": comments[0].UpdatedAt.Format(time.RFC3339Nano),
					},
				},
				"total":   float64(total),
				"limit":   float64(limit),
				"offset":  float64(offset),
				"post_id": float64(postID),
			},
		},
		{
			name:           "Неверный HTTP-метод",
			method:         "POST",
			url:            "/api/posts/1/comments",
			queryParams:    map[string]string{},
			mockSetup:      func() {},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody: map[string]interface{}{
				"error":   "Method Not Allowed",
				"message": "Method not allowed",
			},
		},
		{
			name:           "Неверный ID поста",
			method:         "GET",
			url:            "/api/posts/invalid/comments",
			queryParams:    map[string]string{},
			mockSetup:      func() {},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"error":   "Bad Request",
				"message": "Invalid post ID",
			},
		},
		{
			name:   "Неверные параметры limit и offset",
			method: "GET",
			url:    "/api/posts/1/comments",
			queryParams: map[string]string{
				"limit":  "invalid",
				"offset": "invalid",
			},
			mockSetup: func() {
				// Используются дефолтные значения limit=20, offset=0
				mockService.On("GetByPost", mock.Anything, postID, 20, 0).Return(comments, total, nil).Once()
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"comments": []interface{}{
					map[string]interface{}{
						"id":         float64(1),
						"content":    "Comment 1",
						"post_id":    float64(postID),
						"author_id":  float64(1),
						"created_at": comments[0].CreatedAt.Format(time.RFC3339Nano),
						"updated_at": comments[0].UpdatedAt.Format(time.RFC3339Nano),
					},
				},
				"total":   float64(total),
				"limit":   float64(20),
				"offset":  float64(0),
				"post_id": float64(postID),
			},
		},
		{
			name:        "Ошибка сервиса",
			method:      "GET",
			url:         "/api/posts/1/comments",
			queryParams: map[string]string{},
			mockSetup: func() {
				mockService.On("GetByPost", mock.Anything, postID, limit, offset).Return(nil, 0, errors.New("service error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody: map[string]interface{}{
				"error":   "Internal Server Error",
				"message": "Internal server error",
			},
		},
		{
			name:        "Ошибка сервиса: пост не найден",
			method:      "GET",
			url:         "/api/posts/1/comments",
			queryParams: map[string]string{},
			mockSetup: func() {
				mockService.On("GetByPost", mock.Anything, postID, limit, offset).Return(nil, 0, apperrors.ErrPostNotFound).Once()
			},
			expectedStatus: http.StatusNotFound,
			expectedBody: map[string]interface{}{
				"error":   "Not Found",
				"message": "Post not found",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Настройка мока
			tt.mockSetup()

			// Создание запроса
			req := httptest.NewRequest(tt.method, tt.url, nil)

			// Добавление параметров запроса
			q := req.URL.Query()
			for k, v := range tt.queryParams {
				q.Add(k, v)
			}
			req.URL.RawQuery = q.Encode()

			// Извлечение postId из URL и установка в контекст
			chiCtx := chi.NewRouteContext()
			if strings.Contains(tt.url, "/api/posts/") {
				parts := strings.Split(tt.url, "/")
				if len(parts) >= 4 {
					postId := parts[3]
					chiCtx.URLParams.Add("postId", postId)
				}
			}
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, chiCtx))

			// Создание рекордера для ответа
			w := httptest.NewRecorder()

			// Выполнение хендлера
			handler.GetByPost(w, req)

			// Проверка статуса
			assert.Equal(t, tt.expectedStatus, w.Code)

			// Проверка тела ответа
			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)
			if tt.expectedBody != nil {
				for k, v := range tt.expectedBody {
					assert.Equal(t, v, response[k])
				}
			}

			// Проверка вызовов мока
			mockService.AssertExpectations(t)
		})
	}
}
