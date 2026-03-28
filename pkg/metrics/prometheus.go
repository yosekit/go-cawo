package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics структура для хранения всех метрик
type Metrics struct {
	// Счетчики
	jobsCreatedTotal     *prometheus.CounterVec
	jobsCompletedTotal   *prometheus.CounterVec
	jobsFailedTotal      *prometheus.CounterVec
	apiRequestsTotal     *prometheus.CounterVec
	containerStartsTotal *prometheus.CounterVec
	containerStopsTotal  *prometheus.CounterVec

	// Гистограммы
	jobDuration              *prometheus.HistogramVec
	apiRequestDuration       *prometheus.HistogramVec
	dockerOperationDuration  *prometheus.HistogramVec
	storageOperationDuration *prometheus.HistogramVec

	// Gauge
	currentCarbonIntensity *prometheus.GaugeVec
	totalCO2Saved          prometheus.Gauge
	activeJobs             prometheus.Gauge
	availableRegions       prometheus.Gauge
	cpuUsagePercent        *prometheus.GaugeVec
	memoryUsageMB          *prometheus.GaugeVec

	// Регистр
	registry *prometheus.Registry
}

// NewMetrics создает и регистрирует все метрики
func NewMetrics() *Metrics {
	m := &Metrics{
		registry: prometheus.NewRegistry(),

		// Счетчики
		jobsCreatedTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cawo_jobs_created_total",
				Help: "Total number of jobs created",
			},
			[]string{"type", "region", "strategy"},
		),

		jobsCompletedTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cawo_jobs_completed_total",
				Help: "Total number of jobs completed",
			},
			[]string{"type", "region", "status"},
		),

		jobsFailedTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cawo_jobs_failed_total",
				Help: "Total number of jobs failed",
			},
			[]string{"type", "region", "reason"},
		),

		apiRequestsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cawo_api_requests_total",
				Help: "Total number of API requests",
			},
			[]string{"method", "endpoint", "status"},
		),

		containerStartsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cawo_container_starts_total",
				Help: "Total number of container starts",
			},
			[]string{"region", "image"},
		),

		containerStopsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cawo_container_stops_total",
				Help: "Total number of container stops",
			},
			[]string{"region", "image", "reason"},
		),

		// Гистограммы
		jobDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "cawo_job_duration_seconds",
				Help:    "Job execution duration in seconds",
				Buckets: []float64{10, 30, 60, 300, 600, 1800, 3600},
			},
			[]string{"type", "region"},
		),

		apiRequestDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "cawo_api_request_duration_seconds",
				Help:    "API request duration in seconds",
				Buckets: []float64{0.01, 0.05, 0.1, 0.5, 1, 5},
			},
			[]string{"method", "endpoint"},
		),

		dockerOperationDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "cawo_docker_operation_duration_seconds",
				Help:    "Docker operation duration in seconds",
				Buckets: []float64{0.1, 0.5, 1, 5, 10, 30},
			},
			[]string{"operation", "region"},
		),

		storageOperationDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "cawo_storage_operation_duration_seconds",
				Help:    "Storage operation duration in seconds",
				Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5},
			},
			[]string{"operation", "entity"},
		),

		// Gauge
		currentCarbonIntensity: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "cawo_carbon_intensity_gco2_kwh",
				Help: "Current carbon intensity by region",
			},
			[]string{"region"},
		),

		totalCO2Saved: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "cawo_co2_saved_kg_total",
				Help: "Total CO2 saved across all jobs",
			},
		),

		activeJobs: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "cawo_active_jobs",
				Help: "Number of currently active jobs",
			},
		),

		availableRegions: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "cawo_available_regions",
				Help: "Number of available regions",
			},
		),

		cpuUsagePercent: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "cawo_cpu_usage_percent",
				Help: "CPU usage percentage by job",
			},
			[]string{"job_id", "region"},
		),

		memoryUsageMB: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "cawo_memory_usage_mb",
				Help: "Memory usage in MB by job",
			},
			[]string{"job_id", "region"},
		),
	}

	registerPlatformCollectors(m.registry)

	// Регистрируем все метрики
	m.registry.MustRegister(
		m.jobsCreatedTotal,
		m.jobsCompletedTotal,
		m.jobsFailedTotal,
		m.apiRequestsTotal,
		m.containerStartsTotal,
		m.containerStopsTotal,
		m.jobDuration,
		m.apiRequestDuration,
		m.dockerOperationDuration,
		m.storageOperationDuration,
		m.currentCarbonIntensity,
		m.totalCO2Saved,
		m.activeJobs,
		m.availableRegions,
		m.cpuUsagePercent,
		m.memoryUsageMB,
	)

	return m
}

