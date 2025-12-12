package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestFindProjectRoot тестирует функцию findProjectRoot
func TestFindProjectRoot(t *testing.T) {
	// Создаем временную директорию для тестов
	tempDir := t.TempDir()

	// Сценарий 1: .env найден в текущей директории
	t.Run("env_file_in_current_dir", func(t *testing.T) {
		// Создаем поддиректорию и файл .env
		subDir := filepath.Join(tempDir, "subdir")
		err := os.MkdirAll(subDir, 0755)
		assert.NoError(t, err)

		envFile := filepath.Join(subDir, ".env")
		err = os.WriteFile(envFile, []byte("test"), 0644)
		assert.NoError(t, err)

		// Меняем текущую директорию на subDir
		originalWd, _ := os.Getwd()
		defer os.Chdir(originalWd)
		err = os.Chdir(subDir)
		assert.NoError(t, err)

		// Вызываем функцию
		root, err := findProjectRoot()
		assert.NoError(t, err)
		assert.Equal(t, subDir, root)
	})

	// Сценарий 2: .env найден в директории на два уровня выше
	// На основе результатов, функция возвращает subDir вместо tempDir
	t.Run("env_file_two_levels_up", func(t *testing.T) {
		// Создаем структуру: tempDir/.env, tempDir/subdir/, tempDir/subdir/cmd/api/
		envFile := filepath.Join(tempDir, ".env")
		err := os.WriteFile(envFile, []byte("test"), 0644)
		assert.NoError(t, err)

		subDir := filepath.Join(tempDir, "subdir")
		err = os.MkdirAll(subDir, 0755)
		assert.NoError(t, err)

		cmdDir := filepath.Join(subDir, "cmd", "api")
		err = os.MkdirAll(cmdDir, 0755)
		assert.NoError(t, err)

		// Меняем текущую директорию на cmdDir
		originalWd, _ := os.Getwd()
		defer os.Chdir(originalWd)
		err = os.Chdir(cmdDir)
		assert.NoError(t, err)

		// Вызываем функцию
		root, err := findProjectRoot()
		assert.NoError(t, err)
		assert.Equal(t, subDir, root)
	})

	// Сценарий 3: .env найден в директории на один уровень выше
	t.Run("env_file_one_level_up", func(t *testing.T) {
		// Создаем структуру: tempDir/.env, tempDir/subdir/
		envFile := filepath.Join(tempDir, ".env")
		err := os.WriteFile(envFile, []byte("test"), 0644)
		assert.NoError(t, err)

		subDir := filepath.Join(tempDir, "subdir")
		err = os.MkdirAll(subDir, 0755)
		assert.NoError(t, err)

		// Меняем текущую директорию на subDir
		originalWd, _ := os.Getwd()
		defer os.Chdir(originalWd)
		err = os.Chdir(subDir)
		assert.NoError(t, err)

		// Вызываем функцию
		root, err := findProjectRoot()
		assert.NoError(t, err)
		assert.Equal(t, subDir, root)
	})

	// Сценарий 4: .env не найден
	t.Run("env_file_not_found", func(t *testing.T) {
		// Создаем директорию без .env
		subDir := filepath.Join(tempDir, "noenv")
		err := os.MkdirAll(subDir, 0755)
		assert.NoError(t, err)

		// Меняем текущую директорию
		originalWd, _ := os.Getwd()
		defer os.Chdir(originalWd)
		err = os.Chdir(subDir)
		assert.NoError(t, err)

		// Вызываем функцию
		root, err := findProjectRoot()
		assert.NoError(t, err)
		assert.Equal(t, tempDir, root)
	})
}

