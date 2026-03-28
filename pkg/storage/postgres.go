package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/lib/pq"
	"github.com/yosekit/go-cawo/pkg/scheduler"
)

// PostgresStorage реализует Storage интерфейс для PostgreSQL
type PostgresStorage struct {
	db *sql.DB
}

// NewPostgresStorage создает новый PostgreSQL storage
func NewPostgresStorage(dsn string) (*PostgresStorage, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Настройка connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	// Проверка подключения
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PostgresStorage{db: db}, nil
}

// Close закрывает соединение с базой данных
func (s *PostgresStorage) Close() error {
	return s.db.Close()
}

// CreateJob создает новую задачу в базе данных
func (s *PostgresStorage) CreateJob(job *scheduler.Job) error {
	query := `
		INSERT INTO jobs (
			id, name, type, status,
			cpu_cores, ram_mb, disk_mb,
			container_image, command, environment, volumes,
			scheduled_region, actual_region, carbon_intensity,
			estimated_co2_kg, saved_co2_kg,
			created_at, scheduled_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
	`

	// Сериализация массивов и JSON
	// commandJSON, _ := json.Marshal(job.Command)
	envJSON, _ := json.Marshal(job.Environment)
	volumesJSON, _ := json.Marshal(job.Volumes)

	_, err := s.db.Exec(query,
		job.ID,
		job.Name,
		string(job.Type),
		string(job.Status),
		job.Resources.CPU,
		job.Resources.RAMMB,
		job.Resources.DiskMB,
		job.ContainerImage,
		pq.Array(job.Command),
		envJSON,
		volumesJSON,
		job.ScheduledRegion,
		job.ActualRegion,
		job.CarbonIntensity,
		job.EstimatedCO2KG,
		job.SavedCO2KG,
		job.CreatedAt,
		job.ScheduledAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create job: %w", err)
	}

	return nil
}

// GetJob возвращает задачу по ID
func (s *PostgresStorage) GetJob(id string) (*scheduler.Job, error) {
	query := `
		SELECT 
			id, name, type, status,
			cpu_cores, ram_mb, disk_mb,
			container_image, command, environment, volumes,
			scheduled_region, actual_region, carbon_intensity,
			estimated_co2_kg, saved_co2_kg, execution_time_ms,
			created_at, scheduled_at, started_at, completed_at,
			exit_code, error_message, logs, metadata
		FROM jobs 
		WHERE id = $1
	`

	var job scheduler.Job
	var (
		jobType, jobStatus                 string
		command                            []string
		envJSON, volumesJSON, metadataJSON []byte
		startedAt, completedAt             sql.NullTime
		exitCode                           sql.NullInt32
		errorMessage, logs                 sql.NullString
		executionTime                      sql.NullInt64
	)

	err := s.db.QueryRow(query, id).Scan(
		&job.ID,
		&job.Name,
		&jobType,
		&jobStatus,
		&job.Resources.CPU,
		&job.Resources.RAMMB,
		&job.Resources.DiskMB,
		&job.ContainerImage,
		pq.Array(&command),
		&envJSON,
		&volumesJSON,
		&job.ScheduledRegion,
		&job.ActualRegion,
		&job.CarbonIntensity,
		&job.EstimatedCO2KG,
		&job.SavedCO2KG,
		&executionTime,
		&job.CreatedAt,
		&job.ScheduledAt,
		&startedAt,
		&completedAt,
		&exitCode,
		&errorMessage,
		&logs,
		&metadataJSON,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrJobNotFound
		}
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	// Конвертация типов
	job.Type = scheduler.JobType(jobType)
	job.Status = scheduler.JobStatus(jobStatus)
	job.Command = command

	// Десериализация JSON
	if len(envJSON) > 0 {
		json.Unmarshal(envJSON, &job.Environment)
	}
	if len(volumesJSON) > 0 {
		json.Unmarshal(volumesJSON, &job.Volumes)
	}
	if len(metadataJSON) > 0 {
		json.Unmarshal(metadataJSON, &job.Metadata)
	}

	// Обработка nullable полей
	if startedAt.Valid {
		job.StartedAt = &startedAt.Time
	}
	if completedAt.Valid {
		job.CompletedAt = &completedAt.Time
	}
	if exitCode.Valid {
		job.ExitCode = int(exitCode.Int32)
	}
	if errorMessage.Valid {
		job.ErrorMessage = errorMessage.String
	}
	if logs.Valid {
		job.Logs = logs.String
	}
	if executionTime.Valid {
		job.ExecutionTimeMS = executionTime.Int64
	}

	return &job, nil
}

