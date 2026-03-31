package orchestrator

// PodPhase — упрощённое состояние Pod для API/логики без привязки к конкретной версии client-go.
type PodPhase string

const (
	PodPhasePending   PodPhase = "Pending"
	PodPhaseRunning   PodPhase = "Running"
	PodPhaseSucceeded PodPhase = "Succeeded"
	PodPhaseFailed    PodPhase = "Failed"
	PodPhaseUnknown   PodPhase = "Unknown"
)

// PodStatus — агрегированный статус Pod (удобнее, чем таскать corev1.Pod целиком наружу).
type PodStatus struct {
	Name      string
	Namespace string
	Phase     PodPhase
	PodIP     string
	Message   string
	Reason    string
}
