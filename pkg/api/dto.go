package api

import "github.com/yosekit/go-cawo/pkg/scheduler"

type CreateJobRequest struct {
	Name               string                      `json:"name" binding:"required"`
	Type               scheduler.JobType           `json:"type" binding:"required"`
	Resources          scheduler.Resources       `json:"resources" binding:"required"`
	DurationMinutes    int                       `json:"duration_minutes" binding:"required,min=1"`
	Constraints        *scheduler.Constraints    `json:"constraints,omitempty"`
	SchedulingStrategy scheduler.SchedulingStrategy `json:"scheduling_strategy,omitempty"`
}

type CreateJobResponse struct {
	JobID                 string  `json:"job_id"`
	RecommendedRegion     string  `json:"recommended_region"`
	RecommendedRegionName string  `json:"recommended_region_name"`
	CurrentCarbon         float64 `json:"current_carbon"`
	AverageCarbon         float64 `json:"average_carbon"`
	PotentialSavingsKG    float64 `json:"potential_savings_kg"`
	Reason                string  `json:"reason"`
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
