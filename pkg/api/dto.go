package api

import "github.com/yosekit/go-cawo/pkg/scheduler"

type CreateJobRequest struct {
	Name            string                `json:"name" binding:"required"`
	Type            scheduler.JobType     `json:"type" binding:"required"`
	Resources       scheduler.Resources   `json:"resources" binding:"required"`
	DurationMinutes int                   `json:"duration_minutes" binding:"required,min=1"`
	Constraints     *scheduler.Constraints `json:"constraints,omitempty"`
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
	Resources       scheduler.Resources    `json:"resources" binding:"required"`
	DurationMinutes int                    `json:"duration_minutes" binding:"required,min=1"`
	Constraints     *scheduler.Constraints `json:"constraints,omitempty"`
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
