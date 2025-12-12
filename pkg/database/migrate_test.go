package database

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

// TestMigrate тестирует функцию Migrate для различных сценариев
func TestMigrate(t *testing.T) {
	tests := []struct {
		name        string
		files       map[string]string          // файлы миграций
		setupFn     func(migrationsDir string) // Дополнительная настройка для теста
		mockFn      func(mock sqlmock.Sqlmock)
		expectError bool
	}{
		{
			name: "Успешное применение новых миграций",
			files: map[string]string{
				"001_test_migration.sql":    "CREATE TABLE test (id SERIAL PRIMARY KEY);",
				"002_another_migration.sql": "INSERT INTO test VALUES (1);",
			},
			mockFn: func(mock sqlmock.Sqlmock) {
				// Escape parentheses to make it a literal regex match
				createSQL := `CREATE TABLE IF NOT EXISTS schema_migrations \( version VARCHAR\(255\) PRIMARY KEY, applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP \)`
				selectSQL := `SELECT COUNT\(\*\) FROM schema_migrations WHERE version = \$1`
				insertSQL := `INSERT INTO schema_migrations \(version\) VALUES \(\$1\)`

				// Для 001 (isMigrationApplied: create + query=0, then apply)
				mock.ExpectExec(createSQL).WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectQuery(selectSQL).WithArgs("001_test_migration.sql").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectBegin()
				mock.ExpectExec(`CREATE TABLE test \(id SERIAL PRIMARY KEY\)`).WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectExec(insertSQL).WithArgs("001_test_migration.sql").WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()

				// Для 002 (isMigrationApplied: create + query=0, then apply)
				mock.ExpectExec(createSQL).WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectQuery(selectSQL).WithArgs("002_another_migration.sql").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectBegin()
				mock.ExpectExec(`INSERT INTO test VALUES \(1\)`).WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec(insertSQL).WithArgs("002_another_migration.sql").WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			},
			expectError: false,
		},
		{
			name: "Миграция уже применена - пропускаем",
			files: map[string]string{
				"001_test_migration.sql":    "CREATE TABLE test (id SERIAL PRIMARY KEY);",
				"002_another_migration.sql": "INSERT INTO test VALUES (1);",
			},
			mockFn: func(mock sqlmock.Sqlmock) {
				// Escape parentheses to make it a literal regex match
				createSQL := `CREATE TABLE IF NOT EXISTS schema_migrations \( version VARCHAR\(255\) PRIMARY KEY, applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP \)`
				selectSQL := `SELECT COUNT\(\*\) FROM schema_migrations WHERE version = \$1`
				insertSQL := `INSERT INTO schema_migrations \(version\) VALUES \(\$1\)`

				// Для 001 (isMigrationApplied: create + query=1, skip apply)
				mock.ExpectExec(createSQL).WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectQuery(selectSQL).WithArgs("001_test_migration.sql").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

				// Для 002 (isMigrationApplied: create + query=0, then apply)
				mock.ExpectExec(createSQL).WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectQuery(selectSQL).WithArgs("002_another_migration.sql").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectBegin()
				mock.ExpectExec(`INSERT INTO test VALUES \(1\)`).WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec(insertSQL).WithArgs("002_another_migration.sql").WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			},
			expectError: false,
		},
		{
			name:        "Пустая директория migrations - нет миграций",
			files:       map[string]string{},
			mockFn:      func(mock sqlmock.Sqlmock) {},
			expectError: false,
		},
		{
			name:  "Ошибка при чтении директории migrations",
			files: map[string]string{}, // Не создаем директорию
			mockFn: func(mock sqlmock.Sqlmock) {
				// Нет ожиданий, ошибка на уровне FS
			},
			expectError: true,
		},
		{
			name: "Ошибка при выполнении SQL в миграции",
			files: map[string]string{
				"001_test_migration.sql": "CREATE TABLE test (id SERIAL PRIMARY KEY);",
			},
			mockFn: func(mock sqlmock.Sqlmock) {
				// Escape parentheses to make it a literal regex match
				createSQL := `CREATE TABLE IF NOT EXISTS schema_migrations \( version VARCHAR\(255\) PRIMARY KEY, applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP \)`
				selectSQL := `SELECT COUNT\(\*\) FROM schema_migrations WHERE version = \$1`

				// isMigrationApplied: create + query=0
				mock.ExpectExec(createSQL).WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectQuery(selectSQL).WithArgs("001_test_migration.sql").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				// Then apply: Begin, Exec (fails with connection close, no rollback expected)
				mock.ExpectBegin()
				mock.ExpectExec(`CREATE TABLE test \(id SERIAL PRIMARY KEY\)`).WillReturnError(sql.ErrConnDone)
			},
			expectError: true,
		},
		{
			name: "Ошибка при коммите транзакции",
			files: map[string]string{
				"001_test_migration.sql": "CREATE TABLE test (id SERIAL PRIMARY KEY);",
			},
			mockFn: func(mock sqlmock.Sqlmock) {
				// Escape parentheses to make it a literal regex match
				createSQL := `CREATE TABLE IF NOT EXISTS schema_migrations \( version VARCHAR\(255\) PRIMARY KEY, applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP \)`
				selectSQL := `SELECT COUNT\(\*\) FROM schema_migrations WHERE version = \$1`
				insertSQL := `INSERT INTO schema_migrations \(version\) VALUES \(\$1\)`

				// isMigrationApplied: create + query=0
				mock.ExpectExec(createSQL).WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectQuery(selectSQL).WithArgs("001_test_migration.sql").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				// Then apply: Begin, Exec migration, Exec insert, Commit (fails with connection close)
				mock.ExpectBegin()
				mock.ExpectExec(`CREATE TABLE test \(id SERIAL PRIMARY KEY\)`).WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectExec(insertSQL).WithArgs("001_test_migration.sql").WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit().WillReturnError(sql.ErrConnDone)
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir := t.TempDir()
			migrationsDir := filepath.Join(tempDir, "migrations")

			createMigrationsDir := true
			if tt.name == "Ошибка при чтении директории migrations" {
				createMigrationsDir = false
			} else {
				err := os.Mkdir(migrationsDir, 0755)
				assert.NoError(t, err)
			}

			if createMigrationsDir {
				for filename, content := range tt.files {
					createTestMigration(t, migrationsDir, filename, content)
				}
			}

			if tt.setupFn != nil {
				tt.setupFn(migrationsDir)
			}

			originalWd, err := os.Getwd()
			assert.NoError(t, err)
			os.Chdir(tempDir)
			defer os.Chdir(originalWd)

			db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
			assert.NoError(t, err)
			t.Cleanup(func() { db.Close() })

			tt.mockFn(mock)

			err = Migrate(db)
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// TestSplitSQLQueries тестирует функцию splitSQLQueries
func TestSplitSQLQueries(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected interface{} // interface{} - для поддержки nil
	}{
		{
			name:     "Простой запрос с точкой с запятой",
			content:  "SELECT 1;",
			expected: []string{"SELECT 1"},
		},
		{
			name:     "Несколько запросов",
			content:  "CREATE TABLE test (id INT); INSERT INTO test VALUES (1);",
			expected: []string{"CREATE TABLE test (id INT)", "INSERT INTO test VALUES (1)"},
		},
		{
			name:     "Запросы с комментариями",
			content:  "-- Это комментарий\nSELECT 1;\n/* Многострочный\nкомментарий */ SELECT 2;",
			expected: []string{"SELECT 1", "SELECT 2"},
		},
		{
			name:     "Запросы со строками",
			content:  "INSERT INTO test VALUES ('hello; world'); SELECT * FROM test;",
			expected: []string{"INSERT INTO test VALUES ('hello; world')", "SELECT * FROM test"},
		},
		{
			name:     "Пустой контент",
			content:  "",
			expected: nil,
		},
		{
			name:     "Запрос без точки с запятой в конце",
			content:  "SELECT 1",
			expected: []string{"SELECT 1"},
		},
		{
			name:     "Только комментарии",
			content:  "-- Комментарий\n/* Комментарий */",
			expected: nil,
		},
		{
			name:     "Смешанные кавычки и комментарии",
			content:  `INSERT INTO test VALUES ('value'); -- комментарий`,
			expected: []string{`INSERT INTO test VALUES ('value')`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := splitSQLQueries(tt.content)
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

// TestExtractMigrationNumber тестирует извлечение номера миграции из имени файла
func TestExtractMigrationNumber(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		expected int
	}{
		{
			name:     "Корректный номер",
			filename: "001_test.sql",
			expected: 1,
		},
		{
			name:     "Двузначный номер",
			filename: "010_another.sql",
			expected: 10,
		},
		{
			name:     "Некорректный формат",
			filename: "invalid.sql",
			expected: -1,
		},
		{
			name:     "Без номера",
			filename: "test.sql",
			expected: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractMigrationNumber(tt.filename)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestIsMigrationApplied тестирует проверку, применена ли миграция (через mock)
func TestIsMigrationApplied(t *testing.T) {
	tests := []struct {
		name     string
		mockFn   func(mock sqlmock.Sqlmock)
		version  string
		expected bool
	}{
		{
			name: "Миграция применена",
			mockFn: func(mock sqlmock.Sqlmock) {
				// Escape parentheses to make it a literal regex match
				createSQL := `CREATE TABLE IF NOT EXISTS schema_migrations \( version VARCHAR\(255\) PRIMARY KEY, applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP \)`
				selectSQL := `SELECT COUNT\(\*\) FROM schema_migrations WHERE version = \$1`
				mock.ExpectExec(createSQL).WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectQuery(selectSQL).WithArgs("001_test.sql").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
			},
			version:  "001_test.sql",
			expected: true,
		},
		{
			name: "Миграция не применена",
			mockFn: func(mock sqlmock.Sqlmock) {
				// Escape parentheses to make it a literal regex match
				createSQL := `CREATE TABLE IF NOT EXISTS schema_migrations \( version VARCHAR\(255\) PRIMARY KEY, applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP \)`
				selectSQL := `SELECT COUNT\(\*\) FROM schema_migrations WHERE version = \$1`
				mock.ExpectExec(createSQL).WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectQuery(selectSQL).WithArgs("001_test.sql").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
			},
			version:  "001_test.sql",
			expected: false,
		},
		{
			name: "Ошибка при проверке",
			mockFn: func(mock sqlmock.Sqlmock) {
				// Escape parentheses to make it a literal regex match
				createSQL := `CREATE TABLE IF NOT EXISTS schema_migrations \( version VARCHAR\(255\) PRIMARY KEY, applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP \)`
				selectSQL := `SELECT COUNT\(\*\) FROM schema_migrations WHERE version = \$1`
				mock.ExpectExec(createSQL).WillReturnResult(sqlmock.NewResult(0, 0))
				mock.ExpectQuery(selectSQL).WithArgs("001_test.sql").WillReturnError(sql.ErrConnDone)
			},
			version:  "001_test.sql",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
			if err != nil {
				t.Fatalf("Не удалось создать mock: %v", err)
			}
			t.Cleanup(func() { db.Close() })

			tt.mockFn(mock)

			result := isMigrationApplied(db, tt.version)

			assert.Equal(t, tt.expected, result)
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// createTestMigration - вспомогательная функция для создания тестовых файлов миграций
func createTestMigration(t *testing.T, dir, filename, content string) {
	path := filepath.Join(dir, filename)
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Не удалось создать тестовую миграцию %s: %v", filename, err)
	}
}
