package k8sclient

import (
	"os"
	"strings"

	"k8s.io/client-go/rest"
)

// ApplyTLSInsecureFromEnv включает TLS без проверки сертификата, если CAWO_K8S_TLS_INSECURE=true.
// Нужно при server: https://host.docker.internal:PORT в kubeconfig: сертификат API выдан на
// kubernetes/*.svc, а не на host.docker.internal (иначе x509).
func ApplyTLSInsecureFromEnv(cfg *rest.Config) {
	if cfg == nil {
		return
	}
	if !strings.EqualFold(strings.TrimSpace(os.Getenv("CAWO_K8S_TLS_INSECURE")), "true") {
		return
	}
	cfg.TLSClientConfig.Insecure = true
	cfg.TLSClientConfig.CAData = nil
	cfg.TLSClientConfig.CAFile = ""
}
