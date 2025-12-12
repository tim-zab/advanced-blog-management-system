package auth

import (
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
)

// TestHashPasswordSuccess проверяет успешное хеширование пароля
func TestHashPasswordSuccess(t *testing.T) {
	password := "validpassword123"

	hash, err := HashPassword(password)

	assert.NoError(t, err, "Хеширование должно пройти без ошибок")
	assert.NotEmpty(t, hash, "Хеш не должен быть пустым")
	assert.NotEqual(t, password, hash, "Хеш не должен совпадать с исходным паролем")

	// Проверяем, что хеш можно проверить
	isValid := CheckPassword(password, hash)
	assert.True(t, isValid, "Хеш должен быть валидным для исходного пароля")
}

// TestHashPasswordEmpty проверяет хеширование пустого пароля
func TestHashPasswordEmpty(t *testing.T) {
	password := ""

	hash, err := HashPassword(password)

	assert.Error(t, err, "Хеширование пустого пароля должно вернуть ошибку")
	assert.Equal(t, ErrEmptyPassword, err, "Ошибка должна быть ErrEmptyPassword")
	assert.Empty(t, hash, "Хеш должен быть пустым для пустого пароля")
}

// TestCheckPasswordValid проверяет проверку правильного пароля
func TestCheckPasswordValid(t *testing.T) {
	password := "testpassword123"
	hash, _ := HashPassword(password)

	isValid := CheckPassword(password, hash)

	assert.True(t, isValid, "Пароль должен быть признан валидным")
}

// TestCheckPasswordInvalid проверяет проверку неправильного пароля
func TestCheckPasswordInvalid(t *testing.T) {
	password := "testpassword123"
	hash, _ := HashPassword(password)
	wrongPassword := "wrongpassword456"

	isValid := CheckPassword(wrongPassword, hash)

	assert.False(t, isValid, "Неправильный пароль должен быть признан невалидным")
}

// TestCheckPasswordEmptyHash проверяет проверку с пустым хешем
func TestCheckPasswordEmptyHash(t *testing.T) {
	password := "testpassword123"
	emptyHash := ""

	isValid := CheckPassword(password, emptyHash)

	assert.False(t, isValid, "Проверка с пустым хешем должна вернуть false")
}

// TestCheckPasswordEmptyPassword проверяет проверку с пустым паролем
func TestCheckPasswordEmptyPassword(t *testing.T) {
	password := ""
	hash, _ := HashPassword("testpassword123")

	isValid := CheckPassword(password, hash)

	assert.False(t, isValid, "Проверка с пустым паролем должна вернуть false")
}

// TestValidatePasswordStrengthValid проверяет валидацию сильного пароля
func TestValidatePasswordStrengthValid(t *testing.T) {
	validPasswords := []string{
		"StrongPass123!", // Содержит буквы верхнего/нижнего регистра, цифры, спецсимволы
		"Password123#",   // Достаточно типов символов
		"Abc123!@#",      // Минимальная длина 8, все типы
		"VeryLongPasswordWithNumbers123AndSymbols!@#$%^&*()", // Длинный пароль
	}

	for _, password := range validPasswords {
		err := ValidatePasswordStrength(password)
		assert.NoError(t, err, "Пароль '%s' должен быть признан сильным", password)
	}
}

// TestValidatePasswordStrengthTooShort проверяет валидацию слишком короткого пароля
func TestValidatePasswordStrengthTooShort(t *testing.T) {
	shortPasswords := []string{
		"123",     // Слишком короткий
		"Abc",     // Слишком короткий
		"P@ss",    // Слишком короткий
		"1234567", // Ровно 7 символов
	}

	for _, password := range shortPasswords {
		err := ValidatePasswordStrength(password)
		assert.Error(t, err, "Пароль '%s' должен быть признан слишком коротким", password)
		// Проверяем то, что ошибка содержит сообщение о длине
		assert.Contains(t, err.Error(), "at least 8 characters", "Сообщение об ошибке должно упоминать минимальную длину")
	}
}

