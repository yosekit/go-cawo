package scheduler

import (
	"time"

	"github.com/google/uuid"
)

type JobType string

const (
	JobTypeBatch       JobType = "batch"
	JobTypeRealTime    JobType = "realtime"
	JobTypeInteractive JobType = "interactive"
)

type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"   // Создан, ждет планирования
	JobStatusScheduled JobStatus = "scheduled" // Запланирован в регион
	JobStatusQueued    JobStatus = "queued"    // В очереди на выполнение
	JobStatusRunning   JobStatus = "running"   // Выполняется
	JobStatusCompleted JobStatus = "completed" // Успешно завершен
	JobStatusFailed    JobStatus = "failed"    // Ошибка выполнения
	JobStatusCancelled JobStatus = "cancelled" // Отменен пользователем
	JobStatusTimeout   JobStatus = "timeout"   // Превышено время выполнения
)

type Resources struct {
	CPU   int `json:"cpu"`
	RAMMB int `json:"ram_mb"`
}

type Constraints struct {
	MaxCarbonIntensity *float64 `json:"max_carbon_intensity,omitempty"`
	PreferredRegions   []string `json:"preferred_regions,omitempty"`
	ExcludedRegions    []string `json:"excluded_regions,omitempty"`
	MaxLatencyMS       *int     `json:"max_latency_ms,omitempty"`
}

type Job struct {
	ID              string       `json:"id"`
	Name            string       `json:"name"`
	Type            JobType      `json:"type"`
	Status          JobStatus    `json:"status"`
	Resources       Resources    `json:"resources"`
	DurationMinutes int          `json:"duration_minutes"`
	Constraints     *Constraints `json:"constraints,omitempty"`
	ScheduledRegion string       `json:"scheduled_region,omitempty"`
	ActualRegion    string       `json:"actual_region,omitempty"`
	CarbonIntensity float64      `json:"carbon_intensity,omitempty"`
	EstimatedCO2KG  float64      `json:"estimated_co2_kg,omitempty"`
	ActualCO2KG     float64      `json:"actual_co2_kg,omitempty"`
	SavedCO2KG      float64      `json:"saved_co2_kg,omitempty"`

	// Поля для выполнения
	ContainerID      string   `json:"container_id,omitempty"`
	ContainerImage   string   `json:"container_image,omitempty"`
	ContainerCommand []string `json:"container_command,omitempty"`
	ExecutionTimeMS  int64    `json:"execution_time_ms,omitempty"`
	CPUUsagePercent  float64  `json:"cpu_usage_percent,omitempty"`
	MemoryUsageMB    int      `json:"memory_usage_mb,omitempty"`

	CreatedAt    time.Time  `json:"created_at"`
	ScheduledAt  *time.Time `json:"scheduled_at,omitempty"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	ErrorMessage string     `json:"error_message,omitempty"`
}

func NewJob(name string, jobType JobType, resources Resources, durationMinutes int) *Job {
	return &Job{
		ID:              uuid.New().String(),
		Name:            name,
		Type:            jobType,
		Status:          JobStatusPending,
		Resources:       resources,
		DurationMinutes: durationMinutes,
		CreatedAt:       time.Now(),
	}
}

func (j *Job) CanSchedule() bool {
	return j.Status == JobStatusPending
}

func (j *Job) MarkScheduled(region string, carbonIntensity float64) {
	now := time.Now()
	j.Status = JobStatusScheduled
	j.ScheduledRegion = region
	j.ActualRegion = region
	j.CarbonIntensity = carbonIntensity
	j.ScheduledAt = &now
	j.EstimatedCO2KG = j.CalculateCO2(carbonIntensity)
}

func (j *Job) MarkQueued() {
	j.Status = JobStatusQueued
}

func (j *Job) MarkRunning() {
	now := time.Now()
	j.Status = JobStatusRunning
	j.StartedAt = &now
}

func (j *Job) MarkCompleted(actualCarbonIntensity float64) {
	now := time.Now()
	j.Status = JobStatusCompleted
	j.CompletedAt = &now

	// Рассчитываем фактическое время выполнения
	if j.StartedAt != nil {
		j.ExecutionTimeMS = int64(j.CompletedAt.Sub(*j.StartedAt).Milliseconds())
	}

	j.ActualCO2KG = j.CalculateCO2(actualCarbonIntensity)
	j.SavedCO2KG = j.EstimatedCO2KG - j.ActualCO2KG
}

func (j *Job) MarkFailed(errorMsg string) {
	now := time.Now()
	j.Status = JobStatusFailed
	j.CompletedAt = &now
	j.ErrorMessage = errorMsg

	// Рассчитываем фактическое время выполнения
	if j.StartedAt != nil {
		j.ExecutionTimeMS = int64(j.CompletedAt.Sub(*j.StartedAt).Milliseconds())
	}
}

func (j *Job) MarkCancelled() {
	now := time.Now()
	j.Status = JobStatusCancelled
	j.CompletedAt = &now

	// Рассчитываем фактическое время выполнения
	if j.StartedAt != nil {
		j.ExecutionTimeMS = int64(j.CompletedAt.Sub(*j.StartedAt).Milliseconds())
	}
}

func (j *Job) MarkTimeout() {
	now := time.Now()
	j.Status = JobStatusTimeout
	j.CompletedAt = &now
	j.ErrorMessage = "Job execution timeout"

	// Рассчитываем фактическое время выполнения
	if j.StartedAt != nil {
		j.ExecutionTimeMS = int64(j.CompletedAt.Sub(*j.StartedAt).Milliseconds())
	}
}

func (j *Job) CalculateCO2(carbonIntensity float64) float64 {
	powerKW := float64(j.Resources.CPU) * 0.1
	durationHours := float64(j.DurationMinutes) / 60.0
	energyKWh := powerKW * durationHours
	co2KG := (energyKWh * carbonIntensity) / 1000.0
	return co2KG
}

// UpdateMetrics обновляет метрики выполнения
func (j *Job) UpdateMetrics(cpuPercent float64, memoryMB int) {
	j.CPUUsagePercent = cpuPercent
	j.MemoryUsageMB = memoryMB
}

// SetContainerInfo устанавливает информацию о контейнере
func (j *Job) SetContainerInfo(containerID string, image string, command []string) {
	j.ContainerID = containerID
	j.ContainerImage = image
	j.ContainerCommand = command
}
