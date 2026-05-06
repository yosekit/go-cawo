package api

import (
	"fmt"
	"strings"

	"github.com/yosekit/go-cawo/pkg/cawojob"
	"github.com/yosekit/go-cawo/pkg/k8sclient"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// K8sRuntime подключает API-сервер к кластеру (тот же подход, что у оркестратора).
type K8sRuntime struct {
	Dyn       dynamic.Interface
	Client    kubernetes.Interface
	DefaultNS string
	GVR       schema.GroupVersionResource
}

func NewK8sRuntime(kubeconfigPath, defaultNamespace string) (*K8sRuntime, error) {
	ns := strings.TrimSpace(defaultNamespace)
	if ns == "" {
		return nil, fmt.Errorf("kubernetes default namespace is required")
	}
	cfg, err := loadRESTConfigK8s(kubeconfigPath)
	if err != nil {
		return nil, err
	}
	dyn, err := dynamic.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("dynamic client: %w", err)
	}
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("kubernetes clientset: %w", err)
	}
	return &K8sRuntime{
		Dyn:       dyn,
		Client:    cs,
		DefaultNS: ns,
		GVR: schema.GroupVersionResource{
			Group:    cawojob.Group,
			Version:  cawojob.Version,
			Resource: cawojob.Resource,
		},
	}, nil
}

func loadRESTConfigK8s(kubeconfigPath string) (*rest.Config, error) {
	path := strings.TrimSpace(kubeconfigPath)
	if path == "" {
		if rc, err := rest.InClusterConfig(); err == nil {
			k8sclient.ApplyTLSInsecureFromEnv(rc)
			return rc, nil
		}
		// KUBECONFIG, ~/.kube/config и т.д. — как у kubectl.
		rules := clientcmd.NewDefaultClientConfigLoadingRules()
		cfg, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
			rules,
			&clientcmd.ConfigOverrides{},
		).ClientConfig()
		if err != nil {
			return nil, fmt.Errorf("%w (задайте KUBECONFIG, создайте контекст: minikube/kind/k3s или скопируйте kubeconfig в ~/.kube/config)", err)
		}
		k8sclient.ApplyTLSInsecureFromEnv(cfg)
		return cfg, nil
	}
	cfg, err := clientcmd.BuildConfigFromFlags("", path)
	if err != nil {
		return nil, err
	}
	k8sclient.ApplyTLSInsecureFromEnv(cfg)
	return cfg, nil
}
