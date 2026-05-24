package api

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yosekit/go-cawo/pkg/carbon"
	"github.com/yosekit/go-cawo/pkg/executor"
	"github.com/yosekit/go-cawo/pkg/metrics"
	"github.com/yosekit/go-cawo/pkg/scheduler"
	"github.com/yosekit/go-cawo/pkg/storage"
)

type ServerConfig struct {
	Host         string
	Port         int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration

	// DatabaseDSN строка подключения lib/pq (PostgreSQL).
	DatabaseDSN string

	CarbonClient   carbon.CarbonClient
	MockMode       bool
	EnableExecutor bool

	MetricsEnabled bool
	MetricsPath    string

	Version string

	// Kubernetes — UI и API для CAWOJob/Pod (клиент к kube-apiserver).
	KubernetesEnabled    bool
	KubernetesNamespace  string
	KubernetesKubeconfig string
	// RequireK8sForJobs: POST /api/v1/jobs отклонять, если клиент к кластеру не поднят (CAWOJob обязателен).
	RequireK8sForJobs bool

	// DemoAPIKey непустой — для маршрутов /api/* (кроме GET /api/v1/docs) и Prometheus /metrics требуется заголовок X-Cawo-Demo-Key или Bearer.
	DemoAPIKey string
	// DemoLimits — лимиты публичного стенда (см. demo_limits.go, CAWO_DEMO_LIMITS_ENABLED).
	DemoLimits DemoLimits
}

type Server struct {
	config   ServerConfig
	router   *gin.Engine
	storage  storage.Storage
	executor *executor.Executor
	metrics  *metrics.Metrics
}

func openStorage(cfg ServerConfig) (storage.Storage, error) {
	dsn := strings.TrimSpace(cfg.DatabaseDSN)
	if dsn == "" {
		return nil, fmt.Errorf("empty PostgreSQL DSN (задайте database в config.yaml или CAWO_DB_*)")
	}
	return storage.NewStorage(dsn)
}

func normalizeMetricsPath(p string) string {
	if p == "" {
		return "/metrics"
	}
	if !strings.HasPrefix(p, "/") {
		return "/" + p
	}
	return p
}

