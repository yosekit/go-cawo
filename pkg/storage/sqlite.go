package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
	"github.com/yosekit/go-cawo/pkg/scheduler"
)

type SQLiteStorage struct {
	db *sql.DB
}

func NewSQLiteStorage(dbPath string) (*SQLiteStorage, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	storage := &SQLiteStorage{db: db}
	if err := storage.migrate(); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return storage, nil
}

func (s *SQLiteStorage) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS jobs (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		status TEXT NOT NULL,
		resources_json TEXT NOT NULL,
		duration_minutes INTEGER NOT NULL,
		constraints_json TEXT,
		scheduled_region TEXT,
		actual_region TEXT,
		carbon_intensity REAL,
		estimated_co2_kg REAL,
		actual_co2_kg REAL,
		saved_co2_kg REAL,
		
		-- Новые поля для выполнения
		container_id TEXT,
		container_image TEXT,
		container_command TEXT,
		execution_time_ms INTEGER DEFAULT 0,
		cpu_usage_percent REAL DEFAULT 0.0,
		memory_usage_mb INTEGER DEFAULT 0,
		
		created_at TIMESTAMP NOT NULL,
		scheduled_at TIMESTAMP,
		started_at TIMESTAMP,
		completed_at TIMESTAMP,
		error_message TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs(status);
	CREATE INDEX IF NOT EXISTS idx_jobs_created_at ON jobs(created_at);
	CREATE INDEX IF NOT EXISTS idx_jobs_scheduled_region ON jobs(scheduled_region);
	CREATE INDEX IF NOT EXISTS idx_jobs_container_id ON jobs(container_id);
	`

	_, err := s.db.Exec(schema)
	return err
}

func (s *SQLiteStorage) CreateJob(job *scheduler.Job) error {
	resourcesJSON, err := json.Marshal(job.Resources)
	if err != nil {
		return fmt.Errorf("failed to marshal resources: %w", err)
	}

	var constraintsJSON []byte
	if job.Constraints != nil {
		constraintsJSON, err = json.Marshal(job.Constraints)
		if err != nil {
			return fmt.Errorf("failed to marshal constraints: %w", err)
		}
	}

	var containerCommandJSON []byte
	if job.ContainerCommand != nil {
		containerCommandJSON, err = json.Marshal(job.ContainerCommand)
		if err != nil {
			return fmt.Errorf("failed to marshal container command: %w", err)
		}
	}

	query := `
		INSERT INTO jobs (
			id, name, type, status, resources_json, duration_minutes,
			constraints_json, scheduled_region, actual_region, carbon_intensity,
			estimated_co2_kg, actual_co2_kg, saved_co2_kg,
			container_id, container_image, container_command,
			execution_time_ms, cpu_usage_percent, memory_usage_mb,
			created_at, scheduled_at, started_at, completed_at, error_message
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err = s.db.Exec(query,
		job.ID, job.Name, job.Type, job.Status, resourcesJSON, job.DurationMinutes,
		constraintsJSON, job.ScheduledRegion, job.ActualRegion, job.CarbonIntensity,
		job.EstimatedCO2KG, job.ActualCO2KG, job.SavedCO2KG,
		job.ContainerID, job.ContainerImage, containerCommandJSON,
		job.ExecutionTimeMS, job.CPUUsagePercent, job.MemoryUsageMB,
		job.CreatedAt, job.ScheduledAt, job.StartedAt, job.CompletedAt, job.ErrorMessage,
	)

	if err != nil {
		return fmt.Errorf("failed to insert job: %w", err)
	}

	return nil
}

func (s *SQLiteStorage) GetJob(id string) (*scheduler.Job, error) {
	query := `
		SELECT id, name, type, status, resources_json, duration_minutes,
			   constraints_json, scheduled_region, actual_region, carbon_intensity,
			   estimated_co2_kg, actual_co2_kg, saved_co2_kg,
			   container_id, container_image, container_command,
			   execution_time_ms, cpu_usage_percent, memory_usage_mb,
			   created_at, scheduled_at, started_at, completed_at, error_message
		FROM jobs
		WHERE id = ?
	`

	row := s.db.QueryRow(query, id)
	return s.scanJob(row)
}

func (s *SQLiteStorage) ListJobs(limit, offset int) ([]*scheduler.Job, error) {
	query := `
		SELECT id, name, type, status, resources_json, duration_minutes,
			   constraints_json, scheduled_region, actual_region, carbon_intensity,
			   estimated_co2_kg, actual_co2_kg, saved_co2_kg,
			   container_id, container_image, container_command,
			   execution_time_ms, cpu_usage_percent, memory_usage_mb,
			   created_at, scheduled_at, started_at, completed_at, error_message
		FROM jobs
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := s.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query jobs: %w", err)
	}
	defer rows.Close()

	jobs := make([]*scheduler.Job, 0)
	for rows.Next() {
		job, err := s.scanJobFromRows(rows)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}

	return jobs, nil
}

func (s *SQLiteStorage) UpdateJob(job *scheduler.Job) error {
	resourcesJSON, err := json.Marshal(job.Resources)
	if err != nil {
		return fmt.Errorf("failed to marshal resources: %w", err)
	}

	var constraintsJSON []byte
	if job.Constraints != nil {
		constraintsJSON, err = json.Marshal(job.Constraints)
		if err != nil {
			return fmt.Errorf("failed to marshal constraints: %w", err)
		}
	}

	var containerCommandJSON []byte
	if job.ContainerCommand != nil {
		containerCommandJSON, err = json.Marshal(job.ContainerCommand)
		if err != nil {
			return fmt.Errorf("failed to marshal container command: %w", err)
		}
	}

	query := `
		UPDATE jobs SET
			name = ?, type = ?, status = ?, resources_json = ?, duration_minutes = ?,
			constraints_json = ?, scheduled_region = ?, actual_region = ?, carbon_intensity = ?,
			estimated_co2_kg = ?, actual_co2_kg = ?, saved_co2_kg = ?,
			container_id = ?, container_image = ?, container_command = ?,
			execution_time_ms = ?, cpu_usage_percent = ?, memory_usage_mb = ?,
			scheduled_at = ?, started_at = ?, completed_at = ?, error_message = ?
		WHERE id = ?
	`

	_, err = s.db.Exec(query,
		job.Name, job.Type, job.Status, resourcesJSON, job.DurationMinutes,
		constraintsJSON, job.ScheduledRegion, job.ActualRegion, job.CarbonIntensity,
		job.EstimatedCO2KG, job.ActualCO2KG, job.SavedCO2KG,
		job.ContainerID, job.ContainerImage, containerCommandJSON,
		job.ExecutionTimeMS, job.CPUUsagePercent, job.MemoryUsageMB,
		job.ScheduledAt, job.StartedAt, job.CompletedAt, job.ErrorMessage,
		job.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update job: %w", err)
	}

	return nil
}

func (s *SQLiteStorage) DeleteJob(id string) error {
	query := `DELETE FROM jobs WHERE id = ?`
	_, err := s.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete job: %w", err)
	}
	return nil
}

func (s *SQLiteStorage) Close() error {
	return s.db.Close()
}

func (s *SQLiteStorage) scanJob(row *sql.Row) (*scheduler.Job, error) {
	var job scheduler.Job
	var resourcesJSON, constraintsJSON, containerCommandJSON []byte
	var scheduledAt, startedAt, completedAt sql.NullTime

	err := row.Scan(
		&job.ID, &job.Name, &job.Type, &job.Status, &resourcesJSON, &job.DurationMinutes,
		&constraintsJSON, &job.ScheduledRegion, &job.ActualRegion, &job.CarbonIntensity,
		&job.EstimatedCO2KG, &job.ActualCO2KG, &job.SavedCO2KG,
		&job.ContainerID, &job.ContainerImage, &containerCommandJSON,
		&job.ExecutionTimeMS, &job.CPUUsagePercent, &job.MemoryUsageMB,
		&job.CreatedAt, &scheduledAt, &startedAt, &completedAt, &job.ErrorMessage,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("job not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan job: %w", err)
	}

	if err := json.Unmarshal(resourcesJSON, &job.Resources); err != nil {
		return nil, fmt.Errorf("failed to unmarshal resources: %w", err)
	}

	if len(constraintsJSON) > 0 {
		var constraints scheduler.Constraints
		if err := json.Unmarshal(constraintsJSON, &constraints); err != nil {
			return nil, fmt.Errorf("failed to unmarshal constraints: %w", err)
		}
		job.Constraints = &constraints
	}

	if len(containerCommandJSON) > 0 {
		if err := json.Unmarshal(containerCommandJSON, &job.ContainerCommand); err != nil {
			return nil, fmt.Errorf("failed to unmarshal container command: %w", err)
		}
	}

	if scheduledAt.Valid {
		job.ScheduledAt = &scheduledAt.Time
	}
	if startedAt.Valid {
		job.StartedAt = &startedAt.Time
	}
	if completedAt.Valid {
		job.CompletedAt = &completedAt.Time
	}

	return &job, nil
}

func (s *SQLiteStorage) scanJobFromRows(rows *sql.Rows) (*scheduler.Job, error) {
	var job scheduler.Job
	var resourcesJSON, constraintsJSON, containerCommandJSON []byte
	var scheduledAt, startedAt, completedAt sql.NullTime

	err := rows.Scan(
		&job.ID, &job.Name, &job.Type, &job.Status, &resourcesJSON, &job.DurationMinutes,
		&constraintsJSON, &job.ScheduledRegion, &job.ActualRegion, &job.CarbonIntensity,
		&job.EstimatedCO2KG, &job.ActualCO2KG, &job.SavedCO2KG,
		&job.ContainerID, &job.ContainerImage, &containerCommandJSON,
		&job.ExecutionTimeMS, &job.CPUUsagePercent, &job.MemoryUsageMB,
		&job.CreatedAt, &scheduledAt, &startedAt, &completedAt, &job.ErrorMessage,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to scan job: %w", err)
	}

	if err := json.Unmarshal(resourcesJSON, &job.Resources); err != nil {
		return nil, fmt.Errorf("failed to unmarshal resources: %w", err)
	}

	if len(constraintsJSON) > 0 {
		var constraints scheduler.Constraints
		if err := json.Unmarshal(constraintsJSON, &constraints); err != nil {
			return nil, fmt.Errorf("failed to unmarshal constraints: %w", err)
		}
		job.Constraints = &constraints
	}

	if len(containerCommandJSON) > 0 {
		if err := json.Unmarshal(containerCommandJSON, &job.ContainerCommand); err != nil {
			return nil, fmt.Errorf("failed to unmarshal container command: %w", err)
		}
	}

	if scheduledAt.Valid {
		t := scheduledAt.Time
		job.ScheduledAt = &t
	}
	if startedAt.Valid {
		t := startedAt.Time
		job.StartedAt = &t
	}
	if completedAt.Valid {
		t := completedAt.Time
		job.CompletedAt = &t
	}

	return &job, nil
}
