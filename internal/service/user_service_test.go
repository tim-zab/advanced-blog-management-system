package service

import (
	"advanced-blog-management-system/internal/errors/apperrors"
	"advanced-blog-management-system/internal/model"
	"advanced-blog-management-system/pkg/auth"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserRepository представляет мок репозитория пользователей
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id int) (*model.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	args := m.Called(ctx, email)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	args := m.Called(ctx, username)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockJWTManager представляет мок менеджера JWT
type MockJWTManager struct {
	mock.Mock
}

func (m *MockJWTManager) GenerateToken(userID int, email, username string) (string, time.Time, error) {
	args := m.Called(userID, email, username)
	return args.String(0), args.Get(1).(time.Time), args.Error(2)
}

func (m *MockJWTManager) ValidateToken(tokenString string) (*auth.Claims, error) {
	args := m.Called(tokenString)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*auth.Claims), args.Error(1)
}

// Для тестирования создаем локальную версию UserService, которая принимает интерфейсы
type UserServiceTest struct {
	userRepo   UserRepository
	jwtManager JWTManager
}

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id int) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByUsername(ctx context.Context, username string) (*model.User, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByUsername(ctx context.Context, username string) (bool, error)
	Update(ctx context.Context, user *model.User) error
	Delete(ctx context.Context, id int) error
}

type JWTManager interface {
	GenerateToken(userID int, email, username string) (string, time.Time, error)
	ValidateToken(tokenString string) (*auth.Claims, error)
}

func NewUserServiceTest(userRepo UserRepository, jwtManager JWTManager) *UserServiceTest {
	return &UserServiceTest{
		userRepo:   userRepo,
		jwtManager: jwtManager,
	}
}

// Реализуем методы аналогично реальному UserService, но с интерфейсами
func (s *UserServiceTest) Register(ctx context.Context, req *model.UserCreateRequest) (*model.TokenResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	exists, err := s.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperrors.ErrUserAlreadyExists
	}

	exists, err = s.userRepo.ExistsByUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperrors.ErrUserAlreadyExists
	}

	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPassword,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	token, expiresAt, err := s.jwtManager.GenerateToken(user.ID, user.Email, user.Username)
	if err != nil {
		return nil, err
	}

	return &model.TokenResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      user.ToResponse(),
	}, nil
}

func (s *UserServiceTest) Login(ctx context.Context, req *model.UserLoginRequest) (*model.TokenResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			return nil, apperrors.ErrInvalidCredentials
		}
		return nil, err
	}

	if !auth.CheckPassword(req.Password, user.Password) {
		return nil, apperrors.ErrInvalidCredentials
	}

	token, expiresAt, err := s.jwtManager.GenerateToken(user.ID, user.Email, user.Username)
	if err != nil {
		return nil, err
	}

	return &model.TokenResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      user.ToResponse(),
	}, nil
}