// TestValidatePasswordStrengthMissingTypes проверяет валидацию пароля с недостаточным количеством типов символов
func TestValidatePasswordStrengthMissingTypes(t *testing.T) {
	weakPasswords := []string{
		"password123", // Только буквы нижнего регистра и цифры (2 типа)
		"PASSWORD123", // Только буквы верхнего регистра и цифры (2 типа)
		"password!",   // Только буквы нижнего регистра и спецсимволы (2 типа)
		"PASSWORD!",   // Только буквы верхнего регистра и спецсимволы (2 типа)
		"123456789!",  // Только цифры и спецсимволы (2 типа)
		"password",    // Только буквы нижнего регистра (1 тип)
		"PASSWORD",    // Только буквы верхнего регистра (1 тип)
		"123456789",   // Только цифры (1 тип)
		"!@#$%^&*()",  // Только спецсимволы (1 тип)
		"Pass123",     // Только буквы и цифры (3 типа, но длина 7)
	}

	for _, password := range weakPasswords {
		err := ValidatePasswordStrength(password)
		assert.Error(t, err, "Пароль '%s' должен быть признан слабым", password)
		// Проверяем, что ошибка содержит сообщение о типах символов
		if len(password) < 8 {
			assert.Contains(t, err.Error(), "at least 8 characters", "Сообщение об ошибке должно упоминать минимальную длину для коротких паролей")
		} else {
			assert.Contains(t, err.Error(), "at least 3 different character types", "Сообщение об ошибке должно упоминать минимальное количество типов символов для длинных слабых паролей")
		}
	}
}

// TestValidatePasswordStrengthEdgeCases проверяет граничные случаи валидации
func TestValidatePasswordStrengthEdgeCases(t *testing.T) {
	edgeCases := map[string]bool{
		"12345678": false, // Только цифры, 8 символов, 1 тип
		"abcdefgh": false, // Только буквы нижнего регистра, 8 символов, 1 тип
		"ABCDEFGH": false, // Только буквы верхнего регистра, 8 символов, 1 тип
		"!@#$%^&*": false, // Только спецсимволы, 8 символов, 1 тип
		"Abc123!@": true,  // Все типы, 8 символов
		"A1!":      false, // Все типы, но 3 символа (слишком коротко)
		"Abcdef12": true,  // Буквы верхнего/нижнего регистра и цифры, 8 символов, 3 типа
		"Abcdef!@": true,  // Буквы верхнего/нижнего регистра и спецсимволы, 8 символов, 3 типа
		"ABCDEF12": false, // Верхний регистр и цифры, 8 символов, 2 типа
		"ABCDEF!@": false, // Верхний регистр и спецсимволы, 8 символов, 2 типа
		"123456!@": false, // Цифры и спецсимволы, 8 символов, 2 типа
	}

	for password, shouldBeValid := range edgeCases {
		err := ValidatePasswordStrength(password)
		if shouldBeValid {
			assert.NoError(t, err, "Пароль '%s' должен быть валидным", password)
		} else {
			assert.Error(t, err, "Пароль '%s' должен быть невалидным", password)
		}
	}
}

// TestValidatePasswordStrengthUnicode проверяет валидацию паролей с Unicode символами
func TestValidatePasswordStrengthUnicode(t *testing.T) {
	// Проверяем, что Unicode символы правильно распознаются
	passwordWithUnicode := "Пароль123!" // Содержит буквы (Unicode), цифры, спецсимволы
	err := ValidatePasswordStrength(passwordWithUnicode)
	assert.NoError(t, err, "Пароль с Unicode символами должен быть валидным")

	// Проверяем, что кириллица также считается буквами
	hasUpper := false
	hasLower := false
	hasNumber := false
	hasSpecial := false

	for _, char := range passwordWithUnicode {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	assert.True(t, hasUpper || hasLower, "Пароль должен содержать буквы")
	assert.True(t, hasNumber, "Пароль должен содержать цифры")
	assert.True(t, hasSpecial, "Пароль должен содержать спецсимволы")
}