// UpdateJob обновляет задачу
func (s *PostgresStorage) UpdateJob(job *scheduler.Job) error {
	query := `
		UPDATE jobs SET
			status = $2,
			actual_region = $3,
			started_at = $4,
			completed_at = $5,
			exit_code = $6,
			error_message = $7,
			logs = $8,
			execution_time_ms = $9,
			saved_co2_kg = $10,
			metadata = $11
		WHERE id = $1
	`

	var startedAt, completedAt interface{}
	if job.StartedAt != nil {
		startedAt = *job.StartedAt
	} else {
		startedAt = nil
	}
	if job.CompletedAt != nil {
		completedAt = *job.CompletedAt
	} else {
		completedAt = nil
	}

	metadataJSON, _ := json.Marshal(job.Metadata)

	_, err := s.db.Exec(query,
		job.ID,
		string(job.Status),
		job.ActualRegion,
		startedAt,
		completedAt,
		job.ExitCode,
		job.ErrorMessage,
		job.Logs,
		job.ExecutionTimeMS,
		job.SavedCO2KG,
		metadataJSON,
	)

	if err != nil {
		return fmt.Errorf("failed to update job: %w", err)
	}

	return nil
}

// DeleteJob удаляет задачу
func (s *PostgresStorage) DeleteJob(id string) error {
	query := `DELETE FROM jobs WHERE id = $1`

	result, err := s.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete job: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return ErrJobNotFound
	}

	return nil
}

// ListJobs возвращает список задач с пагинацией
func (s *PostgresStorage) ListJobs(limit, offset int) ([]*scheduler.Job, error) {
	query := `
		SELECT id, name, type, status, scheduled_region, 
		       carbon_intensity, created_at, scheduled_at
		FROM jobs 
		ORDER BY created_at DESC 
		LIMIT $1 OFFSET $2
	`

	rows, err := s.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list jobs: %w", err)
	}
	defer rows.Close()

	var jobs []*scheduler.Job
	for rows.Next() {
		var job scheduler.Job
		var jobType, jobStatus string

		err := rows.Scan(
			&job.ID,
			&job.Name,
			&jobType,
			&jobStatus,
			&job.ScheduledRegion,
			&job.CarbonIntensity,
			&job.CreatedAt,
			&job.ScheduledAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job: %w", err)
		}

		job.Type = scheduler.JobType(jobType)
		job.Status = scheduler.JobStatus(jobStatus)
		jobs = append(jobs, &job)
	}

	return jobs, nil
}

