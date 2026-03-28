package api

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yosekit/go-cawo/pkg/metrics"
	"github.com/yosekit/go-cawo/pkg/regions"
	"github.com/yosekit/go-cawo/pkg/scheduler"
	"github.com/yosekit/go-cawo/pkg/storage"
)

type Handler struct {
	storage   storage.Storage
	scheduler *scheduler.Scheduler
	metrics   *metrics.Metrics
}

func NewHandler(storage storage.Storage, scheduler *scheduler.Scheduler, m *metrics.Metrics) *Handler {
	return &Handler{
		storage:   storage,
		scheduler: scheduler,
		metrics:   m,
	}
}

func (h *Handler) CreateJob(c *gin.Context) {
	var req CreateJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	job := scheduler.NewJob(req.Name, req.Type, req.Resources, req.DurationMinutes)
	job.Constraints = req.Constraints
	if req.SchedulingStrategy != "" {
		job.SchedulingStrategy = scheduler.NormalizeSchedulingStrategy(req.SchedulingStrategy)
	}

	if err := h.scheduler.ScheduleJob(job); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "scheduling_failed",
			Message: err.Error(),
		})
		return
	}

	if err := h.storage.CreateJob(job); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "storage_failed",
			Message: err.Error(),
		})
		return
	}

	if h.metrics != nil {
		strategy := string(job.SchedulingStrategy)
		if strategy == "" {
			strategy = string(scheduler.StrategyGreenest)
		}
		h.metrics.JobCreated(string(job.Type), job.ScheduledRegion, strategy)
	}

	regionInfo, exists := regions.GetRegion(job.ScheduledRegion)
	regionName := job.ScheduledRegion
	if exists {
		regionName = regionInfo.Name
	}

	recommendation, _ := h.scheduler.RecommendRegion(job)
	avgCarbon := 0.0
	if recommendation != nil {
		avgCarbon = recommendation.AverageCO2
	}

	reason := "Scheduled to region with lowest carbon intensity"
	if recommendation != nil && recommendation.BestRegion != nil {
		reason = recommendation.BestRegion.Reason
	}

	c.JSON(http.StatusCreated, CreateJobResponse{
		JobID:                 job.ID,
		RecommendedRegion:     job.ScheduledRegion,
		RecommendedRegionName: regionName,
		CurrentCarbon:         job.CarbonIntensity,
		AverageCarbon:         avgCarbon,
		PotentialSavingsKG:    job.SavedCO2KG,
		Reason:                reason,
	})
}

func (h *Handler) GetJob(c *gin.Context) {
	id := c.Param("id")

	job, err := h.storage.GetJob(id)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "job_not_found",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, JobResponse{Job: job})
}

func (h *Handler) ListJobs(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	if limit > 100 {
		limit = 100
	}
	if limit < 1 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	jobs, err := h.storage.ListJobs(limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "storage_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, ListJobsResponse{
		Jobs:   jobs,
		Total:  len(jobs),
		Limit:  limit,
		Offset: offset,
	})
}

func (h *Handler) DeleteJob(c *gin.Context) {
	id := c.Param("id")

	if err := h.storage.DeleteJob(id); err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "job_not_found",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "job deleted"})
}

func (h *Handler) GetRecommendations(c *gin.Context) {
	var req RecommendationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	job := scheduler.NewJob("recommendation-query", scheduler.JobTypeBatch, req.Resources, req.DurationMinutes)
	job.Constraints = req.Constraints
	if req.SchedulingStrategy != "" {
		job.SchedulingStrategy = scheduler.NormalizeSchedulingStrategy(req.SchedulingStrategy)
	}

	recommendation, err := h.scheduler.RecommendRegion(job)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "recommendation_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, recommendation)
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{
		Status:    "healthy",
		Version:   "1.0.0",
		Timestamp: time.Now().Format(time.RFC3339),
	})
}

func (h *Handler) GetStats(c *gin.Context) {
	stats, err := h.storage.GetStats()
	if err != nil {
		log.Printf("GetStats: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "stats_failed",
			Message: err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, stats)
}
