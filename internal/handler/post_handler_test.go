package handler

import (
	"advanced-blog-management-system/internal/errors/apperrors"
	"advanced-blog-management-system/internal/middleware"
	"advanced-blog-management-system/internal/model"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockPostService — мок для PostServiceInterface
type MockPostService struct {
	mock.Mock
}

func (m *MockPostService) Create(ctx context.Context, userID int, req *model.PostCreateRequest) (*model.Post, error) {
	args := m.Called(ctx, userID, req)
	return args.Get(0).(*model.Post), args.Error(1)
}

func (m *MockPostService) GetByID(ctx context.Context, id int, requestorID int) (*model.Post, error) {
	args := m.Called(ctx, id, requestorID)
	return args.Get(0).(*model.Post), args.Error(1)
}

func (m *MockPostService) GetAll(ctx context.Context, limit, offset int) ([]*model.Post, int, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]*model.Post), args.Get(1).(int), args.Error(2)
}

func (m *MockPostService) Update(ctx context.Context, id int, userID int, req *model.PostUpdateRequest) (*model.Post, error) {
	args := m.Called(ctx, id, userID, req)
	return args.Get(0).(*model.Post), args.Error(1)
}

func (m *MockPostService) Delete(ctx context.Context, id int, userID int) error {
	args := m.Called(ctx, id, userID)
	return args.Error(0)
}

func (m *MockPostService) GetByAuthor(ctx context.Context, authorID int, limit, offset int) ([]*model.Post, int, error) {
	args := m.Called(ctx, authorID, limit, offset)
	return args.Get(0).([]*model.Post), args.Get(1).(int), args.Error(2)
}

// setupPostHandlerTest — вспомогательная функция для настройки тестов
func setupPostHandlerTest(mockService *MockPostService) *PostHandler {
	return NewPostHandler(mockService)
}

// setupRequestWithUserID — вспомогательная функция для создания запроса с userID в контексте
func setupRequestWithUserID(method, url string, body interface{}, userID int) *http.Request {
	var reqBody *bytes.Buffer
	if body != nil {
		jsonBody, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(jsonBody)
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req := httptest.NewRequest(method, url, reqBody)
	if userID > 0 {
		ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID)
		req = req.WithContext(ctx)
	}
	return req
}

// setupRequestWithChiURLParam — вспомогательная функция для добавления URL параметров через Chi
func setupRequestWithChiURLParam(req *http.Request, key, value string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, value)
	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

