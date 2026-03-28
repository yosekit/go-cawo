package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
)

// HealthStatus представляет статус здоровья системы
type HealthStatus struct {
	Status     string            `json:"status"` // healthy, degraded, unhealthy
	Version    string            `json:"version"`
	Uptime     int64             `json:"uptime_seconds"`
	Timestamp  string            `json:"timestamp"`
	Components map[string]string `json:"components"`
}

// HealthHandler обрабатывает health checks
type HealthHandler struct {
	db         *sql.DB
	startTime  time.Time
	version    string
	components map[string]func() string
}

// NewHealthHandler создает новый health handler
func NewHealthHandler(db *sql.DB, version string) *HealthHandler {
	h := &HealthHandler{
		db:        db,
		startTime: time.Now(),
		version:   version,
		components: map[string]func() string{
			"database":   func() string { return "ok" }, // Заглушка
			"carbon_api": func() string { return "ok" },
			"docker":     func() string { return "ok" },
			"storage":    func() string { return "ok" },
			"scheduler":  func() string { return "ok" },
			"executor":   func() string { return "ok" },
		},
	}

	// Если есть база данных, добавляем проверку
	if db != nil {
		h.components["database"] = h.checkDatabase
	}

	return h
}

// RegisterRoutes регистрирует health endpoints
func (h *HealthHandler) RegisterRoutes(router *gin.Engine) {
	router.GET("/health", h.HealthCheck)
	router.GET("/ready", h.ReadinessCheck)
	router.GET("/api/v1/status", h.DetailedStatus)
}

// HealthCheck проверяет liveness системы
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	status := "healthy"
	components := make(map[string]string)

	// Проверяем только критические компоненты
	criticalComponents := []string{"database", "storage"}

	for _, name := range criticalComponents {
		if check, exists := h.components[name]; exists {
			componentStatus := check()
			components[name] = componentStatus
			if componentStatus != "ok" {
				status = "unhealthy"
			}
		}
	}

	c.JSON(http.StatusOK, HealthStatus{
		Status:     status,
		Version:    h.version,
		Uptime:     int64(time.Since(h.startTime).Seconds()),
		Timestamp:  time.Now().Format(time.RFC3339),
		Components: components,
	})
}

// ReadinessCheck проверяет readiness системы
func (h *HealthHandler) ReadinessCheck(c *gin.Context) {
	status := "healthy"
	components := make(map[string]string)

	// Проверяем все компоненты
	for name, check := range h.components {
		componentStatus := check()
		components[name] = componentStatus
		if componentStatus != "ok" {
			status = "degraded"
		}
	}

	c.JSON(http.StatusOK, HealthStatus{
		Status:     status,
		Version:    h.version,
		Uptime:     int64(time.Since(h.startTime).Seconds()),
		Timestamp:  time.Now().Format(time.RFC3339),
		Components: components,
	})
}

// DetailedStatus возвращает детальный статус системы
func (h *HealthHandler) DetailedStatus(c *gin.Context) {
	status := "healthy"
	components := make(map[string]string)

	// Проверяем все компоненты с детальной информацией
	for name, check := range h.components {
		componentStatus := check()
		components[name] = componentStatus
		if componentStatus != "ok" {
			status = "degraded"
		}
	}

	// Дополнительная информация
	info := map[string]interface{}{
		"status":      status,
		"version":     h.version,
		"uptime":      int64(time.Since(h.startTime).Seconds()),
		"timestamp":   time.Now().Format(time.RFC3339),
		"components":  components,
		"system_info": h.getSystemInfo(),
	}

	c.JSON(http.StatusOK, info)
}

// checkDatabase проверяет доступность базы данных
func (h *HealthHandler) checkDatabase() string {
	if h.db == nil {
		return "not_configured"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := h.db.PingContext(ctx); err != nil {
		return fmt.Sprintf("error: %v", err)
	}

	return "ok"
}

// getSystemInfo возвращает системную информацию
func (h *HealthHandler) getSystemInfo() map[string]interface{} {
	// В реальном приложении можно собирать больше информации
	return map[string]interface{}{
		"go_version":    runtime.Version(),
		"num_cpu":       runtime.NumCPU(),
		"num_goroutine": runtime.NumGoroutine(),
		"memory_stats":  h.getMemoryStats(),
	}
}

// getMemoryStats возвращает статистику по памяти
func (h *HealthHandler) getMemoryStats() map[string]interface{} {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return map[string]interface{}{
		"alloc":         m.Alloc,
		"total_alloc":   m.TotalAlloc,
		"sys":           m.Sys,
		"num_gc":        m.NumGC,
		"heap_alloc":    m.HeapAlloc,
		"heap_sys":      m.HeapSys,
		"heap_idle":     m.HeapIdle,
		"heap_in_use":   m.HeapInuse,
		"heap_released": m.HeapReleased,
		"heap_objects":  m.HeapObjects,
	}
}

// AddComponent добавляет компонент для проверки
func (h *HealthHandler) AddComponent(name string, check func() string) {
	h.components[name] = check
}

// RemoveComponent удаляет компонент из проверки
func (h *HealthHandler) RemoveComponent(name string) {
	delete(h.components, name)
}

// SetVersion устанавливает версию приложения
func (h *HealthHandler) SetVersion(version string) {
	h.version = version
}

// MockHealthHandler создает mock health handler для тестов
func MockHealthHandler() *HealthHandler {
	return &HealthHandler{
		startTime: time.Now(),
		version:   "1.0.0",
		components: map[string]func() string{
			"database":   func() string { return "ok" },
			"carbon_api": func() string { return "ok" },
			"docker":     func() string { return "ok" },
			"storage":    func() string { return "ok" },
		},
	}
}

// HealthMiddleware создает middleware для health checks
func HealthMiddleware(handler *HealthHandler) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Пропускаем health checks
		if c.Request.URL.Path == "/health" || c.Request.URL.Path == "/ready" {
			c.Next()
			return
		}

		// Проверяем readiness перед обработкой запроса
		if !handler.isReady() {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "Service is not ready",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// isReady проверяет, готов ли сервис к обработке запросов
func (h *HealthHandler) isReady() bool {
	// Проверяем только критические компоненты
	criticalComponents := []string{"database", "storage"}

	for _, name := range criticalComponents {
		if check, exists := h.components[name]; exists {
			if check() != "ok" {
				return false
			}
		}
	}

	return true
}

// PeriodicHealthCheck выполняет периодическую проверку здоровья
func (h *HealthHandler) PeriodicHealthCheck(interval time.Duration) *time.Ticker {
	ticker := time.NewTicker(interval)

	go func() {
		for range ticker.C {
			h.performHealthCheck()
		}
	}()

	return ticker
}

// performHealthCheck выполняет проверку здоровья и логирует результаты
func (h *HealthHandler) performHealthCheck() {
	components := make(map[string]string)
	status := "healthy"

	for name, check := range h.components {
		componentStatus := check()
		components[name] = componentStatus
		if componentStatus != "ok" {
			status = "degraded"
		}
	}

	// Логируем результаты проверки
	// В реальном приложении можно отправлять в систему мониторинга
	if status != "healthy" {
		fmt.Printf("Health check failed: %v\n", components)
	}
}