// Handler возвращает HTTP handler для метрик Prometheus
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

// JobCreated инкрементирует счетчик созданных задач
func (m *Metrics) JobCreated(jobType, region, strategy string) {
	m.jobsCreatedTotal.WithLabelValues(jobType, region, strategy).Inc()
}

// JobCompleted инкрементирует счетчик завершенных задач
func (m *Metrics) JobCompleted(jobType, region, status string, duration time.Duration) {
	m.jobsCompletedTotal.WithLabelValues(jobType, region, status).Inc()
	m.jobDuration.WithLabelValues(jobType, region).Observe(duration.Seconds())
}

// JobFailed инкрементирует счетчик неудачных задач
func (m *Metrics) JobFailed(jobType, region, reason string) {
	m.jobsFailedTotal.WithLabelValues(jobType, region, reason).Inc()
}

// APIRequest инкрементирует счетчик API запросов и измеряет длительность
func (m *Metrics) APIRequest(method, endpoint, status string, duration time.Duration) {
	m.apiRequestsTotal.WithLabelValues(method, endpoint, status).Inc()
	m.apiRequestDuration.WithLabelValues(method, endpoint).Observe(duration.Seconds())
}

// ContainerStart инкрементирует счетчик запущенных контейнеров
func (m *Metrics) ContainerStart(region, image string, duration time.Duration) {
	m.containerStartsTotal.WithLabelValues(region, image).Inc()
	m.dockerOperationDuration.WithLabelValues("start", region).Observe(duration.Seconds())
}

// ContainerStop инкрементирует счетчик остановленных контейнеров
func (m *Metrics) ContainerStop(region, image, reason string, duration time.Duration) {
	m.containerStopsTotal.WithLabelValues(region, image, reason).Inc()
	m.dockerOperationDuration.WithLabelValues("stop", region).Observe(duration.Seconds())
}

// StorageOperation измеряет длительность операции с хранилищем
func (m *Metrics) StorageOperation(operation, entity string, duration time.Duration) {
	m.storageOperationDuration.WithLabelValues(operation, entity).Observe(duration.Seconds())
}

// SetCarbonIntensity устанавливает текущую углеродную интенсивность для региона
func (m *Metrics) SetCarbonIntensity(region string, intensity float64) {
	m.currentCarbonIntensity.WithLabelValues(region).Set(intensity)
}

// AddCO2Saved добавляет сохраненный CO2 к общему счету
func (m *Metrics) AddCO2Saved(amount float64) {
	m.totalCO2Saved.Add(amount)
}

// SetActiveJobs устанавливает количество активных задач
func (m *Metrics) SetActiveJobs(count int) {
	m.activeJobs.Set(float64(count))
}

// SetAvailableRegions устанавливает количество доступных регионов
func (m *Metrics) SetAvailableRegions(count int) {
	m.availableRegions.Set(float64(count))
}

// SetCPUUsage устанавливает использование CPU для задачи
func (m *Metrics) SetCPUUsage(jobID, region string, percent float64) {
	m.cpuUsagePercent.WithLabelValues(jobID, region).Set(percent)
}

// SetMemoryUsage устанавливает использование памяти для задачи
func (m *Metrics) SetMemoryUsage(jobID, region string, mb int) {
	m.memoryUsageMB.WithLabelValues(jobID, region).Set(float64(mb))
}

// RemoveJobMetrics удаляет метрики для завершенной задачи
func (m *Metrics) RemoveJobMetrics(jobID, region string) {
	m.cpuUsagePercent.DeleteLabelValues(jobID, region)
	m.memoryUsageMB.DeleteLabelValues(jobID, region)
}

// Reset сбрасывает все метрики (использовать с осторожностью!)
func (m *Metrics) Reset() {
	m.registry = prometheus.NewRegistry()
	// Нужно пересоздать и перерегистрировать все метрики
}

// GetRegistry возвращает Prometheus registry
func (m *Metrics) GetRegistry() *prometheus.Registry {
	return m.registry
}

// MetricsMiddleware создает middleware для сбора метрик API запросов
func MetricsMiddleware(metrics *Metrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Используем ResponseWriter для захвата статус кода
			rw := &responseWriter{w, http.StatusOK}

			next.ServeHTTP(rw, r)

			duration := time.Since(start)

			// Собираем метрики
			endpoint := r.URL.Path
			method := r.Method
			status := http.StatusText(rw.statusCode)

			metrics.APIRequest(method, endpoint, status, duration)
		})
	}
}

// responseWriter обертка для захвата статус кода
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
