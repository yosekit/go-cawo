package storage

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/yosekit/go-cawo/pkg/scheduler"
)

// Storage интерфейс определяет методы для работы с хранилищем задач
type Storage interface {
	// Базовые операции с задачами
	CreateJob(job *scheduler.Job) error
	GetJob(id string) (*scheduler.Job, error)
	UpdateJob(job *scheduler.Job) error
	DeleteJob(id string) error

	// Листинг задач
	ListJobs(limit, offset int) ([]*scheduler.Job, error)
	GetActiveJobs() ([]*scheduler.Job, error)
	GetJobsByRegion(region string) ([]*scheduler.Job, error)

	// История задач
	GetJobHistory(jobID string) ([]JobHistory, error)

	// Кэш углеродной интенсивности
	GetCarbonCache(region string) (*CarbonCacheEntry, error)
	SetCarbonCache(entry *CarbonCacheEntry) error
	CleanupExpiredCache() error

	// Статистика
	GetStats() (*Stats, error)
	RefreshDashboardStats() error

	// Закрытие соединения
	Close() error
}

// JobHistory представляет запись в истории изменений задачи
type JobHistory struct {
	ID        int                    `json:"id"`
	JobID     string                 `json:"job_id"`
	Status    string                 `json:"status"`
	ChangedAt time.Time              `json:"changed_at"`
	Metadata  map[string]interface{} `json:"metadata"`
}

// CarbonCacheEntry представляет запись в кэше углеродной интенсивности
type CarbonCacheEntry struct {
	Region          string    `json:"region"`
	CarbonIntensity float64   `json:"carbon_intensity"`
	UpdatedAt       time.Time `json:"updated_at"`
	Source          string    `json:"source"` // api, mock, fallback
	ExpiryAt        time.Time `json:"expiry_at"`
}

// Stats представляет статистику по задачам
type Stats struct {
	TotalJobs          int64              `json:"total_jobs"`
	ActiveJobs         int64              `json:"active_jobs"`
	CompletedJobs      int64              `json:"completed_jobs"`
	FailedJobs         int64              `json:"failed_jobs"`
	TotalCO2SavedKG    float64            `json:"total_co2_saved_kg"`
	AvgCarbonIntensity float64            `json:"avg_carbon_intensity"`
	JobsByRegion       map[string]int64   `json:"jobs_by_region"`
	CarbonByRegion     map[string]float64 `json:"carbon_by_region"`
}

// Ошибки хранилища
var (
	ErrJobNotFound = errors.New("job not found")
	ErrCacheMiss   = errors.New("cache miss")
)

// NewStorage открывает PostgreSQL по lib/pq DSN (host=... port=... user=... password=... dbname=... sslmode=...).
func NewStorage(dsn string) (Storage, error) {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return nil, fmt.Errorf("empty PostgreSQL DSN")
	}
	return NewPostgresStorage(dsn)
}
