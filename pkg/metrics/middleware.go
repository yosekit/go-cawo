package metrics

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// GinMetricsMiddleware собирает метрики HTTP. metricsPath — путь экспорта Prometheus (например /metrics); пусто = /metrics.
func GinMetricsMiddleware(metrics *Metrics, metricsPath string) gin.HandlerFunc {
	if metricsPath == "" {
		metricsPath = "/metrics"
	}
	return func(c *gin.Context) {
		start := time.Now()
		reqPath := c.Request.URL.Path
		method := c.Request.Method

		if shouldSkipMetricsPath(reqPath, metricsPath) {
			c.Next()
			return
		}

		// Обрабатываем запрос
		c.Next()

		// Собираем метрики после завершения
		duration := time.Since(start)
		status := strconv.Itoa(c.Writer.Status())

		path := c.FullPath()
		if path == "" {
			path = reqPath
		}

		metrics.APIRequest(method, path, status, duration)

		// Дополнительно логируем медленные запросы
		if duration > time.Second {
			// Можно добавить логирование медленных запросов
		}
	}
}

func shouldSkipMetricsPath(p, metricsPath string) bool {
	if p == metricsPath || p == "/health" || p == "/ready" || p == "/api/v1/docs" || p == "/dashboard" {
		return true
	}
	if strings.HasPrefix(p, "/swagger/") || strings.HasPrefix(p, "/dashboard/") || strings.HasPrefix(p, "/web/app") {
		return true
	}
	return false
}

// JobMetricsMiddleware создает middleware для сбора метрик по задачам
func JobMetricsMiddleware(metrics *Metrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Этот middleware можно использовать в обработчиках задач
		// для автоматического сбора метрик

		c.Next()

		// После создания задачи можно обновить метрики
		if c.Request.Method == "POST" && c.FullPath() == "/api/v1/jobs" {
			if c.Writer.Status() == 201 {
				// Задача создана успешно
				// Метрики обновляются в обработчике
			}
		}
	}
}

// StorageMetricsMiddleware создает middleware для сбора метрик операций с хранилищем
func StorageMetricsMiddleware(metrics *Metrics, operation, entity string) func() {
	start := time.Now()

	return func() {
		duration := time.Since(start)
		metrics.StorageOperation(operation, entity, duration)
	}
}

// DockerMetricsMiddleware создает обертку для сбора метрик Docker операций
type DockerMetricsMiddleware struct {
	metrics *Metrics
}

// NewDockerMetricsMiddleware создает новый middleware для Docker метрик
func NewDockerMetricsMiddleware(metrics *Metrics) *DockerMetricsMiddleware {
	return &DockerMetricsMiddleware{
		metrics: metrics,
	}
}

// WrapStart оборачивает операцию запуска контейнера
func (m *DockerMetricsMiddleware) WrapStart(region, image string, operation func() error) error {
	start := time.Now()
	err := operation()
	duration := time.Since(start)

	if err == nil {
		m.metrics.ContainerStart(region, image, duration)
	}

	return err
}

// WrapStop оборачивает операцию остановки контейнера
func (m *DockerMetricsMiddleware) WrapStop(region, image, reason string, operation func() error) error {
	start := time.Now()
	err := operation()
	duration := time.Since(start)

	if err == nil {
		m.metrics.ContainerStop(region, image, reason, duration)
	}

	return err
}

// CarbonMetricsUpdater обновляет метрики углеродной интенсивности
type CarbonMetricsUpdater struct {
	metrics *Metrics
}

// NewCarbonMetricsUpdater создает новый updater для carbon метрик
func NewCarbonMetricsUpdater(metrics *Metrics) *CarbonMetricsUpdater {
	return &CarbonMetricsUpdater{
		metrics: metrics,
	}
}

// Update обновляет метрики для региона
func (u *CarbonMetricsUpdater) Update(region string, intensity float64) {
	u.metrics.SetCarbonIntensity(region, intensity)
}

