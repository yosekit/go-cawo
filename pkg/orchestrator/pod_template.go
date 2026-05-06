package orchestrator

import (
	"fmt"
	"os"
	"strings"

	"github.com/yosekit/go-cawo/pkg/scheduler"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	LabelApp          = "app"
	LabelJobID        = "cawo.io/job-id"
	LabelJobType      = "cawo.io/job-type"
	LabelCawoRegion   = "cawo.io/region"
	AnnotationCarbon  = "cawo.io/carbon-intensity"
	AnnotationEstCO2  = "cawo.io/estimated-co2-kg"
	RegionNodeLabel   = "cawo.io/region"
	RegionTaintKey    = "cawo.io/region"
)

// JobPodName возвращает DNS-safe имя Pod (префикс + короткий суффикс от UUID).
func JobPodName(jobID string) string {
	suffix := jobID
	if len(suffix) > 8 {
		suffix = suffix[:8]
	}
	suffix = strings.ToLower(suffix)
	return fmt.Sprintf("cawo-job-%s", suffix)
}

func relaxK8SNodeSelector() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("CAWO_K8S_RELAX_NODE_SELECTOR")))
	return v == "1" || v == "true" || v == "yes"
}

// CreateJobPod собирает спецификацию Pod: лейблы, ресурсы, выбор ноды по региону и toleration под taint региональных нод.
// При CAWO_K8S_RELAX_NODE_SELECTOR=true — без nodeSelector/toleration (однонодовый/демо кластер без лейблов cawo.io/region).
// ownerReferences связывает Pod с CAWOJob (удаление CR по policy может удалить Pod).
func CreateJobPod(job *scheduler.Job, region, namespace string, ownerReferences []metav1.OwnerReference) (*corev1.Pod, error) {
	if job == nil {
		return nil, fmt.Errorf("job is nil")
	}
	if strings.TrimSpace(namespace) == "" {
		return nil, fmt.Errorf("namespace is required")
	}
	if strings.TrimSpace(region) == "" {
		return nil, fmt.Errorf("region is required")
	}
	image := strings.TrimSpace(job.ContainerImage)
	if image == "" {
		return nil, fmt.Errorf("job.ContainerImage is required for Kubernetes workload")
	}

	// millicores: "1000m" == 1 CPU; целое "1000" без суффикса — целые ядра ×1000 (сломает планирование).
	cpuQty := resource.MustParse(fmt.Sprintf("%dm", job.Resources.CPU*1000))
	memQty := resource.MustParse(fmt.Sprintf("%dMi", job.Resources.RAMMB))

	om := metav1.ObjectMeta{
			Name:      JobPodName(job.ID),
			Namespace: namespace,
			Labels: map[string]string{
				LabelApp:        "cawo",
				LabelJobID:      job.ID,
				LabelJobType:    string(job.Type),
				LabelCawoRegion: region,
			},
			Annotations: map[string]string{
				AnnotationCarbon: fmt.Sprintf("%.2f", job.CarbonIntensity),
				AnnotationEstCO2: fmt.Sprintf("%.6f", job.EstimatedCO2KG),
			},
	}
	if len(ownerReferences) > 0 {
		om.OwnerReferences = ownerReferences
	}
	relax := relaxK8SNodeSelector()
	var nodeSel map[string]string
	var tols []corev1.Toleration
	if !relax {
		nodeSel = map[string]string{RegionNodeLabel: region}
		tols = []corev1.Toleration{{
			Key:      RegionTaintKey,
			Operator: corev1.TolerationOpEqual,
			Value:    region,
			Effect:   corev1.TaintEffectNoSchedule,
		}}
	}

	pod := &corev1.Pod{
		ObjectMeta: om,
		Spec: corev1.PodSpec{
			RestartPolicy:  corev1.RestartPolicyNever,
			NodeSelector:   nodeSel,
			Tolerations:    tols,
			Containers: []corev1.Container{
				{
					Name:    "job",
					Image:   image,
					Command: append([]string(nil), job.Command...),
					Env:     envFromMap(job.Environment),
					Resources: corev1.ResourceRequirements{
						Requests: corev1.ResourceList{
							corev1.ResourceCPU:    cpuQty,
							corev1.ResourceMemory: memQty,
						},
						Limits: corev1.ResourceList{
							corev1.ResourceCPU:    cpuQty,
							corev1.ResourceMemory: memQty,
						},
					},
				},
			},
		},
	}
	return pod, nil
}

func envFromMap(m map[string]string) []corev1.EnvVar {
	if len(m) == 0 {
		return nil
	}
	out := make([]corev1.EnvVar, 0, len(m))
	for k, v := range m {
		out = append(out, corev1.EnvVar{Name: k, Value: v})
	}
	return out
}
