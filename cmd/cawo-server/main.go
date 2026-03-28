package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/yosekit/go-cawo/pkg/api"
	"github.com/yosekit/go-cawo/pkg/carbon"
	"github.com/yosekit/go-cawo/pkg/config"
)

func main() {
	_ = godotenv.Load()

	appCfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	host := flag.String("host", appCfg.Server.Host, "Server host")
	port := flag.Int("port", appCfg.Server.Port, "Server port")
	apiKey := flag.String("api-key", appCfg.Carbon.APIKey, "Electricity Maps API key (overrides config / env)")
	mock := flag.Bool("mock", appCfg.Carbon.MockMode, "Use mock carbon data")
	enableExecutor := flag.Bool("executor", false, "Enable Docker executor")
	flag.Parse()

	if *apiKey != "" {
		appCfg.Carbon.APIKey = *apiKey
	}

	mockMode := *mock
	var carbonClient carbon.CarbonClient
	if mockMode {
		carbonClient = carbon.NewMockClient()
	} else {
		key := appCfg.Carbon.APIKey
		if key == "" {
			log.Fatal("API key required: set in config.yaml, CAWO_CARBON_API_KEY / ELECTRICITY_MAPS_API_KEY, or --api-key; or use --mock")
		}
		carbonClient = carbon.NewClient(key)
	}

	serverCfg := api.ServerConfig{
		Host:           *host,
		Port:           *port,
		ReadTimeout:    appCfg.Server.ReadTimeout,
		WriteTimeout:   appCfg.Server.WriteTimeout,
		IdleTimeout:    appCfg.Server.IdleTimeout,
		DatabaseDSN:    appCfg.Database.GetDatabaseDSN(),
		CarbonClient:   carbonClient,
		MockMode:       mockMode,
		EnableExecutor: *enableExecutor,
		MetricsEnabled: appCfg.Metrics.Enabled,
		MetricsPath:    appCfg.Metrics.Path,
		Version:        "1.0.0",
	}

	server, err := api.NewServer(serverCfg)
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
