package api

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/yosekit/go-cawo/pkg/carbon"
	"github.com/yosekit/go-cawo/pkg/executor"
	"github.com/yosekit/go-cawo/pkg/scheduler"
	"github.com/yosekit/go-cawo/pkg/storage"
)

type ServerConfig struct {
	Host           string
	Port           int
	DBPath         string
	CarbonClient   carbon.CarbonClient
	MockMode       bool
	EnableExecutor bool
}

type Server struct {
	config   ServerConfig
	router   *gin.Engine
	storage  storage.Storage
	executor *executor.Executor
}

func NewServer(config ServerConfig) (*Server, error) {
	if config.Host == "" {
		config.Host = "localhost"
	}
	if config.Port == 0 {
		config.Port = 8080
	}
	if config.DBPath == "" {
		config.DBPath = "./data/cawo.db"
	}

	storage, err := storage.NewSQLiteStorage(config.DBPath)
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

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(LoggerMiddleware())
	router.Use(CORSMiddleware())
	router.Use(ErrorHandlerMiddleware())

	scheduler := scheduler.NewScheduler(config.CarbonClient)
	handler := NewHandler(storage, scheduler)

	// Инициализируем executor если включен
	var executorInstance *executor.Executor
	if config.EnableExecutor {
		executorInstance, err = executor.NewExecutor(storage, config.CarbonClient, scheduler)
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

	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", handler.Health)
		v1.POST("/jobs", handler.CreateJob)
		v1.GET("/jobs", handler.ListJobs)
		v1.GET("/jobs/:id", handler.GetJob)
		v1.DELETE("/jobs/:id", handler.DeleteJob)
		v1.POST("/recommendations", handler.GetRecommendations)

		// Добавляем executor маршруты если executor доступен
		if executorInstance != nil {
			executorHandler := NewExecutorHandler(handler, executorInstance)

			// Основные executor endpoints
			v1.POST("/jobs/:id/execute", executorHandler.ExecuteJob)
			v1.POST("/jobs/:id/cancel", executorHandler.CancelJob)
			v1.GET("/jobs/:id/logs", executorHandler.GetJobLogs)
			v1.GET("/jobs/:id/metrics", executorHandler.GetJobMetrics)
			v1.GET("/jobs/:id/status", executorHandler.GetJobStatus)
			v1.GET("/jobs/active", executorHandler.ListActiveJobs)
			v1.GET("/health/executor", executorHandler.HealthWithExecutor)

			log.Println("✓ Executor endpoints enabled")
		}
	}

	return &Server{
		config:   config,
		router:   router,
		storage:  storage,
		executor: executorInstance,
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

	return s.router.Run(addr)
}

func (s *Server) Stop() error {
	log.Println("Stopping CAWO API server")

	// Останавливаем executor если он был запущен
	if s.executor != nil {
		if err := s.executor.Shutdown(); err != nil {
			log.Printf("Error shutting down executor: %v", err)
		} else {
			log.Println("✓ Executor shutdown completed")
		}
	}

	return s.storage.Close()
}