// UpdateAll обновляет метрики для всех регионов
func (u *CarbonMetricsUpdater) UpdateAll(regions map[string]float64) {
	for region, intensity := range regions {
		u.Update(region, intensity)
	}
}

// JobMetricsCollector собирает метрики по задачам
type JobMetricsCollector struct {
	metrics *Metrics
}

// NewJobMetricsCollector создает новый коллектор метрик задач
func NewJobMetricsCollector(metrics *Metrics) *JobMetricsCollector {
	return &JobMetricsCollector{
		metrics: metrics,
	}
}

// OnJobCreated вызывается при создании задачи
func (c *JobMetricsCollector) OnJobCreated(jobType, region, strategy string) {
	c.metrics.JobCreated(jobType, region, strategy)
}

// OnJobCompleted вызывается при завершении задачи
func (c *JobMetricsCollector) OnJobCompleted(jobType, region, status string, duration time.Duration) {
	c.metrics.JobCompleted(jobType, region, status, duration)
	c.metrics.SetActiveJobs(c.getActiveJobsCount() - 1)
}

// OnJobFailed вызывается при неудаче задачи
func (c *JobMetricsCollector) OnJobFailed(jobType, region, reason string) {
	c.metrics.JobFailed(jobType, region, reason)
	c.metrics.SetActiveJobs(c.getActiveJobsCount() - 1)
}

// OnCO2Saved вызывается при сохранении CO2
func (c *JobMetricsCollector) OnCO2Saved(amount float64) {
	c.metrics.AddCO2Saved(amount)
}

// UpdateResourceUsage обновляет метрики использования ресурсов
func (c *JobMetricsCollector) UpdateResourceUsage(jobID, region string, cpuPercent float64, memoryMB int) {
	c.metrics.SetCPUUsage(jobID, region, cpuPercent)
	c.metrics.SetMemoryUsage(jobID, region, memoryMB)
}

// CleanupJobMetrics очищает метрики задачи
func (c *JobMetricsCollector) CleanupJobMetrics(jobID, region string) {
	c.metrics.RemoveJobMetrics(jobID, region)
}

// getActiveJobsCount возвращает количество активных задач
// В реальном приложении это нужно получать из хранилища
func (c *JobMetricsCollector) getActiveJobsCount() int {
	// Это заглушка, в реальном приложении нужно считать активные задачи
	return 0
}

// SystemMetricsCollector собирает системные метрики
type SystemMetricsCollector struct {
	metrics *Metrics
}

// NewSystemMetricsCollector создает новый коллектор системных метрик
func NewSystemMetricsCollector(metrics *Metrics) *SystemMetricsCollector {
	return &SystemMetricsCollector{
		metrics: metrics,
	}
}

// UpdateAvailableRegions обновляет метрику доступных регионов
func (c *SystemMetricsCollector) UpdateAvailableRegions(count int) {
	c.metrics.SetAvailableRegions(count)
}

// MetricsHandler возвращает handler для отдачи метрик
func MetricsHandler(metrics *Metrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		handler := metrics.Handler()
		handler.ServeHTTP(c.Writer, c.Request)
	}
}

// MetricsExporter предоставляет удобный интерфейс для экспорта метрик
type MetricsExporter struct {
	metrics *Metrics
}

// NewMetricsExporter создает новый экспортер метрик
func NewMetricsExporter(metrics *Metrics) *MetricsExporter {
	return &MetricsExporter{
		metrics: metrics,
	}
}

// ExportJobMetrics экспортирует метрики для задачи
func (e *MetricsExporter) ExportJobMetrics(jobID string, metrics map[string]interface{}) {
	// Экспорт пользовательских метрик для задачи
	// В Prometheus это можно сделать через Gauge с dynamic labels
}

// ExportSystemMetrics экспортирует системные метрики
func (e *MetricsExporter) ExportSystemMetrics(metrics map[string]interface{}) {
	// Экспорт системных метрик
}

// GetPrometheusHandler возвращает Prometheus handler
func (e *MetricsExporter) GetPrometheusHandler() http.Handler {
	return e.metrics.Handler()
}
