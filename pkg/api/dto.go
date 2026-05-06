package api

import "github.com/yosekit/go-cawo/pkg/scheduler"

type CreateJobRequest struct {
	Name               string                       `json:"name" binding:"required"`
	Type               scheduler.JobType            `json:"type" binding:"required"`
	Resources          scheduler.Resources        `json:"resources" binding:"required"`
	DurationMinutes    int                        `json:"duration_minutes" binding:"required,min=1"`
	Constraints        *scheduler.Constraints     `json:"constraints,omitempty"`
	SchedulingStrategy scheduler.SchedulingStrategy `json:"scheduling_strategy,omitempty"`
	// Для маршрута в Kubernetes (CAWOJob → Pod). Если пусто — busybox + sleep на duration.
	ContainerImage   string            `json:"container_image,omitempty"`
	ContainerCommand []string          `json:"container_command,omitempty"`
	Environment      map[string]string `json:"environment,omitempty"`
}

type CreateJobResponse struct {
	JobID                 string  `json:"job_id"`
	RecommendedRegion     string  `json:"recommended_region"`
	RecommendedRegionName string  `json:"recommended_region_name"`
	CurrentCarbon         float64 `json:"current_carbon"`
	AverageCarbon         float64 `json:"average_carbon"`
	PotentialSavingsKG    float64 `json:"potential_savings_kg"`
	Reason                string  `json:"reason"`
	// CAWOJob.metadata.name, если API-сервер создал CR (Kubernetes включён и клиент к кластеру есть).
	CawoJobName      string `json:"cawo_job_name,omitempty"`
	KubernetesSynced bool   `json:"kubernetes_synced,omitempty"`
}

type JobResponse struct {
	*scheduler.Job
}

type ListJobsResponse struct {
	Jobs   []*scheduler.Job `json:"jobs"`
	Total  int              `json:"total"`
	Limit  int              `json:"limit"`
	Offset int              `json:"offset"`
}

type RecommendationRequest struct {
	Resources            scheduler.Resources          `json:"resources" binding:"required"`
	DurationMinutes      int                          `json:"duration_minutes" binding:"required,min=1"`
	Constraints          *scheduler.Constraints       `json:"constraints,omitempty"`
	SchedulingStrategy   scheduler.SchedulingStrategy `json:"scheduling_strategy,omitempty"`
	ContainerImage   string                 `json:"container_image,omitempty"`
	ContainerCommand []string               `json:"container_command,omitempty"`
	AutoStart        bool                   `json:"auto_start,omitempty"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

type HealthResponse struct {
	Status    string `json:"status"`
	Version   string `json:"version"`
	Timestamp string `json:"timestamp"`
}

type ExecuteJobRequest struct {
	Region string `json:"region,omitempty"`
}

type ExecuteJobResponse struct {
	JobID       string `json:"job_id"`
	ContainerID string `json:"container_id,omitempty"`
	Status      string `json:"status"`
	Message     string `json:"message"`
}

type CancelJobResponse struct {
	JobID   string `json:"job_id"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

type JobLogsResponse struct {
	JobID string   `json:"job_id"`
	Logs  []string `json:"logs"`
	Total int      `json:"total"`
}

type JobMetricsResponse struct {
	JobID           string  `json:"job_id"`
	CPUPercent      float64 `json:"cpu_percent"`
	MemoryUsageMB   int     `json:"memory_usage_mb"`
	MemoryLimitMB   int     `json:"memory_limit_mb"`
	NetworkRxBytes  int64   `json:"network_rx_bytes"`
	NetworkTxBytes  int64   `json:"network_tx_bytes"`
	ExecutionTimeMS int64   `json:"execution_time_ms"`
	EstimatedCO2KG  float64 `json:"estimated_co2_kg"`
	ActualCO2KG     float64 `json:"actual_co2_kg,omitempty"`
}

// --- Kubernetes / CAWOJob UI API ---

type K8sMetaResponse struct {
	Enabled          bool   `json:"enabled"`
	Namespace        string `json:"namespace"`
	Connected        bool   `json:"connected"`
	ClusterVersion   string `json:"cluster_version,omitempty"`
	Error            string `json:"error,omitempty"`
}

type CAWOJobSummaryDTO struct {
	Namespace       string `json:"namespace"`
	Name            string `json:"name"`
	UID             string `json:"uid"`
	Generation      int64  `json:"generation"`
	Phase           string `json:"phase"`
	ScheduledRegion string `json:"scheduled_region"`
	Message         string `json:"message,omitempty"`
	SpecName        string `json:"spec_name"`
	ContainerImage  string `json:"container_image"`
	Type            string `json:"type"`
	PodName         string `json:"pod_name"`
	// ID задачи в БД (вкладка Jobs), если CAWOJob создан через POST /api/v1/jobs.
	AppJobID string `json:"app_job_id,omitempty"`
}

type PodSummaryDTO struct {
	Namespace        string `json:"namespace"`
	Name             string `json:"name"`
	Phase            string `json:"phase"`
	PodIP            string `json:"pod_ip"`
	Region           string `json:"region"`
	JobID            string `json:"job_id"`
	ContainerImage   string `json:"container_image,omitempty"`
	Started          string `json:"started_at,omitempty"`
}

type CAWOJobSpecResourcesDTO struct {
	CPU    int `json:"cpu" binding:"required,min=1"`
	RamMB  int `json:"ramMB" binding:"required,min=1"`
	DiskMB int `json:"diskMB,omitempty"`
}

type CAWOJobSpecConstraintsDTO struct {
	MaxCarbonIntensity *float64 `json:"maxCarbonIntensity,omitempty"`
	PreferredRegions   []string `json:"preferredRegions,omitempty"`
	ExcludedRegions    []string `json:"excludedRegions,omitempty"`
	MaxLatencyMS       *int     `json:"maxLatencyMS,omitempty"`
}

type CAWOJobSpecDTO struct {
	Name             string                   `json:"name" binding:"required"`
	Type             string                   `json:"type" binding:"required"`
	Resources        CAWOJobSpecResourcesDTO  `json:"resources" binding:"required"`
	DurationMinutes  int                      `json:"durationMinutes" binding:"required,min=1"`
	Constraints      *CAWOJobSpecConstraintsDTO `json:"constraints,omitempty"`
	ContainerImage   string                   `json:"containerImage" binding:"required"`
	Command          []string                 `json:"command,omitempty"`
	Environment      map[string]string        `json:"environment,omitempty"`
}

type CreateCAWOJobRequest struct {
	MetadataName string         `json:"metadata_name" binding:"required"`
	Spec         CAWOJobSpecDTO `json:"spec" binding:"required"`
}
