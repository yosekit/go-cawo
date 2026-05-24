package api

import (
	"fmt"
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
	// k8s не nil, если CAWO_K8S_ENABLED и клиент к кластеру успешно создан.
	k8s *K8sRuntime
	// k8sDesired — в конфиге включён Kubernetes (пользователь ожидает CAWOJob).
	k8sDesired bool
	// requireK8sCR — без клиента к кластеру CreateJob не допускается.
	requireK8sCR bool
	// demoLimits — ограничения публичного demo-стенда (см. demo_limits.go).
	demoLimits DemoLimits
}

func NewHandler(storage storage.Storage, scheduler *scheduler.Scheduler, m *metrics.Metrics, k8s *K8sRuntime, k8sDesired, requireK8sCR bool, demo DemoLimits) *Handler {
	return &Handler{
		storage:      storage,
		scheduler:    scheduler,
		metrics:      m,
		k8s:          k8s,
		k8sDesired:   k8sDesired,
		requireK8sCR: requireK8sCR,
		demoLimits:   demo,
	}
}

func (h *Handler) activeJobCount() int {
	if h == nil || h.storage == nil {
		return 0
	}
	st, err := h.storage.GetStats()
	if err != nil {
		return 0
	}
	return int(st.ActiveJobs)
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

	if h != nil && h.requireK8sCR && h.k8s == nil {
		log.Printf("cawo: CreateJob rejected: CAWO_REQUIRE_K8S_FOR_JOBS set but Kubernetes client is not available")
		c.JSON(http.StatusServiceUnavailable, ErrorResponse{
			Error:   "kubernetes_unavailable",
			Message: "требуется рабочий kubeconfig (CAWO_K8S_ENABLED и доступ к API-серверу кластера); см. логи сервера",
		})
		return
	}

	if err := h.demoLimits.ValidateCreateJob(&req, h.activeJobCount()); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "demo_limit_exceeded", Message: err.Error()})
		return
	}

	job := scheduler.NewJob(req.Name, req.Type, req.Resources, req.DurationMinutes)
	job.Constraints = req.Constraints
	if req.SchedulingStrategy != "" {
		job.SchedulingStrategy = scheduler.NormalizeSchedulingStrategy(req.SchedulingStrategy)
	}
	if len(req.Environment) > 0 {
		job.Environment = req.Environment
	} else {
		job.Environment = make(map[string]string)
	}
	if req.ContainerImage != "" {
		job.ContainerImage = req.ContainerImage
	} else {
		job.ContainerImage = "busybox:1.36"
	}
	if len(req.ContainerCommand) > 0 {
		job.Command = append([]string(nil), req.ContainerCommand...)
	} else {
		job.Command = []string{
			"sh", "-c",
			fmt.Sprintf("echo cawo && sleep %d", max(30, job.DurationMinutes*60)),
		}
	}

	if err := h.scheduler.ScheduleJob(job); err != nil {
		log.Printf("cawo: CreateJob scheduling_failed name=%q: %v", req.Name, err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "scheduling_failed",
			Message: err.Error(),
		})
		return
	}
	log.Printf("cawo: CreateJob id=%s name=%q region=%s (scheduled in API)", job.ID, job.Name, job.ScheduledRegion)

	if err := h.storage.CreateJob(job); err != nil {
		log.Printf("cawo: CreateJob storage_failed id=%s: %v", job.ID, err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "storage_failed",
			Message: err.Error(),
		})
		return
	}

	cawoName, k8sErr := h.createCAWOJobForApp(c.Request.Context(), job)
	if k8sErr != nil {
		_ = h.storage.DeleteJob(job.ID)
		log.Printf("cawo: CreateJob CAWOJob create failed id=%s: %v", job.ID, k8sErr)
		c.JSON(http.StatusBadGateway, ErrorResponse{
			Error:   "kubernetes_cawo_job_failed",
			Message: k8sErr.Error(),
		})
		return
	}
	if cawoName != "" {
		log.Printf("cawo: CreateJob CAWOJob name=%q id=%s ns=%s (controller will create Pod)", cawoName, job.ID, h.k8s.DefaultNS)
	} else {
		if h.k8sDesired {
			log.Printf("cawo: CreateJob id=%s: Kubernetes enabled in config but API client is nil — no CAWOJob; fix kubeconfig / CAWO_KUBECONFIG", job.ID)
		} else {
			log.Printf("cawo: CreateJob id=%s: K8s API not enabled for server — only DB job (set CAWO_K8S_ENABLED=true to sync CAWOJob)", job.ID)
		}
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

	resp := CreateJobResponse{
		JobID:                 job.ID,
		RecommendedRegion:     job.ScheduledRegion,
		RecommendedRegionName: regionName,
		CurrentCarbon:         job.CarbonIntensity,
		AverageCarbon:         avgCarbon,
		PotentialSavingsKG:    job.SavedCO2KG,
		Reason:                reason,
	}
	if cawoName != "" {
		resp.CawoJobName = cawoName
		resp.KubernetesSynced = true
	}
	c.JSON(http.StatusCreated, resp)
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

	if err := h.deleteCAWOJobForApp(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusBadGateway, ErrorResponse{
			Error:   "kubernetes_delete_failed",
			Message: err.Error(),
		})
		return
	}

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

	if err := h.demoLimits.ValidateRecommendation(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "demo_limit_exceeded", Message: err.Error()})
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
