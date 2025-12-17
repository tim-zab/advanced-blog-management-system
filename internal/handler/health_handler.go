package handler

import (
	"net/http"
)

// HealthHandler обрабатывает запросы health check
type HealthHandler struct {
}

// NewHealthHandler создает новый HealthHandler
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Health возвращает статус здоровья приложения
// @Summary Health check
// @Description Get the health status of the application
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} map[string]string
// @Router /api/health [get]
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}
