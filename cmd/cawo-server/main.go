package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/yosekit/go-cawo/pkg/api"
	"github.com/yosekit/go-cawo/pkg/carbon"
)

func main() {
	_ = godotenv.Load()

	var (
		host           = flag.String("host", getEnv("CAWO_SERVER_HOST", "localhost"), "Server host")
		port           = flag.Int("port", getEnvInt("CAWO_SERVER_PORT", 8080), "Server port")
		dbPath         = flag.String("db", getEnv("CAWO_DB_PATH", "./data/cawo.db"), "Database path")
		apiKey         = flag.String("api-key", os.Getenv("ELECTRICITY_MAPS_API_KEY"), "Electricity Maps API key")
		mockMode       = flag.Bool("mock", false, "Use mock data instead of real API")
		enableExecutor = flag.Bool("executor", false, "Enable Docker executor for job execution")
	)

	flag.Parse()

	var carbonClient carbon.CarbonClient
	if *mockMode {
		carbonClient = carbon.NewMockClient()
	} else {
		if *apiKey == "" {
			log.Fatal("API key required. Set ELECTRICITY_MAPS_API_KEY or use --api-key flag, or use --mock flag")
		}
		carbonClient = carbon.NewClient(*apiKey)
	}

	config := api.ServerConfig{
		Host:           *host,
		Port:           *port,
		DBPath:         *dbPath,
		CarbonClient:   carbonClient,
		MockMode:       *mockMode,
		EnableExecutor: *enableExecutor,
	}

	server, err := api.NewServer(config)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	go func() {
		if err := server.Start(); err != nil {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	if err := server.Stop(); err != nil {
		log.Printf("Error during shutdown: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
