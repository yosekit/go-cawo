package logging

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// LoggingMiddleware создает middleware для логирования HTTP запросов
func LoggingMiddleware(logger *Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Начало времени выполнения
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		// Пропускаем health checks и metrics endpoint
		if path == "/health" || path == "/ready" || path == "/metrics" {
			c.Next()
			return
		}

		// Обрабатываем запрос
		c.Next()

		// Логируем после завершения обработки
		latency := time.Since(start)
		statusCode := c.Writer.Status()

		logger.APIRequest(method, path, statusCode, latency)

		// Дополнительная информация для debug уровня
		if logger.IsDebugEnabled() {
			clientIP := c.ClientIP()
			userAgent := c.Request.UserAgent()
			contentLength := c.Writer.Size()

			logger.Debug("Request details",
				"client_ip", clientIP,
				"user_agent", userAgent,
				"content_length", contentLength,
			)
		}
	}
}

// RecoveryMiddleware создает middleware для восстановления после паники
func RecoveryMiddleware(logger *Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Логируем панику
				logger.Error("Panic recovered",
					"error", err,
					"path", c.Request.URL.Path,
					"method", c.Request.Method,
				)

				// Возвращаем 500 ошибку
				c.AbortWithStatusJSON(500, gin.H{
					"error": "Internal server error",
				})
			}
		}()

		c.Next()
	}
}

// RequestIDMiddleware добавляет уникальный ID к каждому запросу
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Генерируем или используем существующий X-Request-ID
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
			c.Request.Header.Set("X-Request-ID", requestID)
		}

		c.Set("request_id", requestID)
		c.Writer.Header().Set("X-Request-ID", requestID)

		c.Next()
	}
}

// generateRequestID генерирует уникальный ID для запроса
func generateRequestID() string {
	// В реальном приложении лучше использовать UUID
	// Для простоты используем временную метку
	return time.Now().Format("20060102150405") + "-" + fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
}

// AuthLoggingMiddleware логирует попытки аутентификации
func AuthLoggingMiddleware(logger *Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Логируем попытку аутентификации
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			logger.Debug("Authentication attempt",
				"method", c.Request.Method,
				"path", c.Request.URL.Path,
				"auth_type", "bearer",
			)
		}

		c.Next()

		// Логируем результат аутентификации
		statusCode := c.Writer.Status()
		if statusCode == 401 || statusCode == 403 {
			logger.Warn("Authentication failed",
				"status", statusCode,
				"path", c.Request.URL.Path,
				"client_ip", c.ClientIP(),
			)
		}
	}
}

// RateLimitLoggingMiddleware логирует ограничения скорости запросов
func RateLimitLoggingMiddleware(logger *Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Проверяем, не был ли запрос ограничен по скорости
		if c.Writer.Status() == 429 {
			logger.Warn("Rate limit exceeded",
				"path", c.Request.URL.Path,
				"method", c.Request.Method,
				"client_ip", c.ClientIP(),
			)
		}
	}
}

// DatabaseLoggingMiddleware логирует операции с базой данных
func DatabaseLoggingMiddleware(logger *Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Можно добавить счетчики запросов к БД
		dbQueryCount := 0
		c.Set("db_query_count", &dbQueryCount)

		c.Next()

		// После завершения запроса логируем статистику БД
		if logger.IsDebugEnabled() && dbQueryCount > 0 {
			logger.Debug("Database queries",
				"count", dbQueryCount,
				"path", c.Request.URL.Path,
			)
		}
	}
}

// JobContextMiddleware добавляет контекст задачи к логгеру
func JobContextMiddleware(logger *Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Извлекаем ID задачи из URL, если есть
		jobID := c.Param("id")
		if jobID != "" {
			// Создаем дочерний логгер с ID задачи
			jobLogger := logger.WithFields(map[string]interface{}{
				"job_id": jobID,
			})
			c.Set("job_logger", jobLogger)
		}

		c.Next()
	}
}

// AccessLogMiddleware логирует доступ к защищенным ресурсам
func AccessLogMiddleware(logger *Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := "anonymous"
		// В реальном приложении получаем пользователя из контекста
		if u, exists := c.Get("user"); exists {
			if username, ok := u.(string); ok {
				user = username
			}
		}

		// Логируем доступ к защищенным путям
		path := c.Request.URL.Path
		if isProtectedPath(path) {
			logger.Info("Protected resource accessed",
				"user", user,
				"path", path,
				"method", c.Request.Method,
				"client_ip", c.ClientIP(),
			)
		}

		c.Next()
	}
}

// isProtectedPath проверяет, является ли путь защищенным
func isProtectedPath(path string) bool {
	protectedPaths := []string{
		"/api/v1/jobs",
		"/api/v1/stats",
		"/api/v1/config",
	}

	for _, protected := range protectedPaths {
		if len(path) >= len(protected) && path[:len(protected)] == protected {
			return true
		}
	}

	return false
}