func NewServer(config ServerConfig) (*Server, error) {
	if config.Host == "" {
		config.Host = "localhost"
	}
	if config.Port == 0 {
		config.Port = 8080
	}
	if config.Version == "" {
		config.Version = "1.0.0"
	}
	if config.ReadTimeout <= 0 {
		config.ReadTimeout = 30 * time.Second
	}
	if config.WriteTimeout <= 0 {
		config.WriteTimeout = 30 * time.Second
	}
	if config.IdleTimeout <= 0 {
		config.IdleTimeout = 120 * time.Second
	}

	store, err := openStorage(config)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize storage: %w", err)
	}

	if config.MockMode {
		log.Println("Running in MOCK mode")
		config.CarbonClient = carbon.NewMockClient()
	}

	if config.CarbonClient == nil {
		return nil, fmt.Errorf("carbon client not provided")
	}

	var prom *metrics.Metrics
	if config.MetricsEnabled {
		prom = metrics.NewMetrics()
	}

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(LoggerMiddleware())
	router.Use(CORSMiddleware())
	router.Use(ErrorHandlerMiddleware())

	metricsPath := normalizeMetricsPath(config.MetricsPath)
	if dk := strings.TrimSpace(config.DemoAPIKey); dk != "" {
		router.Use(DemoAPIKeyMiddleware(dk, metricsPath))
		log.Println("CAWO_DEMO_API_KEY: защита /api (кроме GET /api/v1/docs) и метрик")
	}
	if config.DemoLimits.Enabled {
		log.Println("CAWO demo limits: включены (CPU/RAM/образы/активные задачи — см. pkg/api/demo_limits.go)")
	}

	if prom != nil {
		router.GET(metricsPath, gin.WrapH(prom.Handler()))
		router.Use(metrics.GinMetricsMiddleware(prom, metricsPath))
	}

	health := NewHealthHandler(storage.SQLDB(store), config.Version)
	health.RegisterRoutes(router)
	registerUIDocsRoutes(router)

	sched := scheduler.NewScheduler(config.CarbonClient)

	var executorInstance *executor.Executor
	if config.EnableExecutor {
		executorInstance, err = executor.NewExecutor(store, config.CarbonClient, sched)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize executor: %w", err)
		}

		if err := executorInstance.Initialize(); err != nil {
			log.Printf("Warning: executor initialization failed: %v", err)
			log.Println("Continuing without executor...")
			executorInstance = nil
		} else {
			log.Println("✓ Executor initialized successfully")
		}
	}

	var k8sRT *K8sRuntime
	var k8sInitErr error
	if config.KubernetesEnabled {
		rt, kerr := NewK8sRuntime(config.KubernetesKubeconfig, config.KubernetesNamespace)
		if kerr != nil {
			k8sInitErr = kerr
			log.Printf("Warning: Kubernetes UI/API: клиент не создан (%v) — дашборд покажет ошибку; API задач и БД работают.", kerr)
		} else {
			k8sRT = rt
			log.Printf("✓ Kubernetes UI/API enabled (namespace=%s)", config.KubernetesNamespace)
		}
	}
	if config.RequireK8sForJobs {
		if k8sRT == nil {
			log.Printf("CAWO_REQUIRE_K8S_FOR_JOBS: POST /api/v1/jobs вернёт 503, пока клиент к кластеру не инициализирован")
		} else {
			log.Println("CAWO_REQUIRE_K8S_FOR_JOBS: каждая job обязана создать CAWOJob в кластере")
		}
	}

	handler := NewHandler(store, sched, prom, k8sRT, config.KubernetesEnabled, config.RequireK8sForJobs, config.DemoLimits)

	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", handler.Health)
		v1.GET("/stats", handler.GetStats)
		v1.POST("/jobs", handler.CreateJob)
		v1.GET("/jobs", handler.ListJobs)
		v1.GET("/jobs/:id", handler.GetJob)
		v1.DELETE("/jobs/:id", handler.DeleteJob)
		v1.POST("/recommendations", handler.GetRecommendations)

		if executorInstance != nil {
			executorHandler := NewExecutorHandler(handler, executorInstance)
			v1.POST("/jobs/:id/execute", executorHandler.ExecuteJob)
			v1.POST("/jobs/:id/cancel", executorHandler.CancelJob)
			v1.GET("/jobs/:id/logs", executorHandler.GetJobLogs)
			v1.GET("/jobs/:id/metrics", executorHandler.GetJobMetrics)
			v1.GET("/jobs/:id/status", executorHandler.GetJobStatus)
			v1.GET("/jobs/active", executorHandler.ListActiveJobs)
			v1.GET("/health/executor", executorHandler.HealthWithExecutor)
			log.Println("✓ Executor endpoints enabled")
		}

		activeCount := func() int {
			st, err := store.GetStats()
			if err != nil {
				return 0
			}
			return int(st.ActiveJobs)
		}
		RegisterK8sAPI(v1, K8sRegistration{
			Desired:        config.KubernetesEnabled,
			Namespace:      config.KubernetesNamespace,
			Runtime:        k8sRT,
			InitError:      k8sInitErr,
			DemoLimits:     config.DemoLimits,
			ActiveJobCount: activeCount,
		})
	}

	return &Server{
		config:   config,
		router:   router,
		storage:  store,
		executor: executorInstance,
		metrics:  prom,
	}, nil
}

func (s *Server) Start() error {
	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
	log.Printf("Starting CAWO API server on %s", addr)

	if s.config.MockMode {
		log.Println("⚠️  MOCK MODE ENABLED - Using test data")
	}

	if s.config.EnableExecutor {
		log.Println("⚡ EXECUTOR ENABLED - Docker container execution available")
	} else {
		log.Println("ℹ️  Executor disabled - use --executor to enable")
	}

	if s.config.MetricsEnabled {
		log.Printf("Prometheus metrics at http://%s%s", addr, normalizeMetricsPath(s.config.MetricsPath))
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           s.router,
		ReadTimeout:       s.config.ReadTimeout,
		WriteTimeout:      s.config.WriteTimeout,
		IdleTimeout:       s.config.IdleTimeout,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return srv.ListenAndServe()
}

func (s *Server) Stop() error {
	log.Println("Stopping CAWO API server")

	if s.executor != nil {
		if err := s.executor.Shutdown(); err != nil {
			log.Printf("Error shutting down executor: %v", err)
		} else {
			log.Println("✓ Executor shutdown completed")
		}
	}

	return s.storage.Close()
}
