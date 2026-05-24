package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"strings"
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
	k8s := flag.Bool("k8s", false, "Expose Kubernetes CAWOJob/Pod UI over HTTP API (kubeconfig / in-cluster)")
	k8sNamespace := flag.String("k8s-namespace", "cawo", "Default namespace for CAWOJob / Pods in UI")
	kubeconfig := flag.String("kubeconfig", "", "Path to kubeconfig (empty: in-cluster or ~/.kube/config)")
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

	k8sEnabled := *k8s || strings.EqualFold(strings.TrimSpace(os.Getenv("CAWO_K8S_ENABLED")), "true")
	requireK8s := strings.EqualFold(strings.TrimSpace(os.Getenv("CAWO_REQUIRE_K8S_FOR_JOBS")), "true")
	k8sNS := strings.TrimSpace(*k8sNamespace)
	if k8sNS == "" {
		k8sNS = strings.TrimSpace(os.Getenv("CAWO_K8S_NAMESPACE"))
	}
	if k8sNS == "" {
		k8sNS = "cawo"
	}
	kcfg := strings.TrimSpace(*kubeconfig)
	if kcfg == "" {
		kcfg = strings.TrimSpace(os.Getenv("CAWO_KUBECONFIG"))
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

		KubernetesEnabled:    k8sEnabled,
		KubernetesNamespace:  k8sNS,
		KubernetesKubeconfig: kcfg,
		RequireK8sForJobs:    requireK8s,
		DemoAPIKey:           strings.TrimSpace(os.Getenv("CAWO_DEMO_API_KEY")),
		DemoLimits:           api.DemoLimitsFromEnv(),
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
