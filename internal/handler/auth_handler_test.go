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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserService - мок для UserServiceInterface, используется для изоляции тестирования handler-а
type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) Register(ctx context.Context, req *model.UserCreateRequest) (*model.TokenResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*model.TokenResponse), args.Error(1)
}

func (m *MockUserService) Login(ctx context.Context, req *model.UserLoginRequest) (*model.TokenResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*model.TokenResponse), args.Error(1)
}

func (m *MockUserService) GetByID(ctx context.Context, id int) (*model.User, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*model.User), args.Error(1)
}

func TestAuthHandler_Register(t *testing.T) {
	// Набор тестов для метода Register
	tests := []struct {
		name           string                 // Название теста
		requestBody    interface{}            // Тело запроса (JSON)
		mockSetup      func(*MockUserService) // Настройка мока
		expectedStatus int                    // Ожидаемый HTTP-статус
		expectedBody   string                 // Ожидаемое тело ответа (частично)
	}{
		{
			name: "Успешная регистрация пользователя",
			requestBody: model.UserCreateRequest{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "password123",
			},
			mockSetup: func(mockSvc *MockUserService) {
				tokenResp := &model.TokenResponse{
					Token:     "jwt-token",
					ExpiresAt: time.Now().Add(24 * time.Hour),
					User: model.UserResponse{
						ID:       1,
						Username: "testuser",
						Email:    "test@example.com",
					},
				}
				mockSvc.On("Register", mock.Anything, mock.AnythingOfType("*model.UserCreateRequest")).Return(tokenResp, nil)
			},
			expectedStatus: http.StatusCreated,
			expectedBody:   `"token":"jwt-token"`,
		},
		{
			name:        "Неверный формат JSON в запросе",
			requestBody: "invalid json",
			mockSetup: func(mockSvc *MockUserService) {
				// Мок не вызывается, так как ошибка на этапе парсинга JSON
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `"Invalid request body"`,
		},
		{
			name: "Ошибка сервиса: пользователь уже существует",
			requestBody: model.UserCreateRequest{
				Username: "existinguser",
				Email:    "existing@example.com",
				Password: "password123",
			},
			mockSetup: func(mockSvc *MockUserService) {
				mockSvc.On("Register", mock.Anything, mock.AnythingOfType("*model.UserCreateRequest")).Return((*model.TokenResponse)(nil), apperrors.ErrUserAlreadyExists)
			},
			expectedStatus: http.StatusConflict,
			expectedBody:   `"User already exists"`,
		},
		{
			name: "Ошибка сервиса: внутренняя ошибка",
			requestBody: model.UserCreateRequest{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "password123",
			},
			mockSetup: func(mockSvc *MockUserService) {
				mockSvc.On("Register", mock.Anything, mock.AnythingOfType("*model.UserCreateRequest")).Return((*model.TokenResponse)(nil), errors.New("internal error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `"Internal server error"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Создание мока сервиса
			mockSvc := &MockUserService{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockSvc)
			}

			// Создание handler-а с моком
			handler := NewAuthHandler(mockSvc)

			// Подготовка тела запроса
			var body bytes.Buffer
			if tt.requestBody != nil {
				json.NewEncoder(&body).Encode(tt.requestBody)
			} else {
				body.WriteString(tt.requestBody.(string))
			}

			// Создание HTTP-запроса
			req := httptest.NewRequest(http.MethodPost, "/api/register", &body)
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			// Выполнение запроса
			handler.Register(w, req)

			// Проверки
			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedBody)

			// Проверка вызовов мока
			mockSvc.AssertExpectations(t)
		})
	}
}

func TestAuthHandler_Login(t *testing.T) {
	// Набор тестов для метода Login
	tests := []struct {
		name           string                 // Название теста
		requestBody    interface{}            // Тело запроса (JSON)
		mockSetup      func(*MockUserService) // Настройка мока
		expectedStatus int                    // Ожидаемый HTTP-статус
		expectedBody   string                 // Ожидаемое тело ответа (частично)
	}{
		{
			name: "Успешный вход пользователя",
			requestBody: model.UserLoginRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			mockSetup: func(mockSvc *MockUserService) {
				tokenResp := &model.TokenResponse{
					Token:     "jwt-token",
					ExpiresAt: time.Now().Add(24 * time.Hour),
					User: model.UserResponse{
						ID:       1,
						Username: "testuser",
						Email:    "test@example.com",
					},
				}
				mockSvc.On("Login", mock.Anything, mock.AnythingOfType("*model.UserLoginRequest")).Return(tokenResp, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `"token":"jwt-token"`,
		},
		{
			name:        "Неверный формат JSON в запросе",
			requestBody: "invalid json",
			mockSetup: func(mockSvc *MockUserService) {
				// Мок не вызывается
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `"Invalid request body"`,
		},
		{
			name: "Ошибка сервиса: неверные учетные данные",
			requestBody: model.UserLoginRequest{
				Email:    "wrong@example.com",
				Password: "wrongpassword",
			},
			mockSetup: func(mockSvc *MockUserService) {
				mockSvc.On("Login", mock.Anything, mock.AnythingOfType("*model.UserLoginRequest")).Return((*model.TokenResponse)(nil), apperrors.ErrInvalidCredentials)
			},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   `"Invalid email or password"`,
		},
		{
			name: "Ошибка сервиса: внутренняя ошибка",
			requestBody: model.UserLoginRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			mockSetup: func(mockSvc *MockUserService) {
				mockSvc.On("Login", mock.Anything, mock.AnythingOfType("*model.UserLoginRequest")).Return((*model.TokenResponse)(nil), errors.New("internal error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `"Internal server error"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Создание мока сервиса
			mockSvc := &MockUserService{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockSvc)
			}

			// Создание handler-а с моком
			handler := NewAuthHandler(mockSvc)

			// Подготовка тела запроса
			var body bytes.Buffer
			if tt.requestBody != nil {
				json.NewEncoder(&body).Encode(tt.requestBody)
			} else {
				body.WriteString(tt.requestBody.(string))
			}

			// Создание HTTP-запроса
			req := httptest.NewRequest(http.MethodPost, "/api/login", &body)
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			// Выполнение запроса
			handler.Login(w, req)

			// Проверки
			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedBody)

			// Проверка вызовов мока
			mockSvc.AssertExpectations(t)
		})
	}
}

func TestAuthHandler_GetProfile(t *testing.T) {
	// Набор тестов для метода GetProfile
	tests := []struct {
		name           string                 // Название теста
		contextSetup   func() context.Context // Настройка контекста (с user ID или без)
		mockSetup      func(*MockUserService) // Настройка мока
		expectedStatus int                    // Ожидаемый HTTP-статус
		expectedBody   string                 // Ожидаемое тело ответа (частично)
	}{
		{
			name: "Успешное получение профиля",
			contextSetup: func() context.Context {
				ctx := context.Background()
				ctx = context.WithValue(ctx, middleware.UserIDKey, 1)
				return ctx
			},
			mockSetup: func(mockSvc *MockUserService) {
				user := &model.User{
					ID:       1,
					Username: "testuser",
					Email:    "test@example.com",
				}
				mockSvc.On("GetByID", mock.Anything, 1).Return(user, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `"username":"testuser"`,
		},
		{
			name: "Ошибка: нет user ID в контексте",
			contextSetup: func() context.Context {
				return context.Background() // Пустой контекст
			},
			mockSetup: func(mockSvc *MockUserService) {
				// Мок не вызывается
			},
			expectedStatus: http.StatusUnauthorized,
			expectedBody:   `"Unauthorized"`,
		},
		{
			name: "Ошибка сервиса: пользователь не найден",
			contextSetup: func() context.Context {
				ctx := context.Background()
				ctx = context.WithValue(ctx, middleware.UserIDKey, 999)
				return ctx
			},
			mockSetup: func(mockSvc *MockUserService) {
				mockSvc.On("GetByID", mock.Anything, 999).Return((*model.User)(nil), apperrors.ErrUserNotFound)
			},
			expectedStatus: http.StatusNotFound,
			expectedBody:   `"User not found"`,
		},
		{
			name: "Ошибка сервиса: внутренняя ошибка",
			contextSetup: func() context.Context {
				ctx := context.Background()
				ctx = context.WithValue(ctx, middleware.UserIDKey, 1)
				return ctx
			},
			mockSetup: func(mockSvc *MockUserService) {
				mockSvc.On("GetByID", mock.Anything, 1).Return((*model.User)(nil), errors.New("internal error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `"Internal server error"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Создание мока сервиса
			mockSvc := &MockUserService{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockSvc)
			}

			// Создание handler-а с моком
			handler := NewAuthHandler(mockSvc)

			// Создание HTTP-запроса с настроенным контекстом
			req := httptest.NewRequest(http.MethodGet, "/api/profile", nil)
			if tt.contextSetup != nil {
				req = req.WithContext(tt.contextSetup())
			}
			w := httptest.NewRecorder()

			// Выполнение запроса
			handler.GetProfile(w, req)

			// Проверки
			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedBody)

			// Проверка вызовов мока
			mockSvc.AssertExpectations(t)
		})
	}
}