// GetActiveJobs возвращает активные задачи
func (s *PostgresStorage) GetActiveJobs() ([]*scheduler.Job, error) {
	query := `
		SELECT id, name, type, status, scheduled_region, 
		       carbon_intensity, created_at, scheduled_at
		FROM jobs 
		WHERE status IN ('scheduled', 'running')
		ORDER BY scheduled_at ASC
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get active jobs: %w", err)
	}
	defer rows.Close()

	var jobs []*scheduler.Job
	for rows.Next() {
		var job scheduler.Job
		var jobType, jobStatus string

		err := rows.Scan(
			&job.ID,
			&job.Name,
			&jobType,
			&jobStatus,
			&job.ScheduledRegion,
			&job.CarbonIntensity,
			&job.CreatedAt,
			&job.ScheduledAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job: %w", err)
		}

		job.Type = scheduler.JobType(jobType)
		job.Status = scheduler.JobStatus(jobStatus)
		jobs = append(jobs, &job)
	}

	return jobs, nil
}

// GetJobsByRegion возвращает задачи по региону
func (s *PostgresStorage) GetJobsByRegion(region string) ([]*scheduler.Job, error) {
	query := `
		SELECT id, name, type, status, scheduled_region, 
		       carbon_intensity, created_at, scheduled_at
		FROM jobs 
		WHERE scheduled_region = $1 OR actual_region = $1
		ORDER BY created_at DESC
	`

	rows, err := s.db.Query(query, region)
	if err != nil {
		return nil, fmt.Errorf("failed to get jobs by region: %w", err)
	}
	defer rows.Close()

	var jobs []*scheduler.Job
	for rows.Next() {
		var job scheduler.Job
		var jobType, jobStatus string

		err := rows.Scan(
			&job.ID,
			&job.Name,
			&jobType,
			&jobStatus,
			&job.ScheduledRegion,
			&job.CarbonIntensity,
			&job.CreatedAt,
			&job.ScheduledAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job: %w", err)
		}

		job.Type = scheduler.JobType(jobType)
		job.Status = scheduler.JobStatus(jobStatus)
		jobs = append(jobs, &job)
	}

	return jobs, nil
}

// GetJobHistory возвращает историю изменений задачи
func (s *PostgresStorage) GetJobHistory(jobID string) ([]JobHistory, error) {
	query := `
		SELECT id, job_id, status, changed_at, metadata
		FROM job_history
		WHERE job_id = $1
		ORDER BY changed_at DESC
	`

	rows, err := s.db.Query(query, jobID)
	if err != nil {
		return nil, fmt.Errorf("failed to get job history: %w", err)
	}
	defer rows.Close()

	var history []JobHistory
	for rows.Next() {
		var h JobHistory
		var metadataJSON []byte

		err := rows.Scan(
			&h.ID,
			&h.JobID,
			&h.Status,
			&h.ChangedAt,
			&metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job history: %w", err)
		}

		if len(metadataJSON) > 0 {
			json.Unmarshal(metadataJSON, &h.Metadata)
		}

		history = append(history, h)
	}

	return history, nil
}

// GetCarbonCache возвращает кэшированные данные по углеродной интенсивности
func (s *PostgresStorage) GetCarbonCache(region string) (*CarbonCacheEntry, error) {
	query := `
		SELECT region, carbon_intensity, updated_at, source, expiry_at
		FROM carbon_cache
		WHERE region = $1 AND expiry_at > NOW()
	`

	var entry CarbonCacheEntry
	err := s.db.QueryRow(query, region).Scan(
		&entry.Region,
		&entry.CarbonIntensity,
		&entry.UpdatedAt,
		&entry.Source,
		&entry.ExpiryAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCacheMiss
		}
		return nil, fmt.Errorf("failed to get carbon cache: %w", err)
	}

	return &entry, nil
}

// SetCarbonCache сохраняет данные по углеродной интенсивности в кэш
func (s *PostgresStorage) SetCarbonCache(entry *CarbonCacheEntry) error {
	query := `
		INSERT INTO carbon_cache (region, carbon_intensity, updated_at, source, expiry_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (region) DO UPDATE SET
			carbon_intensity = EXCLUDED.carbon_intensity,
			updated_at = EXCLUDED.updated_at,
			source = EXCLUDED.source,
			expiry_at = EXCLUDED.expiry_at
	`

	_, err := s.db.Exec(query,
		entry.Region,
		entry.CarbonIntensity,
		entry.UpdatedAt,
		entry.Source,
		entry.ExpiryAt,
	)

	if err != nil {
		return fmt.Errorf("failed to set carbon cache: %w", err)
	}

	return nil
}

func emptyStats() *Stats {
	return &Stats{
		JobsByRegion:   make(map[string]int64),
		CarbonByRegion: make(map[string]float64),
	}
}

func pgUndefinedTable(err error) bool {
	var e *pq.Error
	return errors.As(err, &e) && e.Code == "42P01"
}

// GetStats возвращает статистику по задачам
func (s *PostgresStorage) GetStats() (*Stats, error) {
	query := `
		SELECT 
			COUNT(*) as total_jobs,
			COUNT(*) FILTER (WHERE status IN ('pending', 'scheduled', 'running')) as active_jobs,
			COUNT(*) FILTER (WHERE status = 'completed') as completed_jobs,
			COUNT(*) FILTER (WHERE status = 'failed') as failed_jobs,
			COALESCE(SUM(saved_co2_kg), 0) as total_co2_saved_kg,
			COALESCE(AVG(carbon_intensity), 0) as avg_carbon_intensity
		FROM jobs
	`

	stats := Stats{
		JobsByRegion:   make(map[string]int64),
		CarbonByRegion: make(map[string]float64),
	}
	err := s.db.QueryRow(query).Scan(
		&stats.TotalJobs,
		&stats.ActiveJobs,
		&stats.CompletedJobs,
		&stats.FailedJobs,
		&stats.TotalCO2SavedKG,
		&stats.AvgCarbonIntensity,
	)

	if err != nil {
		if pgUndefinedTable(err) {
			log.Printf("storage GetStats: таблица jobs отсутствует — отдаём нули; выполните migrations/003_postgres_schema.sql")
			return emptyStats(), nil
		}
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	rows, err := s.db.Query(`
		SELECT scheduled_region, COUNT(*)::bigint, COALESCE(AVG(carbon_intensity), 0)::float8
		FROM jobs
		WHERE scheduled_region IS NOT NULL AND scheduled_region != ''
		GROUP BY scheduled_region
	`)
	if err != nil {
		if pgUndefinedTable(err) {
			return &stats, nil
		}
		return nil, fmt.Errorf("failed to get stats by region: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var region string
		var cnt int64
		var avgCarbon float64
		if err := rows.Scan(&region, &cnt, &avgCarbon); err != nil {
			return nil, fmt.Errorf("failed to scan region stats: %w", err)
		}
		stats.JobsByRegion[region] = cnt
		stats.CarbonByRegion[region] = avgCarbon
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &stats, nil
}

// CleanupExpiredCache очищает просроченные записи кэша
func (s *PostgresStorage) CleanupExpiredCache() error {
	query := `SELECT cleanup_expired_carbon_cache()`

	_, err := s.db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to cleanup expired cache: %w", err)
	}

	return nil
}

// RefreshDashboardStats обновляет материализованное представление для дашборда
func (s *PostgresStorage) RefreshDashboardStats() error {
	query := `SELECT refresh_dashboard_stats()`

	_, err := s.db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to refresh dashboard stats: %w", err)
	}

	return nil
}
