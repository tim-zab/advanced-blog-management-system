package database

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

// TestNewPostgresDB тестирует функцию NewPostgresDB
// !!! Внимание: этот тест предполагает наличие реальной базы данных - testdb.
// Если ее нет, то можно просто закомментить этот метод.
func TestNewPostgresDB(t *testing.T) {
	cfg := Config{
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Password: "postgres",
		DBName:   "testdb",
		SSLMode:  "disable",
	}

	db, err := NewPostgresDB(cfg)
	assert.NoError(t, err)
	assert.NotNil(t, db)
	if db != nil {
		db.Close()
	}
}

// TestGetDSN тестирует функцию GetDSN
// Функция GetDSN формирует строку подключения (DSN) к PostgreSQL на основе конфигурации.
// Тесты проверяют корректность формирования DSN для различных конфигураций
func TestGetDSN(t *testing.T) {
	// Определяем тестовые случаи
	tests := []struct {
		name     string // Название тестового случая
		cfg      Config // Конфигурация для теста
		expected string // Ожидаемая строка DSN
	}{
		{
			name: "Стандартная конфигурация",
			cfg: Config{
				Host:     "localhost",
				Port:     5432,
				User:     "postgres",
				Password: "postgres",
				DBName:   "testdb",
				SSLMode:  "disable",
			},
			expected: "host=localhost port=5432 user=postgres password=postgres dbname=testdb sslmode=disable",
		},
		{
			name: "Конфигурация с SSL",
			cfg: Config{
				Host:     "remotehost",
				Port:     5433,
				User:     "user",
				Password: "pass",
				DBName:   "mydb",
				SSLMode:  "require",
			},
			expected: "host=remotehost port=5433 user=user password=pass dbname=mydb sslmode=require",
		},
		{
			name: "Конфигурация с пустыми полями",
			cfg: Config{
				Host:     "",
				Port:     0,
				User:     "",
				Password: "",
				DBName:   "",
				SSLMode:  "",
			},
			expected: "host= port=0 user= password= dbname= sslmode=",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Вызываем тестируемую функцию
			result := GetDSN(tt.cfg)

			// Проверяем результат
			assert.Equal(t, tt.expected, result, "Строка DSN не соответствует ожидаемой")
		})
	}
}

// TestClose тестирует функцию Close
// Функция Close закрывает соединение с БД.
// Тесты проверяют, что функция корректно закрывает соединение с БД без ошибок
func TestClose(t *testing.T) {
	// Определяем тестовые случаи
	tests := []struct {
		name        string                     // Название тестового случая
		setupMock   func(mock sqlmock.Sqlmock) // Функция для настройки мока
		expectPanic bool                       // Ожидается ли паника
	}{
		{
			name: "Успешное закрытие соединения",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Мокаем успешное закрытие
				mock.ExpectClose()
			},
			expectPanic: false,
		},
		{
			name: "Закрытие nil соединения",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Ничего не мокаем, просто передаем nil
			},
			expectPanic: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var db *sql.DB
			var mock sqlmock.Sqlmock

			if tt.setupMock != nil {
				var err error
				db, mock, err = sqlmock.New()
				if err != nil {
					t.Fatalf("Не удалось создать мок базы данных: %v", err)
				}
				tt.setupMock(mock)
			}

			// Вызываем тестируемую функцию
			if tt.expectPanic {
				assert.Panics(t, func() {
					Close(db)
				}, "Ожидалась паника, но её не было")
			} else {
				assert.NotPanics(t, func() {
					Close(db)
				}, "Не ожидалось паники, но она произошла")
			}

			// Проверяем ожидания мока, если он был создан
			if mock != nil {
				assert.NoError(t, mock.ExpectationsWereMet(), "Не все ожидания мока были выполнены")
			}
		})
	}
}

// TestTestConnection тестирует функцию TestConnection
// Функция TestConnection выполняет тестовый запрос к БД - для проверки соединения.
func TestTestConnection(t *testing.T) {
	// Определяем тестовые случаи
	tests := []struct {
		name        string                     // Название тестового случая
		setupMock   func(mock sqlmock.Sqlmock) // Функция для настройки мока
		expectError bool                       // Ожидается ли ошибка
	}{
		{
			name: "Успешное выполнение тестового запроса",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Мокаем успешный запрос SELECT 1
				rows := sqlmock.NewRows([]string{"result"}).AddRow(1)
				mock.ExpectQuery("SELECT 1").WillReturnRows(rows)
			},
			expectError: false,
		},
		{
			name: "Ошибка при выполнении тестового запроса",
			setupMock: func(mock sqlmock.Sqlmock) {
				// Мокаем ошибку при запросе
				mock.ExpectQuery("SELECT 1").WillReturnError(sql.ErrConnDone)
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Настраиваем мок базы данных
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("Не удалось создать мок базы данных: %v", err)
			}
			defer db.Close()

			// Выполняем функцию настройки мока
			if tt.setupMock != nil {
				tt.setupMock(mock)
			}

			// Вызываем тестируемую функцию
			err = TestConnection(db)

			// Проверяем ожидания
			if tt.expectError {
				assert.Error(t, err, "Ожидалась ошибка, но её не было")
			} else {
				assert.NoError(t, err, "Не ожидалось ошибки, но она произошла")
			}

			// Проверяем, что все ожидания мока выполнены
			assert.NoError(t, mock.ExpectationsWereMet(), "Не все ожидания мока были выполнены")
		})
	}
}
