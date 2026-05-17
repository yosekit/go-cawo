package api

import (
	"crypto/subtle"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		duration := time.Since(start)
		status := c.Writer.Status()

		log.Printf("[%s] %s %s - %d (%v)", method, path, c.ClientIP(), status, duration)
	}
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// DemoAPIKeyMiddleware ограничивает доступ к /api и к пути Prometheus; лендинг /, панель /dashboard и /health остаются без ключа.
func DemoAPIKeyMiddleware(expectedKey, metricsPath string) gin.HandlerFunc {
	exp := strings.TrimSpace(expectedKey)
	mp := strings.TrimSpace(metricsPath)
	if mp == "" {
		mp = "/metrics"
	}
	if !strings.HasPrefix(mp, "/") {
		mp = "/" + mp
	}
	return func(c *gin.Context) {
		if exp == "" {
			c.Next()
			return
		}
		if c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}
		path := c.Request.URL.Path
		docsPublic := path == "/api/v1/docs" && c.Request.Method == http.MethodGet
		needsAuth := (strings.HasPrefix(path, "/api/") && !docsPublic) || path == mp
		if !needsAuth {
			c.Next()
			return
		}
		hdr := strings.TrimSpace(c.GetHeader("X-Cawo-Demo-Key"))
		if hdr == "" {
			if a := strings.TrimSpace(c.GetHeader("Authorization")); strings.HasPrefix(strings.ToLower(a), "bearer ") {
				hdr = strings.TrimSpace(a[7:])
			}
		}
		if len(hdr) == len(exp) && subtle.ConstantTimeCompare([]byte(hdr), []byte(exp)) == 1 {
			c.Next()
			return
		}
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error:   "unauthorized",
			Message: "нужен заголовок X-Cawo-Demo-Key или Authorization: Bearer (см. CAWO_DEMO_API_KEY)",
		})
		c.Abort()
	}
}

func ErrorHandlerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			log.Printf("Error: %v", err)
		}
	}
}
