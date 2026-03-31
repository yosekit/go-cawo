package orchestrator

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/yosekit/go-cawo/pkg/scheduler"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// KubernetesOrchestrator создаёт и наблюдает Pod'ы в указанном namespace.
type KubernetesOrchestrator struct {
	clientset *kubernetes.Clientset
	namespace string
}

// NewKubernetesOrchestrator подключается к кластеру: при kubeconfigPath == "" пробует in-cluster config, иначе файл.
func NewKubernetesOrchestrator(kubeconfigPath, namespace string) (*KubernetesOrchestrator, error) {
	cfg, err := loadRESTConfig(kubeconfigPath)
	if err != nil {
		return nil, err
	}
	return NewKubernetesOrchestratorWithConfig(cfg, namespace)
}

// NewKubernetesOrchestratorWithConfig использует уже собранный rest.Config (тот же, что у dynamic client).
func NewKubernetesOrchestratorWithConfig(cfg *rest.Config, namespace string) (*KubernetesOrchestrator, error) {
	if cfg == nil {
		return nil, fmt.Errorf("rest.Config is nil")
	}
	if strings.TrimSpace(namespace) == "" {
		return nil, fmt.Errorf("namespace is required")
	}
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("kubernetes clientset: %w", err)
	}
	return &KubernetesOrchestrator{clientset: cs, namespace: strings.TrimSpace(namespace)}, nil
}

func loadRESTConfig(kubeconfigPath string) (*rest.Config, error) {
	path := strings.TrimSpace(kubeconfigPath)
	if path == "" {
		rc, err := rest.InClusterConfig()
		if err == nil {
			return rc, nil
		}
		path = clientcmd.RecommendedHomeFile
	}
	return clientcmd.BuildConfigFromFlags("", path)
}

// CreatePod создаёт Pod в namespace podNamespace (если пусто — namespace из конструктора оркестратора).
// Регион обычно job.ScheduledRegion после ScheduleJob.
func (k *KubernetesOrchestrator) CreatePod(ctx context.Context, podNamespace string, job *scheduler.Job, region string, ownerRefs []metav1.OwnerReference) error {
	ns := strings.TrimSpace(podNamespace)
	if ns == "" {
		ns = k.namespace
	}
	pod, err := CreateJobPod(job, region, ns, ownerRefs)
	if err != nil {
		return err
	}
	_, err = k.clientset.CoreV1().Pods(ns).Create(ctx, pod, metav1.CreateOptions{})
	if err != nil {
		return err
	}
	return nil
}

// GetPodStatus возвращает фазу и основные поля Pod.
func (k *KubernetesOrchestrator) GetPodStatus(ctx context.Context, podName string) (*PodStatus, error) {
	p, err := k.clientset.CoreV1().Pods(k.namespace).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return podToStatus(p), nil
}

// DeletePod удаляет Pod по имени.
func (k *KubernetesOrchestrator) DeletePod(ctx context.Context, podName string) error {
	return k.clientset.CoreV1().Pods(k.namespace).Delete(ctx, podName, metav1.DeleteOptions{})
}

// GetPodLogs возвращает объединённые логи всех контейнеров основного Pod (упрощённо — контейнер "job").
func (k *KubernetesOrchestrator) GetPodLogs(ctx context.Context, podName string) (string, error) {
	req := k.clientset.CoreV1().Pods(k.namespace).GetLogs(podName, &corev1.PodLogOptions{
		Container: "job",
		Follow:      false,
	})
	stream, err := req.Stream(ctx)
	if err != nil {
		return "", err
	}
	defer stream.Close()
	b, err := io.ReadAll(stream)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// WatchPod подписывается на изменения одного Pod (одно поле selector по имени недоступно в API — фильтруем по имени в вызывающем коде или используем field selector).
func (k *KubernetesOrchestrator) WatchPod(ctx context.Context, podName string) (watch.Interface, error) {
	return k.clientset.CoreV1().Pods(k.namespace).Watch(ctx, metav1.ListOptions{
		FieldSelector: "metadata.name=" + podName,
	})
}

func podToStatus(p *corev1.Pod) *PodStatus {
	if p == nil {
		return nil
	}
	st := &PodStatus{
		Name:      p.Name,
		Namespace: p.Namespace,
		Phase:     PodPhase(p.Status.Phase),
		PodIP:     p.Status.PodIP,
	}
	if len(p.Status.Conditions) > 0 {
		c := p.Status.Conditions[len(p.Status.Conditions)-1]
		st.Message = c.Message
		st.Reason = c.Reason
	}
	return st
}
