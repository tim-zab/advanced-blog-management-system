package main

import (
	"advanced-blog-management-system/internal/handler"
	"advanced-blog-management-system/internal/middleware"
	"advanced-blog-management-system/internal/repository"
	"advanced-blog-management-system/internal/service"
	"advanced-blog-management-system/pkg/auth"
	"advanced-blog-management-system/pkg/database"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	_ "advanced-blog-management-system/docs" // для Swagger-документации

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Advanced Blog Management System API
// @version 1.0
// @description API для управления блогом: пользователи, посты, комментарии.
// @contact.name Support
// @contact.email support@example.com
// @license.name MIT
// @host localhost:8080
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// Определение корня проекта и смена рабочей директории
	projectRoot, err := findProjectRoot()
	if err != nil {
		log.Fatalf("Failed to find project root: %v", err)
	}
	log.Printf("Project root detected: %s", projectRoot)

	if err := os.Chdir(projectRoot); err != nil {
		log.Fatalf("Failed to change working directory: %v", err)
	}

	// Загрузка .env файла
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found in project root")
	}

	cfg := loadConfig()

	db, err := database.NewPostgresDB(database.Config{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		DBName:   cfg.DBName,
		SSLMode:  cfg.DBSSLMode,
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close(db)

	log.Println("Running database migrations...")
	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	log.Println("Database migrations completed successfully")

	jwtManager := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiryHours)

	// Инициализация слоёв
	userRepo := repository.NewUserRepo(db)
	postRepo := repository.NewPostRepo(db)
	commentRepo := repository.NewCommentRepo(db)

	userService := service.NewUserService(userRepo, jwtManager)
	postService := service.NewPostService(postRepo, userRepo)
	commentService := service.NewCommentService(commentRepo)

	// Инициализация планировщика
	log.Printf("Initializing scheduler with %d workers, polling every %v", 5, 30*time.Second)
	schedulerService := service.NewSchedulerService(
		postRepo,
		5,              // worker count
		30*time.Second, // poll interval
	)

	// Контекст для graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Запуск планировщика
	log.Println("Starting scheduler...")
	schedulerService.Start(ctx)

	authHandler := handler.NewAuthHandler(userService)
	postHandler := handler.NewPostHandler(postService)
	commentHandler := handler.NewCommentHandler(commentService)

	// Middleware
	loggingMiddleware := middleware.NewLoggingMiddleware(log.New(os.Stdout, "", log.LstdFlags))
	authMiddleware := middleware.NewAuthMiddleware(jwtManager)
	cacheMiddleware := middleware.NewCacheMiddleware(time.Duration(cfg.CacheTTLMinutes) * time.Minute)

	// Основной роутер
	router := chi.NewRouter()

	// Порядок middleware: Recovery -> RequestID -> Logger
	router.Use(loggingMiddleware.Recovery)  // Перехватывает паники
	router.Use(loggingMiddleware.RequestID) // Добавляет request_id в контекст
	router.Use(loggingMiddleware.Logger)    // Безопасно читает request_id
	router.Use(loggingMiddleware.CORS)
	router.Use(middleware.Throttle(100)) // Ограничение на 100 одновременных запросов

	// Публичные эндпоинты
	router.Post("/api/register", authHandler.Register)
	router.Post("/api/login", authHandler.Login)
	router.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	apiRouter := chi.NewRouter()

	// Публичные GET-маршруты с кешированием
	apiRouter.Group(func(r chi.Router) {
		r.Use(cacheMiddleware.CacheResponse)
		r.Get("/posts", postHandler.GetAll)
		r.Get("/posts/{id}", postHandler.GetByID)
		r.Get("/posts/{postId}/comments", commentHandler.GetByPost)
	})

	// Защищённые маршруты
	apiRouter.Group(func(r chi.Router) {
		r.Use(middleware.ToMiddleware(authMiddleware.RequireAuth))
		r.Post("/posts", postHandler.Create)
		r.Put("/posts/{id}", postHandler.Update)
		r.Delete("/posts/{id}", postHandler.Delete)
		r.Post("/posts/{postId}/comments", commentHandler.Create)
	})

	// Монтируем API
	router.Mount("/api", apiRouter)

	// Добавляем маршрут для Swagger UI
	router.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"),
	))

	// Настройка graceful shutdown
	server := &http.Server{
		Addr:    cfg.ServerHost + ":" + strconv.Itoa(cfg.ServerPort),
		Handler: router,
	}

	// Запуск сервера в горутине
	go func() {
		log.Printf("Server starting on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Ожидание сигналов для graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Остановка планировщика
	log.Println("Stopping scheduler...")
	schedulerService.Stop()

	// Graceful shutdown сервера
	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelShutdown()

	if err := server.Shutdown(ctxShutdown); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

// findProjectRoot определяет корень проекта, проверяя наличие .env файла
func findProjectRoot() (string, error) {
	// Получаем текущую рабочую директорию
	currentDir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	// Проверяем текущую директорию
	if _, err := os.Stat(filepath.Join(currentDir, ".env")); err == nil {
		return currentDir, nil
	}

	// Проверяем директорию на два уровня выше (т.к. в структуре проекта этот файл: корень/cmd/api/)
	twoLevelsUp := filepath.Join(currentDir, "..", "..")
	if _, err := os.Stat(filepath.Join(twoLevelsUp, ".env")); err == nil {
		return filepath.Clean(twoLevelsUp), nil
	}

	// Проверяем директорию на один уровень выше
	oneLevelUp := filepath.Join(currentDir, "..")
	if _, err := os.Stat(filepath.Join(oneLevelUp, ".env")); err == nil {
		return filepath.Clean(oneLevelUp), nil
	}

	return "", os.ErrNotExist
}

// Config — конфигурация приложения
type Config struct {
	ServerHost      string
	ServerPort      int
	DBHost          string
	DBPort          int
	DBUser          string
	DBPassword      string
	DBName          string
	DBSSLMode       string
	JWTSecret       string
	JWTExpiryHours  int
	CacheTTLMinutes int
}

// loadConfig — загружает конфиг из .env или использует значения по умолчанию
func loadConfig() *Config {
	return &Config{
		ServerHost:      getEnv("SERVER_HOST", "localhost"),
		ServerPort:      getEnvAsInt("SERVER_PORT", 8080),
		DBHost:          getEnv("DB_HOST", "localhost"),
		DBPort:          getEnvAsInt("DB_PORT", 5432),
		DBUser:          getEnv("DB_USER", "postgres"),
		DBPassword:      getEnv("DB_PASSWORD", "postgres"),
		DBName:          getEnv("DB_NAME", "blogdb"),
		DBSSLMode:       getEnv("DB_SSLMODE", "disable"),
		JWTSecret:       getEnv("JWT_SECRET", "default-secret-key"),
		JWTExpiryHours:  getEnvAsInt("JWT_EXPIRY_HOURS", 24),
		CacheTTLMinutes: getEnvAsInt("CACHE_TTL_MINUTES", 5),
	}
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return defaultValue
}