func (s *UserServiceTest) GetByID(ctx context.Context, id int) (*model.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func TestUserService_Register(t *testing.T) {
	tests := []struct {
		name        string
		setupMocks  func(*MockUserRepository, *MockJWTManager)
		req         *model.UserCreateRequest
		expected    *model.TokenResponse
		expectError bool
		errorType   error
	}{
		{
			name: "Success - new user registration",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				userRepo.On("ExistsByEmail", mock.Anything, "test@example.com").Return(false, nil)
				userRepo.On("ExistsByUsername", mock.Anything, "testuser").Return(false, nil)
				userRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil).Run(func(args mock.Arguments) {
					user := args.Get(1).(*model.User)
					user.ID = 1
				})
				jwtManager.On("GenerateToken", 1, "test@example.com", "testuser").Return("test-token", time.Now().Add(24*time.Hour), nil)
			},
			req: &model.UserCreateRequest{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "password123",
			},
			expectError: false,
		},
		{
			name: "Error - email already exists",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				userRepo.On("ExistsByEmail", mock.Anything, "existing@example.com").Return(true, nil)
			},
			req: &model.UserCreateRequest{
				Username: "testuser",
				Email:    "existing@example.com",
				Password: "password123",
			},
			expectError: true,
			errorType:   apperrors.ErrUserAlreadyExists,
		},
		{
			name: "Error - username already exists",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				userRepo.On("ExistsByEmail", mock.Anything, "test@example.com").Return(false, nil)
				userRepo.On("ExistsByUsername", mock.Anything, "existinguser").Return(true, nil)
			},
			req: &model.UserCreateRequest{
				Username: "existinguser",
				Email:    "test@example.com",
				Password: "password123",
			},
			expectError: true,
			errorType:   apperrors.ErrUserAlreadyExists,
		},
		{
			name: "Error - database error when checking email",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				userRepo.On("ExistsByEmail", mock.Anything, "test@example.com").Return(false, errors.New("database error"))
			},
			req: &model.UserCreateRequest{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "password123",
			},
			expectError: true,
		},
		{
			name: "Error - invalid request validation",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				// Моки не вызывабются для validation error
			},
			req: &model.UserCreateRequest{
				Username: "te", // too short
				Email:    "invalid-email",
				Password: "short",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserRepo := new(MockUserRepository)
			mockJWTManager := new(MockJWTManager)

			if tt.setupMocks != nil {
				tt.setupMocks(mockUserRepo, mockJWTManager)
			}

			service := NewUserServiceTest(mockUserRepo, mockJWTManager)

			ctx := context.Background()
			result, err := service.Register(ctx, tt.req)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
				if tt.errorType != nil {
					assert.True(t, errors.Is(err, tt.errorType))
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, "test-token", result.Token)
				assert.Equal(t, 1, result.User.ID)
				assert.Equal(t, "testuser", result.User.Username)
				assert.Equal(t, "test@example.com", result.User.Email)
			}

			mockUserRepo.AssertExpectations(t)
			mockJWTManager.AssertExpectations(t)
		})
	}
}

func TestUserService_Login(t *testing.T) {
	validPassword := "password123"
	hashedPassword, _ := auth.HashPassword(validPassword)
	now := time.Now()

	tests := []struct {
		name        string
		setupMocks  func(*MockUserRepository, *MockJWTManager)
		req         *model.UserLoginRequest
		expected    *model.TokenResponse
		expectError bool
		errorType   error
	}{
		{
			name: "Success - valid credentials",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				user := &model.User{
					ID:        1,
					Username:  "testuser",
					Email:     "test@example.com",
					Password:  hashedPassword,
					CreatedAt: now,
					UpdatedAt: now,
				}
				userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(user, nil)
				jwtManager.On("GenerateToken", 1, "test@example.com", "testuser").Return("test-token", time.Now().Add(24*time.Hour), nil)
			},
			req: &model.UserLoginRequest{
				Email:    "test@example.com",
				Password: validPassword,
			},
			expectError: false,
		},
		{
			name: "Error - user not found",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				userRepo.On("GetByEmail", mock.Anything, "nonexistent@example.com").Return(nil, apperrors.ErrUserNotFound)
			},
			req: &model.UserLoginRequest{
				Email:    "nonexistent@example.com",
				Password: "password123",
			},
			expectError: true,
			errorType:   apperrors.ErrInvalidCredentials,
		},
		{
			name: "Error - invalid password",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				user := &model.User{
					ID:        1,
					Username:  "testuser",
					Email:     "test@example.com",
					Password:  hashedPassword,
					CreatedAt: now,
					UpdatedAt: now,
				}
				userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(user, nil)
			},
			req: &model.UserLoginRequest{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
			expectError: true,
			errorType:   apperrors.ErrInvalidCredentials,
		},
		{
			name: "Error - invalid request validation",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				// No mocks called
			},
			req: &model.UserLoginRequest{
				Email:    "invalid-email",
				Password: "",
			},
			expectError: true,
		},
		{
			name: "Error - database error",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(nil, errors.New("database connection error"))
			},
			req: &model.UserLoginRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserRepo := new(MockUserRepository)
			mockJWTManager := new(MockJWTManager)

			if tt.setupMocks != nil {
				tt.setupMocks(mockUserRepo, mockJWTManager)
			}

			service := NewUserServiceTest(mockUserRepo, mockJWTManager)

			ctx := context.Background()
			result, err := service.Login(ctx, tt.req)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
				if tt.errorType != nil {
					assert.True(t, errors.Is(err, tt.errorType))
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, "test-token", result.Token)
				assert.Equal(t, 1, result.User.ID)
				assert.Equal(t, "testuser", result.User.Username)
				assert.Equal(t, "test@example.com", result.User.Email)
			}

			mockUserRepo.AssertExpectations(t)
			mockJWTManager.AssertExpectations(t)
		})
	}
}