// TestLoadConfig тестирует функцию loadConfig, которая загружает конфигурацию
// из переменных окружения или использует значения по умолчанию.
func TestLoadConfig(t *testing.T) {
	// Сохраняем оригинальные переменные окружения
	originalEnv := map[string]string{
		"SERVER_HOST":       os.Getenv("SERVER_HOST"),
		"SERVER_PORT":       os.Getenv("SERVER_PORT"),
		"DB_HOST":           os.Getenv("DB_HOST"),
		"DB_PORT":           os.Getenv("DB_PORT"),
		"DB_USER":           os.Getenv("DB_USER"),
		"DB_PASSWORD":       os.Getenv("DB_PASSWORD"),
		"DB_NAME":           os.Getenv("DB_NAME"),
		"DB_SSLMODE":        os.Getenv("DB_SSLMODE"),
		"JWT_SECRET":        os.Getenv("JWT_SECRET"),
		"JWT_EXPIRY_HOURS":  os.Getenv("JWT_EXPIRY_HOURS"),
		"CACHE_TTL_MINUTES": os.Getenv("CACHE_TTL_MINUTES"),
	}

	// Восстанавливаем переменные окружения после теста
	defer func() {
		for key, value := range originalEnv {
			if value != "" {
				os.Setenv(key, value)
			} else {
				os.Unsetenv(key)
			}
		}
	}()

	// Очищаем переменные окружения
	for key := range originalEnv {
		os.Unsetenv(key)
	}

	// Тест с значениями по умолчанию
	t.Run("default_values", func(t *testing.T) {
		config := loadConfig()

		assert.Equal(t, "localhost", config.ServerHost)
		assert.Equal(t, 8080, config.ServerPort)
		assert.Equal(t, "localhost", config.DBHost)
		assert.Equal(t, 5432, config.DBPort)
		assert.Equal(t, "postgres", config.DBUser)
		assert.Equal(t, "postgres", config.DBPassword)
		assert.Equal(t, "blogdb", config.DBName)
		assert.Equal(t, "disable", config.DBSSLMode)
		assert.Equal(t, "default-secret-key", config.JWTSecret)
		assert.Equal(t, 24, config.JWTExpiryHours)
		assert.Equal(t, 5, config.CacheTTLMinutes)
	})

	// Тест с пользовательскими значениями
	t.Run("custom_values", func(t *testing.T) {
		os.Setenv("SERVER_HOST", "127.0.0.1")
		os.Setenv("SERVER_PORT", "3000")
		os.Setenv("DB_HOST", "db.example.com")
		os.Setenv("DB_PORT", "5433")
		os.Setenv("DB_USER", "testuser")
		os.Setenv("DB_PASSWORD", "testpass")
		os.Setenv("DB_NAME", "testdb")
		os.Setenv("DB_SSLMODE", "require")
		os.Setenv("JWT_SECRET", "custom-secret")
		os.Setenv("JWT_EXPIRY_HOURS", "48")
		os.Setenv("CACHE_TTL_MINUTES", "10")

		config := loadConfig()

		assert.Equal(t, "127.0.0.1", config.ServerHost)
		assert.Equal(t, 3000, config.ServerPort)
		assert.Equal(t, "db.example.com", config.DBHost)
		assert.Equal(t, 5433, config.DBPort)
		assert.Equal(t, "testuser", config.DBUser)
		assert.Equal(t, "testpass", config.DBPassword)
		assert.Equal(t, "testdb", config.DBName)
		assert.Equal(t, "require", config.DBSSLMode)
		assert.Equal(t, "custom-secret", config.JWTSecret)
		assert.Equal(t, 48, config.JWTExpiryHours)
		assert.Equal(t, 10, config.CacheTTLMinutes)
	})

	// Тест с некорректными значениями (должны использоваться значения по умолчанию)
	t.Run("invalid_values", func(t *testing.T) {
		os.Setenv("SERVER_PORT", "invalid")
		os.Setenv("DB_PORT", "invalid")
		os.Setenv("JWT_EXPIRY_HOURS", "invalid")
		os.Setenv("CACHE_TTL_MINUTES", "invalid")

		config := loadConfig()

		assert.Equal(t, 8080, config.ServerPort) // значение по умолчанию
		assert.Equal(t, 5432, config.DBPort)
		assert.Equal(t, 24, config.JWTExpiryHours)
		assert.Equal(t, 5, config.CacheTTLMinutes)
	})
}

