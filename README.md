# advanced-blog-management-system

Данное приложение представляет собой API для ведения блога с поддержкой пользователей, постов и комментариев. Реализовано с использованием PostgreSQL, JWT-аутентификации, middleware (логирование, CORS, кеширование) и Docker-оркестрации.

## Быстрый старт

### 1. Установка зависимостей

Убедитесь, что у вас установлены:
- [Docker](https://docs.docker.com/get-docker/)
- [Docker Compose](https://docs.docker.com/compose/install/)

### 2. Запуск приложения
Используйте команды: 

- `git clone https://github.com/tim-zab/advanced-blog-management-system.git` 
- `cd advanced-blog-management-system` 
- `docker-compose up -d` 
- `go run cmd/api/main.go` или `go run -race ./cmd/api/main.go`

После запуска - API доступно по адресу: `http://localhost:8080`
swagger доступен на `http://localhost:8080/swagger/index.html` 
Документация в формате json - см. `http://localhost:8080/swagger/doc.json` 

## Конфигурация
Настройки задаются в файле .env . 
Для этого задайте свои параметры в прилагаемом .env_example и переименуйте его в .env .

## Доступные эндпоинты
```
- POST		/api/register					- Регистрация пользователя
- POST		/api/login						- Авторизация	
- GET		/api/health						- Проверка работоспособности API 
- GET		/api/posts						- Получить все посты (кешируется)
- GET		/api/posts/{id}					- Получить пост по ID	(кешируется)
- GET		/api/posts/{postId}/comments	- Получить комментарии к посту	(кешируется)
- POST		/api/posts						- Создать пост	
- PUT		/api/posts/{id}					- Обновить пост	
- DELETE	/api/posts/{id}					- Удалить пост	
- POST		/api/posts/{postId}/comments	- Добавить комментарий	
```

## Планировщик отложенных публикаций
Система поддерживает создание постов с отложенной публикацией. При создании поста можно указать время публикации в будущем - и пост будет автоматически опубликован в указанное время.

#### Как работает планировщик отложенных публикаций: 

1. При создании поста с указанием `publish_at` в будущем, пост сохраняется в статусе "draft".
2. Планировщик каждые 30 секунд проверяет посты со статусом "draft" и временем публикации <= текущего времени.
3. Найденные посты автоматически публикуются (статус меняется на "published", поле publish_at устанавливается в NULL).
4. Обработка постов происходит конкурентно с использованием worker pool (5 воркеров по умолчанию).
5. Все операции логируются - для отслеживания процесса.

#### Запрос на создание поста с отложенной публикацией 
#### (ниже см. Примеры всех запросов приложения с использованием curl): 
`curl -X POST http://localhost:8080/api/posts -H "Authorization: Bearer <ваш_токен>" -H "Content-Type: application/json" -d '{\"title\": \"Отложенный пост\",\"content\": \"Этот пост будет опубликован в указанное время\", \"publish_at\": \"2023-12-31T23:59:59Z\"}'`

#### Проверка статуса поста (должен быть "draft" до указанного времени): 
`curl http://localhost:8080/api/posts/<id_поста> -H "Authorization: Bearer <ваш_токен>"`

#### После автоматической публикации статус поста изменится на "published".

#### Настройки планировщика:
- Интервал проверки: 30 секунд (настраивается в коде)
- Количество воркеров: 5 (настраивается в коде)
- Планировщик корректно завершается при остановке сервиса (graceful shutdown) 

## Примеры всех запросов приложения с использованием curl 

#### 1. Регистрация пользователя
`curl -v -X POST http://localhost:8080/api/register -H "Content-Type: application/json" -d "{\"username\": \"testuser\", \"email\": \"test@example.com\", \"password\": \"password123\"}"`

Пример ответа (HTTP/1.1 201 Created):
`{"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJlbWFpbCI6InRlc3RAZXhhbXBsZS5jb20iLCJ1c2VybmFtZSI6InRlc3R1c2VyIiwiaXNzIjoiYmxvZy1hcGkiLCJzdWIiOiJ1c2VyIiwiZXhwIjoxNzY1NDM3MDg5LCJuYmYiOjE3NjUzNTA2ODksImlhdCI6MTc2NTM1MDY4OX0.GnwiGH4FcK9uTQtCJ6f5TBD9i3qXnxQ1B0bUI4uw8yk","expires_at":"2025-12-11T10:11:29.1543196+03:00","user":{"id":1,"username":"testuser","email":"test@example.com","created_at":"2025-12-10T10:11:29.1493162+03:00"}}`

#### 2. Авторизация пользователя (получение JWT)
`curl -v -X POST http://localhost:8080/api/login -H "Content-Type: application/json" -d "{ \"email\": \"test@example.com\", \"password\": \"password123\"}"`

Пример ответа (HTTP/1.1 200 OK):
`{"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJlbWFpbCI6InRlc3RAZXhhbXBsZS5jb20iLCJ1c2VybmFtZSI6InRlc3R1c2VyIiwiaXNzIjoiYmxvZy1hcGkiLCJzdWIiOiJ1c2VyIiwiZXhwIjoxNzY1NDM3Mjk2LCJuYmYiOjE3NjUzNTA4OTYsImlhdCI6MTc2NTM1MDg5Nn0.SqUjS-M27HBG6N5JSphy9yFmmQf6MDEg13-JeM8EbLc","expires_at":"2025-12-11T10:14:56.4065894+03:00","user":{"id":1,"username":"testuser","email":"test@example.com","created_at":"2025-12-10T10:11:29.149316Z"}}`

- Сохраните токен — он будет нужен для доступа к защищённым маршрутам.

#### 3. Создание поста
`curl -v -X POST http://localhost:8080/api/posts -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJlbWFpbCI6InRlc3RAZXhhbXBsZS5jb20iLCJ1c2VybmFtZSI6InRlc3R1c2VyIiwiaXNzIjoiYmxvZy1hcGkiLCJzdWIiOiJ1c2VyIiwiZXhwIjoxNzY1NDM3Mjk2LCJuYmYiOjE3NjUzNTA4OTYsImlhdCI6MTc2NTM1MDg5Nn0.SqUjS-M27HBG6N5JSphy9yFmmQf6MDEg13-JeM8EbLc" -H "Content-Type: application/json" -d "{\"title\": \"Тестовый пост\", \"content\": \"Тестовый пост в блоге\"}"`

Пример ответа (HTTP/1.1 201 Created):
`{"id":1,"title":"Тестовый пост","content":"Тестовый пост в блоге","author_id":1,"status":"published","created_at":"2025-12-10T10:17:23.9918739+03:00","updated_at":"2025-12-10T10:17:23.9918739+03:00"}`

#### 4. Создание поста с отложенной публикацией
`curl -v POST http://localhost:8080/api/posts -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJlbWFpbCI6InRlc3RAZXhhbXBsZS5jb20iLCJ1c2VybmFtZSI6InRlc3R1c2VyIiwiaXNzIjoiYmxvZy1hcGkiLCJzdWIiOiJ1c2VyIiwiZXhwIjoxNzY1NDM3Mjk2LCJuYmYiOjE3NjUzNTA4OTYsImlhdCI6MTc2NTM1MDg5Nn0.SqUjS-M27HBG6N5JSphy9yFmmQf6MDEg13-JeM8EbLc" -H "Content-Type: application/json" -d "{\"title\":\"Отложенный пост\", \"content\": \"Этот пост будет опубликован к 13:00\",\"publish_at\": \"2025-12-10T13:00:01Z\"}"`
 
Пример ответа (HTTP/1.1 201 Created):
`{"id":2,"title":"Отложенный пост","content":"Этот пост будет опубликован к 13:00","author_id":1,"status":"draft","publish_at":"2025-12-10T13:00:01Z","created_at":"2025-12-10T12:17:50.4713843+03:00","updated_at":"2025-12-10T12:17:50.4713843+03:00"}`

#### Проверка статуса поста (должен быть "draft" до указанного времени):
`curl -v http://localhost:8080/api/posts/2 -H "Authorization: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJlbWFpbCI6InRlc3RAZXhhbXBsZS5jb20iLCJ1c2VybmFtZSI6InRlc3R1c2VyIiwiaXNzIjoiYmxvZy1hcGkiLCJzdWIiOiJ1c2VyIiwiZXhwIjoxNzY1NDM3Mjk2LCJuYmYiOjE3NjUzNTA4OTYsImlhdCI6MTc2NTM1MDg5Nn0.SqUjS-M27HBG6N5JSphy9yFmmQf6MDEg13-JeM8EbLc"`

Пример ответа (HTTP/1.1 200 OK):
`{"id":2,"title":"Отложенный пост","content":"Этот пост будет опубликован к 13:00","author_id":1,"status":"draft","publish_at":"2025-12-10T13:00:01Z","created_at":"2025-12-10T12:17:50.471384Z","updated_at":"2025-12-10T12:17:50.471384Z"}`

#### 5. Получение всех постов
curl -v http://localhost:8080/api/posts

Ответ (HTTP/1.1 200 OK):
`{"posts":[{"id":1,"title":"Тестовый пост","content":"Тестовый пост в блоге","author_id":1,"status":"published","created_at":"2025-12-10T10:17:23.991874Z","updated_at":"2025-12-10T10:17:23.991874Z"}],"total":1,"limit":10,"offset":0}`

#### 6. Добавление комментария
`curl -v -X POST http://localhost:8080/api/posts/1/comments -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJlbWFpbCI6InRlc3RAZXhhbXBsZS5jb20iLCJ1c2VybmFtZSI6InRlc3R1c2VyIiwiaXNzIjoiYmxvZy1hcGkiLCJzdWIiOiJ1c2VyIiwiZXhwIjoxNzY1NDM3Mjk2LCJuYmYiOjE3NjUzNTA4OTYsImlhdCI6MTc2NTM1MDg5Nn0.SqUjS-M27HBG6N5JSphy9yFmmQf6MDEg13-JeM8EbLc" -H "Content-Type: application/json" -d "{\"content\": \"Новый пост!\"}"`

Пример ответа (HTTP/1.1 201 Created):
`{"id":1,"content":"Новый пост!","post_id":1,"author_id":1,"created_at":"2025-12-10T12:21:53.7135501+03:00","updated_at":"2025-12-10T12:21:53.7135501+03:00"}`

#### 7. Проверка работоспособности ("здоровья") приложения
`curl http://localhost:8080/api/health`

Ответ:
`{"status":"ok"}`

## Логирование
Каждый запрос логируется в формате:
```
20250405100000.123-456 | 172.18.0.1:54321 | POST /api/posts | 201 | 12.345ms
20250405100000.123-456 — уникальный request_id
IP клиента
Метод и путь
Код ответа
Время обработки
```

## Архитектура приложения 
В проекте использована следующая архитектура:
```
advanced-blog-management-system/
├── cmd/api/ # Точка входа приложения
│ └── main.go
├── docs/ swagger-документация 
├── internal/ # Внутренние пакеты приложения
│ ├── errors/
│ ├── apperrors/ # Ошибки приложения
│ ├── handler/ # HTTP хендлеры
│ ├── middleware/ # HTTP middleware
│ ├── model/ # Модели данных
│ ├── repository/ # Работа с БД
│ └──service/ # Бизнес-логика
├── migrations/ # SQL миграции
├── pkg/ # Переиспользуемые пакеты
│ ├── auth/ # JWT и пароли
│ └── database/ # Подключение к БД
├── Dockerfile # Dockerfile
├── docker-compose.yml # PostgreSQL
├── .env.example # Пример конфигурации
├── go.mod
└── README.md
```

## Docker
API: golang:1.24-alpine → компиляция → alpine:latest
База данных: postgres:15
Сеть: bridge с именем blog-network
Том: postgres_data для сохранения данных

## Миграции
1. Первая миграция (001_init_schema.sql) создаёт таблицы:
- users — пользователи, 
- posts — посты, 
- comments — комментарии. 
2. Вторая миграция (002_add_foreign_keys.sql) добавляет внешние ключи. 
3. Третья миграция (003_create_indexes.sql) создаёт индексы - для улучшения производительности. 

4. Миграции запускаются автоматически при старте приложения.

## Безопасность
- JWT-аутентификация с HS256
- CORS разрешён для всех источников (Access-Control-Allow-Origin: *)
- Лимит запросов: 100 одновременно
- Восстановление после паник (Recovery middleware)

## Мониторинг и отладка
- /api/health — проверка работоспособности
- request_id в логах и заголовках — отслеживание запросов

## Кеширование GET-запросов (5 минут по умолчанию)

## Тесты 

- Приложение покрыто тестами: 
1. cmd/api (cached):    18.8% of statements
2. internal/handler:    89.8% of statements
3. internal/middleware: 51.9% of statements
4. internal/model:      100.0% of statements       
5. internal/repository: 62.2% of statements
6. internal/service:    77.5% of statements
7. pkg/auth:            92.0% of statements
8. pkg/database:        92.4% of statements

- Для запуска тестов используйте команду: 
`go test ./...` или `go test -count=1 ./...`
- Для просмотра покрытия тестами:
`go test ./... -cover`

- Внимание: для запуска теста TestNewPostgresDB в init_test.go предполагается наличие реальной базы данных - testdb 
(или, как вариант, закомментировать фрагмент кода в init_test.go:
``` 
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
```
)

## Swagger 
В проект интегрирован swagger. 
Доступен на `http://localhost:8080/swagger/index.html` 
Документация в формате json - см. `http://localhost:8080/swagger/doc.json` 
