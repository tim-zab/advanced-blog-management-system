package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

// TestNewJWTManager проверяет создание нового менеджера JWT
func TestNewJWTManager(t *testing.T) {
	secretKey := "test-secret-key"
	ttlHours := 24

	manager := NewJWTManager(secretKey, ttlHours)

	assert.NotNil(t, manager)
	assert.Equal(t, []byte(secretKey), manager.secretKey)
	assert.Equal(t, time.Duration(ttlHours)*time.Hour, manager.ttl)
}

// TestGenerateToken проверяет генерацию JWT токена
func TestGenerateToken(t *testing.T) {
	secretKey := "test-secret-key"
	ttlHours := 1
	manager := NewJWTManager(secretKey, ttlHours)

	userID := 123
	email := "test@example.com"
	username := "testuser"

	token, expiresAt, err := manager.GenerateToken(userID, email, username)

	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.True(t, expiresAt.After(time.Now()))
	// Используем приблизительное сравнение, т.к. время может быть чуть меньше (из-за задержки выполнения)
	assert.WithinDuration(t, time.Now().Add(time.Duration(ttlHours)*time.Hour), expiresAt, time.Second)

	// Валидируем структуру токена
	parsedToken, err := jwt.ParseWithClaims(token, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return manager.secretKey, nil
	})
	assert.NoError(t, err)
	assert.True(t, parsedToken.Valid)

	claims, ok := parsedToken.Claims.(*Claims)
	assert.True(t, ok)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, email, claims.Email)
	assert.Equal(t, username, claims.Username)
	assert.Equal(t, "blog-api", claims.Issuer)
	assert.Equal(t, "user", claims.Subject)
	assert.True(t, claims.ExpiresAt.After(time.Now()))
	assert.True(t, claims.NotBefore.Time.Equal(claims.IssuedAt.Time))
}

// TestValidateToken_Success проверяет успешную валидацию токена
func TestValidateToken_Success(t *testing.T) {
	secretKey := "test-secret-key"
	ttlHours := 1
	manager := NewJWTManager(secretKey, ttlHours)

	userID := 123
	email := "test@example.com"
	username := "testuser"

	token, _, err := manager.GenerateToken(userID, email, username)
	assert.NoError(t, err)

	claims, err := manager.ValidateToken(token)

	assert.NoError(t, err)
	assert.NotNil(t, claims)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, email, claims.Email)
	assert.Equal(t, username, claims.Username)
	assert.True(t, claims.ExpiresAt.After(time.Now()))
}

// TestValidateToken_InvalidToken проверяет валидацию некорректного токена
func TestValidateToken_InvalidToken(t *testing.T) {
	secretKey := "test-secret-key"
	ttlHours := 1
	manager := NewJWTManager(secretKey, ttlHours)

	invalidToken := "invalid.jwt.token"

	claims, err := manager.ValidateToken(invalidToken)

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidToken, err)
	assert.Nil(t, claims)
}

// TestValidateToken_ExpiredToken проверяет валидацию просроченного токена.
func TestValidateToken_ExpiredToken(t *testing.T) {
	secretKey := "test-secret-key"
	manager := NewJWTManager(secretKey, 1)

	// Создаем просроченный токен вручную
	expiredTime := time.Now().Add(-1 * time.Hour)
	claims := &Claims{
		UserID:   123,
		Email:    "test@example.com",
		Username: "testuser",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiredTime),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			NotBefore: jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			Issuer:    "blog-api",
			Subject:   "user",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(manager.secretKey)
	assert.NoError(t, err)

	parsedClaims, err := manager.ValidateToken(tokenString)

	// Ожидаем ErrInvalidToken, так как jwt.ParseWithClaims возвращает ошибку для истекших токенов
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidToken, err)
	assert.Nil(t, parsedClaims)
}

// TestValidateToken_WrongSecret проверяет валидацию токена с неправильным секретом
func TestValidateToken_WrongSecret(t *testing.T) {
	secretKey := "test-secret-key"
	manager := NewJWTManager(secretKey, 1)

	// Создаем токен с другим секретом
	wrongManager := NewJWTManager("wrong-secret", 1)
	token, _, err := wrongManager.GenerateToken(123, "test@example.com", "testuser")
	assert.NoError(t, err)

	claims, err := manager.ValidateToken(token)

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidToken, err)
	assert.Nil(t, claims)
}

// TestValidateToken_MalformedClaims проверяет валидацию токена с некорректными claims
func TestValidateToken_MalformedClaims(t *testing.T) {
	secretKey := "test-secret-key"
	manager := NewJWTManager(secretKey, 1)

	// Создаем токен с MapClaims с неправильными ключами, чтобы поля не заполнились
	wrongClaimsToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userid": 123,                // неправильный ключ, должен быть "user_id"
		"mail":   "test@example.com", // неправильный ключ, должен быть "email"
		"user":   "testuser",         // неправильный ключ, должен быть "username"
		"exp":    time.Now().Add(1 * time.Hour).Unix(),
		"iat":    time.Now().Unix(),
		"nbf":    time.Now().Unix(),
		"iss":    "blog-api",
		"sub":    "user",
	})
	wrongTokenString, err := wrongClaimsToken.SignedString(manager.secretKey)
	assert.NoError(t, err)

	claims, err := manager.ValidateToken(wrongTokenString)

	// Т.к. jwt.ParseWithClaims успешно парсит токен с неправильными ключами,
	// но при этом поля Claims остаются нулевыми (UserID=0, Email="", Username=""),
	// и token.Valid=true (если время не истекло), то тест ожидает успех (err=nil).
	// Но claims будут с нулевыми значениями.
	assert.NoError(t, err) // Ожидаем успех, так как токен валиден по подписи и времени
	assert.NotNil(t, claims)
	assert.Equal(t, 0, claims.UserID)    // Поле не заполнилось из-за неправильного ключа
	assert.Equal(t, "", claims.Email)    // Поле не заполнилось
	assert.Equal(t, "", claims.Username) // Поле не заполнилось
}
