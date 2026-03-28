package commands

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
	"github.com/yosekit/go-cawo/pkg/api"
	"github.com/yosekit/go-cawo/pkg/carbon"
	"github.com/yosekit/go-cawo/pkg/config"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start the CAWO API server",
	Long:  `Start the HTTP API server for job management and scheduling (PostgreSQL).`,
	RunE:  runServer,
}

func init() {
	rootCmd.AddCommand(serverCmd)
	serverCmd.Flags().String("host", "", "Server host (пусто — из config.yaml / CAWO_SERVER_HOST)")
	serverCmd.Flags().Int("port", 0, "Server port (0 — из config.yaml / CAWO_SERVER_PORT)")
}

func runServer(cmd *cobra.Command, args []string) error {
	_ = godotenv.Load()

	appCfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	host, _ := cmd.Flags().GetString("host")
	if host == "" {
		host = appCfg.Server.Host
	}
	port, _ := cmd.Flags().GetInt("port")
	if port == 0 {
		port = appCfg.Server.Port
	}

	var carbonClient carbon.CarbonClient
	if isMock(cmd) {
		log.Println("Starting server in MOCK mode")
		carbonClient = carbon.NewMockClient()
	} else {
		apiKey, err := getAPIKey(cmd)
		if err != nil {
			return fmt.Errorf("API key required for real mode. Use --mock flag for testing: %w", err)
		}
		carbonClient = carbon.NewClient(apiKey)
	}

	serverCfg := api.ServerConfig{
		Host:           host,
		Port:           port,
		ReadTimeout:    appCfg.Server.ReadTimeout,
		WriteTimeout:   appCfg.Server.WriteTimeout,
		IdleTimeout:    appCfg.Server.IdleTimeout,
		DatabaseDSN:    appCfg.Database.GetDatabaseDSN(),
		CarbonClient:   carbonClient,
		MockMode:       isMock(cmd),
		MetricsEnabled: appCfg.Metrics.Enabled,
		MetricsPath:    appCfg.Metrics.Path,
		Version:        "1.0.0",
	}

	server, err := api.NewServer(serverCfg)
	if err != nil {
		return fmt.Errorf("failed to create server: %w", err)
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
	return server.Stop()
}
