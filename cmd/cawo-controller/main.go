package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/yosekit/go-cawo/pkg/carbon"
	"github.com/yosekit/go-cawo/pkg/config"
	"github.com/yosekit/go-cawo/pkg/controller"
	"github.com/yosekit/go-cawo/pkg/k8sclient"
	"github.com/yosekit/go-cawo/pkg/orchestrator"
	"github.com/yosekit/go-cawo/pkg/scheduler"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

func main() {
	_ = godotenv.Load()

	kubeconfig := flag.String("kubeconfig", "", "Путь к kubeconfig; пусто = in-cluster или ~/.kube/config")
	namespace := flag.String("namespace", "cawo", "Namespace, где смотреть CAWOJob (пусто = все)")
	workers := flag.Int("workers", 2, "Число воркеров очереди")
	mock := flag.Bool("mock", false, "Использовать mock carbon API")
	apiKey := flag.String("api-key", "", "Electricity Maps ключ (иначе из config/env)")
	flag.Parse()

	appCfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if *apiKey != "" {
		appCfg.Carbon.APIKey = *apiKey
	}
	mockMode := *mock || appCfg.Carbon.MockMode
	var carbonClient carbon.CarbonClient
	if mockMode {
		carbonClient = carbon.NewMockClient()
	} else {
		if appCfg.Carbon.APIKey == "" {
			log.Fatal("нужен API ключ (CAWO_CARBON_API_KEY / ELECTRICITY_MAPS_API_KEY) или -mock")
		}
		carbonClient = carbon.NewClient(appCfg.Carbon.APIKey)
	}

	restCfg, err := restConfig(*kubeconfig)
	if err != nil {
		log.Fatalf("kubeconfig: %v", err)
	}

	dyn, err := dynamic.NewForConfig(restCfg)
	if err != nil {
		log.Fatalf("dynamic client: %v", err)
	}

	ns := *namespace
	orch, err := orchestrator.NewKubernetesOrchestratorWithConfig(restCfg, ns)
	if err != nil {
		log.Fatalf("orchestrator: %v", err)
	}
	if v := strings.TrimSpace(os.Getenv("CAWO_K8S_RELAX_NODE_SELECTOR")); v == "1" || strings.EqualFold(v, "true") {
		log.Println("cawo-controller: CAWO_K8S_RELAX_NODE_SELECTOR=true — Pods without regional nodeSelector (demo / single node)")
	}

	sched := scheduler.NewScheduler(carbonClient)
	ctrl, err := controller.New(dyn, ns, sched, orch)
	if err != nil {
		log.Fatalf("controller: %v", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	log.Printf("cawo-controller: namespace=%q workers=%d mockCarbon=%v", ns, *workers, mockMode)
	ctrl.Run(ctx, *workers)
	log.Println("cawo-controller: остановлен")
}

func restConfig(kubeconfigPath string) (*rest.Config, error) {
	path := kubeconfigPath
	if path == "" {
		if rc, err := rest.InClusterConfig(); err == nil {
			return rc, nil
		}
		path = clientcmd.RecommendedHomeFile
	}
	cfg, err := clientcmd.BuildConfigFromFlags("", path)
	if err != nil {
		return nil, err
	}
	k8sclient.ApplyTLSInsecureFromEnv(cfg)
	return cfg, nil
}
