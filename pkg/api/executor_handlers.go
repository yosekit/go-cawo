package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yosekit/go-cawo/pkg/executor"
	"github.com/yosekit/go-cawo/pkg/scheduler"
)

type ExecutorHandler struct {
	handler  *Handler
	executor *executor.Executor
}

func NewExecutorHandler(handler *Handler, executor *executor.Executor) *ExecutorHandler {
	return &ExecutorHandler{
		handler:  handler,
		executor: executor,
	}
}

// ExecuteJob запускает выполнение задачи
func (h *ExecutorHandler) ExecuteJob(c *gin.Context) {
	jobID := c.Param("id")

	// Получаем задачу
	job, err := h.handler.storage.GetJob(jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "job_not_found",
			Message: err.Error(),
		})
		return
	}

	// Проверяем статус задачи
	if job.Status != scheduler.JobStatusScheduled {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_job_status",
			Message: "job must be in scheduled status to execute",
		})
		return
	}

	// Запускаем выполнение
	if err := h.executor.ExecuteJob(jobID); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "execution_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, ExecuteJobResponse{
		JobID:   jobID,
		Status:  "running",
		Message: "job execution started",
	})
}

// CancelJob отменяет выполнение задачи
func (h *ExecutorHandler) CancelJob(c *gin.Context) {
	jobID := c.Param("id")

	// Отменяем выполнение
	if err := h.executor.CancelJob(jobID); err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "cancellation_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, CancelJobResponse{
		JobID:   jobID,
		Status:  "cancelled",
		Message: "job execution cancelled",
	})
}

// GetJobLogs возвращает логи выполнения задачи
func (h *ExecutorHandler) GetJobLogs(c *gin.Context) {
	jobID := c.Param("id")

	// Получаем логи
	logs, err := h.executor.GetContainerLogs(jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "logs_not_found",
			Message: err.Error(),
		})
		return
	}

	// Конвертируем в строки
	logStrings := make([]string, len(logs))
	for i, log := range logs {
		logStrings[i] = log.Message
	}

	c.JSON(http.StatusOK, JobLogsResponse{
		JobID: jobID,
		Logs:  logStrings,
		Total: len(logStrings),
	})
}

// GetJobMetrics возвращает метрики выполнения задачи
func (h *ExecutorHandler) GetJobMetrics(c *gin.Context) {
	jobID := c.Param("id")

	// Получаем метрики
	metrics, err := h.executor.GetContainerMetrics(jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "metrics_not_found",
			Message: err.Error(),
		})
		return
	}

	// Получаем задачу для дополнительной информации
	job, err := h.handler.storage.GetJob(jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "job_not_found",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, JobMetricsResponse{
		JobID:           jobID,
		CPUPercent:      metrics.CPUPercent,
		MemoryUsageMB:   int(metrics.MemoryUsage / 1024 / 1024), // bytes to MB
		MemoryLimitMB:   int(metrics.MemoryLimit / 1024 / 1024), // bytes to MB
		NetworkRxBytes:  metrics.NetworkRxBytes,
		NetworkTxBytes:  metrics.NetworkTxBytes,
		ExecutionTimeMS: job.ExecutionTimeMS,
		EstimatedCO2KG:  job.EstimatedCO2KG,
		ActualCO2KG:     job.ActualCO2KG,
	})
}

// GetJobStatus возвращает расширенный статус задачи
func (h *ExecutorHandler) GetJobStatus(c *gin.Context) {
	jobID := c.Param("id")

	// Получаем задачу
	job, err := h.handler.storage.GetJob(jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, ErrorResponse{
			Error:   "job_not_found",
			Message: err.Error(),
		})
		return
	}

	// Если задача выполняется, получаем дополнительную информацию
	if job.Status == scheduler.JobStatusRunning {
		execution, err := h.executor.GetJobStatus(jobID)
		if err == nil {
			// Добавляем информацию о контейнере
			c.JSON(http.StatusOK, gin.H{
				"job": job,
				"execution": gin.H{
					"container_id":    execution.ContainerID,
					"started_at":      execution.StartedAt,
					"region":          execution.Region.Code,
					"carbon_intensity": execution.Region.CarbonIntensity,
				},
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"job": job})
}

// ListActiveJobs возвращает список активных задач
func (h *ExecutorHandler) ListActiveJobs(c *gin.Context) {
	activeJobs := h.executor.GetActiveJobs()
	
	jobs := make([]*scheduler.Job, len(activeJobs))
	for i, jobID := range activeJobs {
		job, err := h.handler.storage.GetJob(jobID)
		if err == nil {
			jobs[i] = job
		}
	}

	c.JSON(http.StatusOK, ListJobsResponse{
		Jobs:  jobs,
		Total: len(jobs),
	})
}

// HealthWithExecutor возвращает статус здоровья с проверкой executor
func (h *ExecutorHandler) HealthWithExecutor(c *gin.Context) {
	// TODO: добавить проверку состояния executor
	c.JSON(http.StatusOK, HealthResponse{
		Status:    "healthy",
		Version:   "1.0.0",
		Timestamp: "TODO",
	})
}