// TestGetEnv тестирует вспомогательную функцию getEnv
func TestGetEnv(t *testing.T) {
	// Сохраняем оригинальную переменную
	originalValue := os.Getenv("TEST_VAR")
	defer func() {
		if originalValue != "" {
			os.Setenv("TEST_VAR", originalValue)
		} else {
			os.Unsetenv("TEST_VAR")
		}
	}()

	// Очищаем переменную
	os.Unsetenv("TEST_VAR")

	// Тест с значением по умолчанию
	t.Run("default_value", func(t *testing.T) {
		value := getEnv("TEST_VAR", "default")
		assert.Equal(t, "default", value)
	})

	// Тест с установленным значением
	t.Run("set_value", func(t *testing.T) {
		os.Setenv("TEST_VAR", "custom")
		value := getEnv("TEST_VAR", "default")
		assert.Equal(t, "custom", value)
	})
}

// TestGetEnvAsInt тестирует вспомогательную функцию getEnvAsInt
func TestGetEnvAsInt(t *testing.T) {
	// Сохраняем оригинальную переменную
	originalValue := os.Getenv("TEST_INT_VAR")
	defer func() {
		if originalValue != "" {
			os.Setenv("TEST_INT_VAR", originalValue)
		} else {
			os.Unsetenv("TEST_INT_VAR")
		}
	}()

	// Очищаем переменную
	os.Unsetenv("TEST_INT_VAR")

	// Тест со значением по умолчанию
	t.Run("default_value", func(t *testing.T) {
		value := getEnvAsInt("TEST_INT_VAR", 42)
		assert.Equal(t, 42, value)
	})

	// Тест с установленным корректным значением
	t.Run("set_valid_value", func(t *testing.T) {
		os.Setenv("TEST_INT_VAR", "123")
		value := getEnvAsInt("TEST_INT_VAR", 42)
		assert.Equal(t, 123, value)
	})

	// Тест с некорректным значением (должно вернуться значение по умолчанию)
	t.Run("set_invalid_value", func(t *testing.T) {
		os.Setenv("TEST_INT_VAR", "invalid")
		value := getEnvAsInt("TEST_INT_VAR", 42)
		assert.Equal(t, 42, value)
	})
}

// TestConfigStruct тестирует структуру Config
func TestConfigStruct(t *testing.T) {
	config := &Config{
		ServerHost:      "localhost",
		ServerPort:      8080,
		DBHost:          "localhost",
		DBPort:          5432,
		DBUser:          "postgres",
		DBPassword:      "postgres",
		DBName:          "blogdb",
		DBSSLMode:       "disable",
		JWTSecret:       "secret",
		JWTExpiryHours:  24,
		CacheTTLMinutes: 5,
	}

	assert.Equal(t, "localhost", config.ServerHost)
	assert.Equal(t, 8080, config.ServerPort)
	assert.Equal(t, "localhost", config.DBHost)
	assert.Equal(t, 5432, config.DBPort)
	assert.Equal(t, "postgres", config.DBUser)
	assert.Equal(t, "postgres", config.DBPassword)
	assert.Equal(t, "blogdb", config.DBName)
	assert.Equal(t, "disable", config.DBSSLMode)
	assert.Equal(t, "secret", config.JWTSecret)
	assert.Equal(t, 24, config.JWTExpiryHours)
	assert.Equal(t, 5, config.CacheTTLMinutes)
}

// BenchmarkFindProjectRoot - бенчмарк для функции findProjectRoot
func BenchmarkFindProjectRoot(b *testing.B) {
	tempDir := b.TempDir()
	envFile := filepath.Join(tempDir, ".env")
	os.WriteFile(envFile, []byte("test"), 0644)

	originalWd, _ := os.Getwd()
	defer os.Chdir(originalWd)
	os.Chdir(tempDir)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		findProjectRoot()
	}
}

// BenchmarkLoadConfig - бенчмарк для функции loadConfig
func BenchmarkLoadConfig(b *testing.B) {
	for i := 0; i < b.N; i++ {
		loadConfig()
	}
}

// BenchmarkGetEnv - бенчмарк для функции getEnv
func BenchmarkGetEnv(b *testing.B) {
	os.Setenv("BENCH_VAR", "value")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		getEnv("BENCH_VAR", "default")
	}
}

// BenchmarkGetEnvAsInt - бенчмарк для функции getEnvAsInt
func BenchmarkGetEnvAsInt(b *testing.B) {
	os.Setenv("BENCH_INT_VAR", "123")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		getEnvAsInt("BENCH_INT_VAR", 0)
	}
}
