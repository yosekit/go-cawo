package api

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/yosekit/go-cawo/pkg/carbon"
	"github.com/yosekit/go-cawo/pkg/scheduler"
	"github.com/yosekit/go-cawo/pkg/storage"
)

type ServerConfig struct {
	Host         string
	Port         int
	DBPath       string
	CarbonClient carbon.CarbonClient
	MockMode     bool
}

type Server struct {
	config  ServerConfig
	router  *gin.Engine
	storage storage.Storage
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

	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", handler.Health)
		v1.POST("/jobs", handler.CreateJob)
		v1.GET("/jobs", handler.ListJobs)
		v1.GET("/jobs/:id", handler.GetJob)
		v1.DELETE("/jobs/:id", handler.DeleteJob)
		v1.POST("/recommendations", handler.GetRecommendations)
	}

	return &Server{
		config:  config,
		router:  router,
		storage: storage,
	}, nil
}

func (s *Server) Start() error {
	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
	log.Printf("Starting CAWO API server on %s", addr)
	
	if s.config.MockMode {
		log.Println("⚠️  MOCK MODE ENABLED - Using test data")
	}
	
	return s.router.Run(addr)
}

func (s *Server) Stop() error {
	log.Println("Stopping CAWO API server")
	return s.storage.Close()
}