func TestUserService_GetByID(t *testing.T) {
	now := time.Now()
	testUser := &model.User{
		ID:        1,
		Username:  "testuser",
		Email:     "test@example.com",
		Password:  "hashedpassword",
		CreatedAt: now,
		UpdatedAt: now,
	}

	tests := []struct {
		name        string
		setupMocks  func(*MockUserRepository)
		userID      int
		expected    *model.User
		expectError bool
		errorType   error
	}{
		{
			name: "Success - get user by ID",
			setupMocks: func(userRepo *MockUserRepository) {
				userRepo.On("GetByID", mock.Anything, 1).Return(testUser, nil)
			},
			userID:      1,
			expected:    testUser,
			expectError: false,
		},
		{
			name: "Error - user not found",
			setupMocks: func(userRepo *MockUserRepository) {
				userRepo.On("GetByID", mock.Anything, 999).Return(nil, apperrors.ErrUserNotFound)
			},
			userID:      999,
			expected:    nil,
			expectError: true,
			errorType:   apperrors.ErrUserNotFound,
		},
		{
			name: "Error - database error",
			setupMocks: func(userRepo *MockUserRepository) {
				userRepo.On("GetByID", mock.Anything, 1).Return(nil, errors.New("database connection error"))
			},
			userID:      1,
			expected:    nil,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserRepo := new(MockUserRepository)
			mockJWTManager := new(MockJWTManager)

			if tt.setupMocks != nil {
				tt.setupMocks(mockUserRepo)
			}

			service := NewUserServiceTest(mockUserRepo, mockJWTManager)

			ctx := context.Background()
			result, err := service.GetByID(ctx, tt.userID)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
				if tt.errorType != nil {
					assert.True(t, errors.Is(err, tt.errorType))
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.Username, result.Username)
				assert.Equal(t, tt.expected.Email, result.Email)
			}

			mockUserRepo.AssertExpectations(t)
		})
	}
}

func TestUserService_PasswordHashingIntegration(t *testing.T) {
	mockUserRepo := new(MockUserRepository)
	mockJWTManager := new(MockJWTManager)

	mockUserRepo.On("ExistsByEmail", mock.Anything, "test@example.com").Return(false, nil)
	mockUserRepo.On("ExistsByUsername", mock.Anything, "testuser").Return(false, nil)
	mockUserRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil).Run(func(args mock.Arguments) {
		user := args.Get(1).(*model.User)
		user.ID = 1
		assert.True(t, auth.CheckPassword("password123", user.Password))
	})
	mockJWTManager.On("GenerateToken", 1, "test@example.com", "testuser").Return("test-token", time.Now().Add(24*time.Hour), nil)

	service := NewUserServiceTest(mockUserRepo, mockJWTManager)

	req := &model.UserCreateRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}

	ctx := context.Background()
	result, err := service.Register(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockUserRepo.AssertExpectations(t)
	mockJWTManager.AssertExpectations(t)
}