// TestPostHandler_Create — тесты для метода Create
func TestPostHandler_Create(t *testing.T) {
	mockService := new(MockPostService)
	handler := setupPostHandlerTest(mockService)

	now := time.Now()
	testPost := &model.Post{
		ID:        1,
		Title:     "Test Post",
		Content:   "Test Content",
		AuthorID:  1,
		Status:    "published",
		CreatedAt: now,
		UpdatedAt: now,
	}

	tests := []struct {
		name           string      // Название теста
		method         string      // HTTP метод
		userID         int         // ID пользователя в контексте
		reqBody        interface{} // Тело запроса
		mockSetup      func()      // Настройка мока
		expectedStatus int         // Ожидаемый статус ответа
		expectedBody   string      // Ожидаемое тело ответа
	}{
		{
			name:   "Успешное создание поста",
			method: http.MethodPost,
			userID: 1,
			reqBody: model.PostCreateRequest{
				Title:   "Test Post",
				Content: "Test Content",
			},
			mockSetup: func() {
				mockService.On("Create", mock.Anything, 1, mock.MatchedBy(func(req *model.PostCreateRequest) bool {
					return req.Title == "Test Post" && req.Content == "Test Content"
				})).Return(testPost, nil)
			},
			expectedStatus: http.StatusCreated,
			expectedBody:   `"id":1`,
		},
		{
			name:   "Ошибка: неправильный метод",
			method: http.MethodGet,
			userID: 1,
			reqBody: model.PostCreateRequest{
				Title:   "Test Post",
				Content: "Test Content",
			},
			mockSetup:      func() {},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   `"message":"Method not allowed"`,
		},
		{
			name:   "Ошибка: пользователь не аутентифицирован",
			method: http.MethodPost,
			userID: 0,
			reqBody: model.PostCreateRequest{
				Title:   "Test Post",
				Content: "Test Content",
			},
			mockSetup:      func() {},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   `"message":"Unauthorized"`,
		},
		{
			name:           "Ошибка: некорректное тело запроса",
			method:         http.MethodPost,
			userID:         1,
			reqBody:        "invalid json",
			mockSetup:      func() {},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `"message":"Invalid request body"`,
		},
		{
			name:   "Ошибка: сервис вернул ошибку",
			method: http.MethodPost,
			userID: 1,
			reqBody: model.PostCreateRequest{
				Title:   "Error Post",
				Content: "Error Content",
			},
			mockSetup: func() {
				mockService.On("Create", mock.Anything, 1, mock.MatchedBy(func(req *model.PostCreateRequest) bool {
					return req.Title == "Error Post" && req.Content == "Error Content"
				})).Return((*model.Post)(nil), apperrors.ErrPostNotFound)
			},
			expectedStatus: http.StatusNotFound,
			expectedBody:   `"message":"Post not found"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			req := setupRequestWithUserID(tt.method, "/api/posts", tt.reqBody, tt.userID)
			w := httptest.NewRecorder()

			handler.Create(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedBody)

			mockService.AssertExpectations(t)
		})
	}
}

// TestPostHandler_GetByID — тесты для метода GetByID
func TestPostHandler_GetByID(t *testing.T) {
	mockService := new(MockPostService)
	handler := setupPostHandlerTest(mockService)

	now := time.Now()
	testPost := &model.Post{
		ID:        1,
		Title:     "Test Post",
		Content:   "Test Content",
		AuthorID:  1,
		Status:    "published",
		CreatedAt: now,
		UpdatedAt: now,
	}

	tests := []struct {
		name           string // Название теста
		method         string // HTTP метод
		userID         int    // ID пользователя в контексте
		urlParam       string // URL параметр {id}
		mockSetup      func() // Настройка мока
		expectedStatus int    // Ожидаемый статус ответа
		expectedBody   string // Ожидаемое тело ответа
	}{
		{
			name:     "Успешное получение поста",
			method:   http.MethodGet,
			userID:   1,
			urlParam: "1",
			mockSetup: func() {
				mockService.On("GetByID", mock.Anything, 1, 1).Return(testPost, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `"id":1`,
		},
		{
			name:           "Ошибка: неправильный метод",
			method:         http.MethodPost,
			userID:         1,
			urlParam:       "1",
			mockSetup:      func() {},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   `"message":"Method not allowed"`,
		},
		{
			name:           "Ошибка: некорректный ID поста",
			method:         http.MethodGet,
			userID:         1,
			urlParam:       "invalid",
			mockSetup:      func() {},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `"message":"Invalid post ID"`,
		},
		{
			name:     "Ошибка: пост не найден",
			method:   http.MethodGet,
			userID:   1,
			urlParam: "999",
			mockSetup: func() {
				mockService.On("GetByID", mock.Anything, 999, 1).Return((*model.Post)(nil), apperrors.ErrPostNotFound)
			},
			expectedStatus: http.StatusNotFound,
			expectedBody:   `"message":"Post not found"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			req := setupRequestWithUserID(tt.method, "/api/posts/"+tt.urlParam, nil, tt.userID)
			req = setupRequestWithChiURLParam(req, "id", tt.urlParam)
			w := httptest.NewRecorder()

			handler.GetByID(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedBody)

			mockService.AssertExpectations(t)
		})
	}
}

