package commands

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/yosekit/go-cawo/pkg/api"
	"github.com/yosekit/go-cawo/pkg/carbon"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start the CAWO API server",
	Long:  `Start the HTTP API server for job management and scheduling.`,
	RunE:  runServer,
}

func init() {
	rootCmd.AddCommand(serverCmd)
	serverCmd.Flags().String("host", "localhost", "Server host")
	serverCmd.Flags().Int("port", 8080, "Server port")
	serverCmd.Flags().String("db", "./data/cawo.db", "Database path")
}

func runServer(cmd *cobra.Command, args []string) error {
	host, _ := cmd.Flags().GetString("host")
	port, _ := cmd.Flags().GetInt("port")
	dbPath, _ := cmd.Flags().GetString("db")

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

	config := api.ServerConfig{
		Host:         host,
		Port:         port,
		DBPath:       dbPath,
		CarbonClient: carbonClient,
		MockMode:     isMock(cmd),
	}

	server, err := api.NewServer(config)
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