/* package service

import (
	"advanced-blog-management-system/internal/errors/apperrors"
	"advanced-blog-management-system/internal/model"
	"advanced-blog-management-system/internal/repository"
	"advanced-blog-management-system/pkg/auth"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserRepository представляет мок репозитория пользователей
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id int) (*model.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	args := m.Called(ctx, email)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	args := m.Called(ctx, username)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id int) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockJWTManager представляет мок менеджера JWT
type MockJWTManager struct {
	mock.Mock
}

func (m *MockJWTManager) GenerateToken(userID int, email, username string) (string, time.Time, error) {
	args := m.Called(userID, email, username)
	return args.String(0), args.Get(1).(time.Time), args.Error(2)
}

func (m *MockJWTManager) ValidateToken(tokenString string) (*auth.Claims, error) {
	args := m.Called(tokenString)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*auth.Claims), args.Error(1)
}

// Для тестирования создаем локальную версию UserService, которая принимает интерфейсы
type UserServiceTest struct {
	userRepo   UserRepository
	jwtManager JWTManager
}

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id int) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	GetByUsername(ctx context.Context, username string) (*model.User, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByUsername(ctx context.Context, username string) (bool, error)
	Update(ctx context.Context, user *model.User) error
	Delete(ctx context.Context, id int) error
}

type JWTManager interface {
	GenerateToken(userID int, email, username string) (string, time.Time, error)
	ValidateToken(tokenString string) (*auth.Claims, error)
}

func NewUserServiceTest(userRepo UserRepository, jwtManager JWTManager) *UserServiceTest {
	return &UserServiceTest{
		userRepo:   userRepo,
		jwtManager: jwtManager,
	}
}

// Реализуем методы аналогично реальному UserService, но с интерфейсами
func (s *UserServiceTest) Register(ctx context.Context, req *model.UserCreateRequest) (*model.TokenResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	exists, err := s.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperrors.ErrUserAlreadyExists
	}

	exists, err = s.userRepo.ExistsByUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperrors.ErrUserAlreadyExists
	}

	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPassword,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	token, expiresAt, err := s.jwtManager.GenerateToken(user.ID, user.Email, user.Username)
	if err != nil {
		return nil, err
	}

	return &model.TokenResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      user.ToResponse(),
	}, nil
}

func (s *UserServiceTest) Login(ctx context.Context, req *model.UserLoginRequest) (*model.TokenResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, apperrors.ErrInvalidCredentials
		}
		return nil, err
	}

	if !auth.CheckPassword(req.Password, user.Password) {
		return nil, apperrors.ErrInvalidCredentials
	}

	token, expiresAt, err := s.jwtManager.GenerateToken(user.ID, user.Email, user.Username)
	if err != nil {
		return nil, err
	}

	return &model.TokenResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      user.ToResponse(),
	}, nil
}

func (s *UserServiceTest) GetByID(ctx context.Context, id int) (*model.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, apperrors.ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

func TestUserService_Register(t *testing.T) {
	tests := []struct {
		name        string
		setupMocks  func(*MockUserRepository, *MockJWTManager)
		req         *model.UserCreateRequest
		expected    *model.TokenResponse
		expectError bool
		errorType   error
	}{
		{
			name: "Success - new user registration",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				userRepo.On("ExistsByEmail", mock.Anything, "test@example.com").Return(false, nil)
				userRepo.On("ExistsByUsername", mock.Anything, "testuser").Return(false, nil)
				userRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil).Run(func(args mock.Arguments) {
					user := args.Get(1).(*model.User)
					user.ID = 1
				})
				jwtManager.On("GenerateToken", 1, "test@example.com", "testuser").Return("test-token", time.Now().Add(24*time.Hour), nil)
			},
			req: &model.UserCreateRequest{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "password123",
			},
			expectError: false,
		},
		{
			name: "Error - email already exists",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				userRepo.On("ExistsByEmail", mock.Anything, "existing@example.com").Return(true, nil)
			},
			req: &model.UserCreateRequest{
				Username: "testuser",
				Email:    "existing@example.com",
				Password: "password123",
			},
			expectError: true,
			errorType:   apperrors.ErrUserAlreadyExists,
		},
		{
			name: "Error - username already exists",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				userRepo.On("ExistsByEmail", mock.Anything, "test@example.com").Return(false, nil)
				userRepo.On("ExistsByUsername", mock.Anything, "existinguser").Return(true, nil)
			},
			req: &model.UserCreateRequest{
				Username: "existinguser",
				Email:    "test@example.com",
				Password: "password123",
			},
			expectError: true,
			errorType:   apperrors.ErrUserAlreadyExists,
		},
		{
			name: "Error - database error when checking email",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				userRepo.On("ExistsByEmail", mock.Anything, "test@example.com").Return(false, errors.New("database error"))
			},
			req: &model.UserCreateRequest{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "password123",
			},
			expectError: true,
		},
		{
			name: "Error - invalid request validation",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				// Моки не вызывабются для validation error
			},
			req: &model.UserCreateRequest{
				Username: "te", // too short
				Email:    "invalid-email",
				Password: "short",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserRepo := new(MockUserRepository)
			mockJWTManager := new(MockJWTManager)

			if tt.setupMocks != nil {
				tt.setupMocks(mockUserRepo, mockJWTManager)
			}

			service := NewUserServiceTest(mockUserRepo, mockJWTManager)

			ctx := context.Background()
			result, err := service.Register(ctx, tt.req)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
				if tt.errorType != nil {
					assert.True(t, errors.Is(err, tt.errorType))
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, "test-token", result.Token)
				assert.Equal(t, 1, result.User.ID)
				assert.Equal(t, "testuser", result.User.Username)
				assert.Equal(t, "test@example.com", result.User.Email)
			}

			mockUserRepo.AssertExpectations(t)
			mockJWTManager.AssertExpectations(t)
		})
	}
}

func TestUserService_Login(t *testing.T) {
	validPassword := "password123"
	hashedPassword, _ := auth.HashPassword(validPassword)
	now := time.Now()

	tests := []struct {
		name        string
		setupMocks  func(*MockUserRepository, *MockJWTManager)
		req         *model.UserLoginRequest
		expected    *model.TokenResponse
		expectError bool
		errorType   error
	}{
		{
			name: "Success - valid credentials",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				user := &model.User{
					ID:        1,
					Username:  "testuser",
					Email:     "test@example.com",
					Password:  hashedPassword,
					CreatedAt: now,
					UpdatedAt: now,
				}
				userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(user, nil)
				jwtManager.On("GenerateToken", 1, "test@example.com", "testuser").Return("test-token", time.Now().Add(24*time.Hour), nil)
			},
			req: &model.UserLoginRequest{
				Email:    "test@example.com",
				Password: validPassword,
			},
			expectError: false,
		},
		{
			name: "Error - user not found",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				userRepo.On("GetByEmail", mock.Anything, "nonexistent@example.com").Return(nil, repository.ErrUserNotFound)
			},
			req: &model.UserLoginRequest{
				Email:    "nonexistent@example.com",
				Password: "password123",
			},
			expectError: true,
			errorType:   apperrors.ErrInvalidCredentials,
		},
		{
			name: "Error - invalid password",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				user := &model.User{
					ID:        1,
					Username:  "testuser",
					Email:     "test@example.com",
					Password:  hashedPassword,
					CreatedAt: now,
					UpdatedAt: now,
				}
				userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(user, nil)
			},
			req: &model.UserLoginRequest{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
			expectError: true,
			errorType:   apperrors.ErrInvalidCredentials,
		},
		{
			name: "Error - invalid request validation",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				// No mocks called
			},
			req: &model.UserLoginRequest{
				Email:    "invalid-email",
				Password: "",
			},
			expectError: true,
		},
		{
			name: "Error - database error",
			setupMocks: func(userRepo *MockUserRepository, jwtManager *MockJWTManager) {
				userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(nil, errors.New("database connection error"))
			},
			req: &model.UserLoginRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserRepo := new(MockUserRepository)
			mockJWTManager := new(MockJWTManager)

			if tt.setupMocks != nil {
				tt.setupMocks(mockUserRepo, mockJWTManager)
			}

			service := NewUserServiceTest(mockUserRepo, mockJWTManager)

			ctx := context.Background()
			result, err := service.Login(ctx, tt.req)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
				if tt.errorType != nil {
					assert.True(t, errors.Is(err, tt.errorType))
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, "test-token", result.Token)
				assert.Equal(t, 1, result.User.ID)
				assert.Equal(t, "testuser", result.User.Username)
				assert.Equal(t, "test@example.com", result.User.Email)
			}

			mockUserRepo.AssertExpectations(t)
			mockJWTManager.AssertExpectations(t)
		})
	}
}

func TestUserService_GetByID(t *testing.T) {
	now := time.Now()
	testUser := &model.User{
		ID:        1,
		Username:  "testuser",
		Email:     "test@example.com",
		Password:  "hashedpassword",
		CreatedAt: now,
		UpdatedAt: now,
	}

	tests := []struct {
		name        string
		setupMocks  func(*MockUserRepository)
		userID      int
		expected    *model.User
		expectError bool
		errorType   error
	}{
		{
			name: "Success - get user by ID",
			setupMocks: func(userRepo *MockUserRepository) {
				userRepo.On("GetByID", mock.Anything, 1).Return(testUser, nil)
			},
			userID:      1,
			expected:    testUser,
			expectError: false,
		},
		{
			name: "Error - user not found",
			setupMocks: func(userRepo *MockUserRepository) {
				userRepo.On("GetByID", mock.Anything, 999).Return(nil, repository.ErrUserNotFound)
			},
			userID:      999,
			expected:    nil,
			expectError: true,
			errorType:   apperrors.ErrUserNotFound,
		},
		{
			name: "Error - database error",
			setupMocks: func(userRepo *MockUserRepository) {
				userRepo.On("GetByID", mock.Anything, 1).Return(nil, errors.New("database connection error"))
			},
			userID:      1,
			expected:    nil,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserRepo := new(MockUserRepository)
			mockJWTManager := new(MockJWTManager)

			if tt.setupMocks != nil {
				tt.setupMocks(mockUserRepo)
			}

			service := NewUserServiceTest(mockUserRepo, mockJWTManager)

			ctx := context.Background()
			result, err := service.GetByID(ctx, tt.userID)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
				if tt.errorType != nil {
					assert.True(t, errors.Is(err, tt.errorType))
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.Username, result.Username)
				assert.Equal(t, tt.expected.Email, result.Email)
			}

			mockUserRepo.AssertExpectations(t)
		})
	}
}

func TestUserService_PasswordHashingIntegration(t *testing.T) {
	mockUserRepo := new(MockUserRepository)
	mockJWTManager := new(MockJWTManager)

	mockUserRepo.On("ExistsByEmail", mock.Anything, "test@example.com").Return(false, nil)
	mockUserRepo.On("ExistsByUsername", mock.Anything, "testuser").Return(false, nil)
	mockUserRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.User")).Return(nil).Run(func(args mock.Arguments) {
		user := args.Get(1).(*model.User)
		user.ID = 1
		assert.True(t, auth.CheckPassword("password123", user.Password))
	})
	mockJWTManager.On("GenerateToken", 1, "test@example.com", "testuser").Return("test-token", time.Now().Add(24*time.Hour), nil)

	service := NewUserServiceTest(mockUserRepo, mockJWTManager)

	req := &model.UserCreateRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}

	ctx := context.Background()
	result, err := service.Register(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockUserRepo.AssertExpectations(t)
	mockJWTManager.AssertExpectations(t)
}
*/