// TestPostHandler_GetAll — тесты для метода GetAll
func TestPostHandler_GetAll(t *testing.T) {
	mockService := new(MockPostService)
	handler := setupPostHandlerTest(mockService)

	now := time.Now()
	testPosts := []*model.Post{
		{
			ID:        1,
			Title:     "Post 1",
			Content:   "Content 1",
			AuthorID:  1,
			Status:    "published",
			CreatedAt: now,
			UpdatedAt: now,
		},
	}

	tests := []struct {
		name           string // Название теста
		method         string // HTTP метод
		queryParams    string // Query параметры
		mockSetup      func() // Настройка мока
		expectedStatus int    // Ожидаемый статус ответа
		expectedBody   string // Ожидаемое тело ответа
	}{
		{
			name:        "Успешное получение всех постов",
			method:      http.MethodGet,
			queryParams: "",
			mockSetup: func() {
				mockService.On("GetAll", mock.Anything, 10, 0).Return(testPosts, 1, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `"total":1`,
		},
		{
			name:        "Успешное получение с пагинацией",
			method:      http.MethodGet,
			queryParams: "?limit=5&offset=10",
			mockSetup: func() {
				mockService.On("GetAll", mock.Anything, 5, 10).Return(testPosts, 1, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `"total":1`,
		},
		{
			name:           "Ошибка: неправильный метод",
			method:         http.MethodPost,
			queryParams:    "",
			mockSetup:      func() {},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   `"message":"Method not allowed"`,
		},
		{
			name:        "Ошибка: сервис вернул ошибку",
			method:      http.MethodGet,
			queryParams: "?limit=10&offset=1",
			mockSetup: func() {
				mockService.On("GetAll", mock.Anything, 10, 1).Return([]*model.Post(nil), 0, errors.New("service error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `"message":"Internal server error"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			req := setupRequestWithUserID(tt.method, "/api/posts"+tt.queryParams, nil, 0)
			w := httptest.NewRecorder()

			handler.GetAll(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedBody)

			mockService.AssertExpectations(t)
		})
	}
}

// TestPostHandler_Update — тесты для метода Update
func TestPostHandler_Update(t *testing.T) {
	mockService := new(MockPostService)
	handler := setupPostHandlerTest(mockService)

	now := time.Now()
	testPost := &model.Post{
		ID:        1,
		Title:     "Updated Post",
		Content:   "Updated Content",
		AuthorID:  1,
		Status:    "published",
		CreatedAt: now,
		UpdatedAt: now,
	}

	tests := []struct {
		name           string      // Название теста
		method         string      // HTTP метод
		userID         int         // ID пользователя в контексте
		urlParam       string      // URL параметр {id}
		reqBody        interface{} // Тело запроса
		mockSetup      func()      // Настройка мока
		expectedStatus int         // Ожидаемый статус ответа
		expectedBody   string      // Ожидаемое тело ответа
	}{
		{
			name:     "Успешное обновление поста",
			method:   http.MethodPut,
			userID:   1,
			urlParam: "1",
			reqBody: model.PostUpdateRequest{
				Title:   "Updated Post",
				Content: "Updated Content",
			},
			mockSetup: func() {
				mockService.On("Update", mock.Anything, 1, 1, mock.MatchedBy(func(req *model.PostUpdateRequest) bool {
					return req.Title == "Updated Post" && req.Content == "Updated Content"
				})).Return(testPost, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `"title":"Updated Post"`,
		},
		{
			name:     "Ошибка: пользователь не аутентифицирован",
			method:   http.MethodPut,
			userID:   0,
			urlParam: "1",
			reqBody: model.PostUpdateRequest{
				Title:   "Updated Post",
				Content: "Updated Content",
			},
			mockSetup:      func() {},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   `"message":"Unauthorized"`,
		},
		{
			name:     "Ошибка: некорректный ID поста",
			method:   http.MethodPut,
			userID:   1,
			urlParam: "invalid",
			reqBody: model.PostUpdateRequest{
				Title:   "Updated Post",
				Content: "Updated Content",
			},
			mockSetup:      func() {},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `"message":"Invalid post ID"`,
		},
		{
			name:     "Ошибка: пост не найден",
			method:   http.MethodPut,
			userID:   1,
			urlParam: "999",
			reqBody: model.PostUpdateRequest{
				Title:   "Updated Post",
				Content: "Updated Content",
			},
			mockSetup: func() {
				mockService.On("Update", mock.Anything, 999, 1, mock.Anything).Return((*model.Post)(nil), apperrors.ErrPostNotFound)
			},
			expectedStatus: http.StatusNotFound,
			expectedBody:   `"message":"Post not found"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			req := setupRequestWithUserID(tt.method, "/api/posts/"+tt.urlParam, tt.reqBody, tt.userID)
			req = setupRequestWithChiURLParam(req, "id", tt.urlParam)
			w := httptest.NewRecorder()

			handler.Update(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedBody)

			mockService.AssertExpectations(t)
		})
	}
}

// TestPostHandler_Delete — тесты для метода Delete
func TestPostHandler_Delete(t *testing.T) {
	mockService := new(MockPostService)
	handler := setupPostHandlerTest(mockService)

	tests := []struct {
		name           string // Название теста
		method         string // HTTP метод
		userID         int    // ID пользователя в контексте
		urlParam       string // URL параметр {id}
		mockSetup      func() // Настройка мока
		expectedStatus int    // Ожидаемый статус ответа
		expectedBody   string // Ожидаемое тело ответа
	}{
		{
			name:     "Успешное удаление поста",
			method:   http.MethodDelete,
			userID:   1,
			urlParam: "1",
			mockSetup: func() {
				mockService.On("Delete", mock.Anything, 1, 1).Return(nil)
			},
			expectedStatus: http.StatusNoContent,
			expectedBody:   "",
		},
		{
			name:           "Ошибка: пользователь не аутентифицирован",
			method:         http.MethodDelete,
			userID:         0,
			urlParam:       "1",
			mockSetup:      func() {},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   `"message":"Unauthorized"`,
		},
		{
			name:           "Ошибка: некорректный ID поста",
			method:         http.MethodDelete,
			userID:         1,
			urlParam:       "invalid",
			mockSetup:      func() {},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `"message":"Invalid post ID"`,
		},
		{
			name:     "Ошибка: пост не найден",
			method:   http.MethodDelete,
			userID:   1,
			urlParam: "999",
			mockSetup: func() {
				mockService.On("Delete", mock.Anything, 999, 1).Return(apperrors.ErrPostNotFound)
			},
			expectedStatus: http.StatusNotFound,
			expectedBody:   `"message":"Post not found"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			req := setupRequestWithUserID(tt.method, "/api/posts/"+tt.urlParam, nil, tt.userID)
			req = setupRequestWithChiURLParam(req, "id", tt.urlParam)
			w := httptest.NewRecorder()

			handler.Delete(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.expectedBody != "" {
				assert.Contains(t, w.Body.String(), tt.expectedBody)
			}

			mockService.AssertExpectations(t)
		})
	}
}

// TestPostHandler_GetByAuthor — тесты для метода GetByAuthor
func TestPostHandler_GetByAuthor(t *testing.T) {
	mockService := new(MockPostService)
	handler := setupPostHandlerTest(mockService)

	now := time.Now()
	testPosts := []*model.Post{
		{
			ID:        1,
			Title:     "Author Post",
			Content:   "Content",
			AuthorID:  1,
			Status:    "published",
			CreatedAt: now,
			UpdatedAt: now,
		},
	}

	tests := []struct {
		name           string // Название теста
		method         string // HTTP метод
		urlParam       string // URL параметр {authorID}
		queryParams    string // Query параметры
		mockSetup      func() // Настройка мока
		expectedStatus int    // Ожидаемый статус ответа
		expectedBody   string // Ожидаемое тело ответа
	}{
		{
			name:        "Успешное получение постов автора",
			method:      http.MethodGet,
			urlParam:    "1",
			queryParams: "",
			mockSetup: func() {
				mockService.On("GetByAuthor", mock.Anything, 1, 10, 0).Return(testPosts, 1, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `"author_id":1`,
		},
		{
			name:        "Успешное получение с пагинацией",
			method:      http.MethodGet,
			urlParam:    "1",
			queryParams: "?limit=5&offset=10",
			mockSetup: func() {
				mockService.On("GetByAuthor", mock.Anything, 1, 5, 10).Return(testPosts, 1, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `"author_id":1`,
		},
		{
			name:           "Ошибка: неправильный метод",
			method:         http.MethodPost,
			urlParam:       "1",
			queryParams:    "",
			mockSetup:      func() {},
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   `"message":"Method not allowed"`,
		},
		{
			name:           "Ошибка: некорректный ID автора",
			method:         http.MethodGet,
			urlParam:       "invalid",
			queryParams:    "",
			mockSetup:      func() {},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `"message":"Invalid author ID"`,
		},
		{
			name:        "Ошибка: сервис вернул ошибку",
			method:      http.MethodGet,
			urlParam:    "2",
			queryParams: "",
			mockSetup: func() {
				mockService.On("GetByAuthor", mock.Anything, 2, 10, 0).Return([]*model.Post(nil), 0, errors.New("service error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `"message":"Internal server error"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()

			req := setupRequestWithUserID(tt.method, "/api/users/"+tt.urlParam+"/posts"+tt.queryParams, nil, 0)
			req = setupRequestWithChiURLParam(req, "authorID", tt.urlParam)
			w := httptest.NewRecorder()

			handler.GetByAuthor(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedBody)

			mockService.AssertExpectations(t)
		})
	}
}
