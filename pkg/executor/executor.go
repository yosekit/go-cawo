package executor

import (
	"fmt"
	"sync"
	"time"

	"github.com/yosekit/go-cawo/pkg/carbon"
	"github.com/yosekit/go-cawo/pkg/scheduler"
	"github.com/yosekit/go-cawo/pkg/storage"
)

// Executor управляет выполнением задач в Docker контейнерах
type Executor struct {
	docker          *DockerExecutor
	regions         *MockRegionManager
	storage         storage.Storage
	carbonClient    carbon.CarbonClient
	scheduler       *scheduler.Scheduler
	activeJobs      map[string]*JobExecution
	activeJobsMutex sync.RWMutex
	shutdownChan    chan struct{}
	wg              sync.WaitGroup
}

// JobExecution отслеживает выполнение одной задачи
type JobExecution struct {
	JobID       string
	ContainerID string
	Region      *MockRegion
	MonitorChan chan ContainerMetrics
	CancelChan  chan struct{}
	LastMetrics *ContainerMetrics
	StartedAt   time.Time
	Monitoring  bool
}

// NewExecutor создает новый executor
func NewExecutor(storage storage.Storage, carbonClient carbon.CarbonClient, scheduler *scheduler.Scheduler) (*Executor, error) {
	docker, err := NewDockerExecutor()
	if err != nil {
		return nil, fmt.Errorf("failed to create docker executor: %w", err)
	}

	regions := NewMockRegionManager(docker)

	return &Executor{
		docker:       docker,
		regions:      regions,
		storage:      storage,
		carbonClient: carbonClient,
		scheduler:    scheduler,
		activeJobs:   make(map[string]*JobExecution),
		shutdownChan: make(chan struct{}),
	}, nil
}

// Initialize инициализирует executor
func (e *Executor) Initialize() error {
	// Проверяем соединение с Docker
	if err := e.docker.Ping(); err != nil {
		return fmt.Errorf("docker daemon not available: %w", err)
	}

	// Инициализируем регионы
	if err := e.regions.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize mock regions: %w", err)
	}

	fmt.Println("Executor initialized successfully")
	return nil
}

// ExecuteJob выполняет задачу в Docker контейнере
func (e *Executor) ExecuteJob(jobID string) error {
	// Получаем задачу из хранилища
	job, err := e.storage.GetJob(jobID)
	if err != nil {
		return fmt.Errorf("failed to get job %s: %w", jobID, err)
	}

	// Проверяем, что задача может быть выполнена
	if job.Status != scheduler.JobStatusScheduled {
		return fmt.Errorf("job %s is not scheduled (status: %s)", jobID, job.Status)
	}

	// Получаем конфигурацию региона
	region, labels, err := e.regions.GetRegionForJob(job.ScheduledRegion, jobID)
	if err != nil {
		return fmt.Errorf("failed to get region for job %s: %w", jobID, err)
	}

	// Создаем конфигурацию контейнера
	config := ContainerConfig{
		Image:   "alpine:latest",         // TODO: получать из job
		Command: []string{"sleep", "30"}, // TODO: получать из job
		CPU:     float64(job.Resources.CPU),
		Memory:  int64(job.Resources.RAMMB) * 1024 * 1024, // MB to bytes
		Network: region.NetworkName,
		Timeout: time.Duration(job.DurationMinutes) * time.Minute * 2, // timeout = 2x expected duration
		Labels:  labels,
	}

	// Запускаем контейнер
	containerID, err := e.docker.StartContainer(config)
	if err != nil {
		// Обновляем статус задачи
		job.ErrorMessage = fmt.Sprintf("Failed to start container: %v", err)
		_ = e.storage.UpdateJob(job)
		return fmt.Errorf("failed to start container for job %s: %w", jobID, err)
	}

	// Обновляем статус задачи
	job.Status = scheduler.JobStatusRunning
	job.StartedAt = &time.Time{}
	*job.StartedAt = time.Now()
	if err := e.storage.UpdateJob(job); err != nil {
		// Если не удалось обновить статус, останавливаем контейнер
		e.docker.StopContainer(containerID)
		return fmt.Errorf("failed to update job status: %w", err)
	}

	// Создаем JobExecution для отслеживания
	execution := &JobExecution{
		JobID:       jobID,
		ContainerID: containerID,
		Region:      region,
		MonitorChan: make(chan ContainerMetrics, 10),
		CancelChan:  make(chan struct{}),
		StartedAt:   time.Now(),
	}

	// Сохраняем в активных задачах
	e.activeJobsMutex.Lock()
	e.activeJobs[jobID] = execution
	e.activeJobsMutex.Unlock()

	// Запускаем мониторинг
	e.wg.Add(1)
	go e.monitorJobExecution(jobID, execution)

	fmt.Printf("Job %s started in container %s (region: %s)\n", jobID, containerID[:12], region.Code)
	return nil
}

// CancelJob отменяет выполнение задачи
func (e *Executor) CancelJob(jobID string) error {
	e.activeJobsMutex.RLock()
	execution, exists := e.activeJobs[jobID]
	e.activeJobsMutex.RUnlock()

	if !exists {
		return fmt.Errorf("job %s is not active", jobID)
	}

	// Отправляем сигнал отмены
	close(execution.CancelChan)

	// Останавливаем контейнер
	if err := e.docker.StopContainer(execution.ContainerID); err != nil {
		return fmt.Errorf("failed to stop container for job %s: %w", jobID, err)
	}

	// Получаем задачу
	job, err := e.storage.GetJob(jobID)
	if err != nil {
		return fmt.Errorf("failed to get job %s: %w", jobID, err)
	}

	// Обновляем статус задачи
	job.Status = scheduler.JobStatusCancelled
	job.CompletedAt = &time.Time{}
	*job.CompletedAt = time.Now()
	if err := e.storage.UpdateJob(job); err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	// Удаляем из активных задач
	e.activeJobsMutex.Lock()
	delete(e.activeJobs, jobID)
	e.activeJobsMutex.Unlock()

	fmt.Printf("Job %s cancelled\n", jobID)
	return nil
}

// GetJobStatus возвращает статус выполнения задачи
func (e *Executor) GetJobStatus(jobID string) (*JobExecution, error) {
	e.activeJobsMutex.RLock()
	execution, exists := e.activeJobs[jobID]
	e.activeJobsMutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("job %s is not active", jobID)
	}

	return execution, nil
}

// GetContainerLogs возвращает логи контейнера задачи
func (e *Executor) GetContainerLogs(jobID string) ([]ContainerLog, error) {
	e.activeJobsMutex.RLock()
	execution, exists := e.activeJobs[jobID]
	e.activeJobsMutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("job %s is not active", jobID)
	}

	return e.docker.GetContainerLogs(execution.ContainerID)
}

// GetContainerMetrics возвращает метрики контейнера
func (e *Executor) GetContainerMetrics(jobID string) (*ContainerMetrics, error) {
	e.activeJobsMutex.RLock()
	execution, exists := e.activeJobs[jobID]
	e.activeJobsMutex.RUnlock()

	if !exists {
		return nil, fmt.Errorf("job %s is not active", jobID)
	}

	return e.docker.GetContainerMetrics(execution.ContainerID)
}

// monitorJobExecution мониторит выполнение задачи
func (e *Executor) monitorJobExecution(jobID string, execution *JobExecution) {
	defer e.wg.Done()

	monitorTicker := time.NewTicker(10 * time.Second)
	defer monitorTicker.Stop()

	for {
		select {
		case <-execution.CancelChan:
			// Задача отменена
			fmt.Printf("Monitoring cancelled for job %s\n", jobID)
			return

		case <-e.shutdownChan:
			// Executor останавливается
			fmt.Printf("Monitoring stopped for job %s (executor shutdown)\n", jobID)
			return

		case <-monitorTicker.C:
			// Проверяем статус контейнера
			status, err := e.docker.GetContainerStatus(execution.ContainerID)
			if err != nil {
				fmt.Printf("Failed to get status for container %s: %v\n", execution.ContainerID, err)
				continue
			}

			// Если контейнер завершился
			if !status.Running && status.Dead {
				e.handleJobCompletion(jobID, execution, status)
				return
			}

			// Собираем метрики
			metrics, err := e.docker.GetContainerMetrics(execution.ContainerID)
			if err != nil {
				fmt.Printf("Failed to get metrics for container %s: %v\n", execution.ContainerID, err)
				continue
			}

			// Сохраняем последние метрики
			execution.LastMetrics = metrics

			// Отправляем метрики в канал
			select {
			case execution.MonitorChan <- *metrics:
				// Метрики отправлены
			default:
				// Канал полон, пропускаем
			}

			// TODO: Рассчитать текущий CO2 на основе метрик
		}
	}
}

// handleJobCompletion обрабатывает завершение задачи
func (e *Executor) handleJobCompletion(jobID string, execution *JobExecution, status *ContainerStatus) {
	// Получаем задачу
	job, err := e.storage.GetJob(jobID)
	if err != nil {
		fmt.Printf("Failed to get job %s for completion handling: %v\n", jobID, err)
		return
	}

	// Рассчитываем фактическое время выполнения
	duration := time.Since(execution.StartedAt)

	// Рассчитываем фактический CO2
	actualCO2 := job.CalculateCO2(execution.Region.CarbonIntensity) * (float64(duration.Minutes()) / float64(job.DurationMinutes))

	// Обновляем статус задачи
	if status.ExitCode == 0 {
		job.Status = scheduler.JobStatusCompleted
	} else {
		job.Status = scheduler.JobStatusFailed
		job.ErrorMessage = fmt.Sprintf("Container exited with code %d", status.ExitCode)
	}

	job.CompletedAt = &time.Time{}
	*job.CompletedAt = time.Now()
	job.ActualCO2KG = actualCO2
	job.SavedCO2KG = job.EstimatedCO2KG - actualCO2

	if err := e.storage.UpdateJob(job); err != nil {
		fmt.Printf("Failed to update job %s after completion: %v\n", jobID, err)
	}

	// Удаляем контейнер
	if err := e.docker.RemoveContainer(execution.ContainerID); err != nil {
		fmt.Printf("Failed to remove container %s: %v\n", execution.ContainerID, err)
	}

	// Удаляем из активных задач
	e.activeJobsMutex.Lock()
	delete(e.activeJobs, jobID)
	e.activeJobsMutex.Unlock()

	fmt.Printf("Job %s completed with status %s (duration: %v, CO2: %.6f kg)\n",
		jobID, job.Status, duration, actualCO2)
}

// GetActiveJobs возвращает список активных задач
func (e *Executor) GetActiveJobs() []string {
	e.activeJobsMutex.RLock()
	defer e.activeJobsMutex.RUnlock()

	jobIDs := make([]string, 0, len(e.activeJobs))
	for jobID := range e.activeJobs {
		jobIDs = append(jobIDs, jobID)
	}

	return jobIDs
}

// Shutdown останавливает executor
func (e *Executor) Shutdown() error {
	close(e.shutdownChan)

	// Отменяем все активные задачи
	e.activeJobsMutex.RLock()
	for jobID := range e.activeJobs {
		go e.CancelJob(jobID)
	}
	e.activeJobsMutex.RUnlock()

	// Ждем завершения всех горутин
	done := make(chan struct{})
	go func() {
		e.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Все горутины завершились
	case <-time.After(30 * time.Second):
		// Таймаут
		fmt.Println("Warning: timeout waiting for executor shutdown")
	}

	// Очищаем регионы
	if err := e.regions.Cleanup(); err != nil {
		return fmt.Errorf("failed to cleanup regions: %w", err)
	}

	return nil
}

// calculateCO2 рассчитывает CO2 для задачи
func (e *Executor) calculateCO2(job *scheduler.Job, carbonIntensity float64, duration time.Duration) float64 {
	powerKW := float64(job.Resources.CPU) * 0.1
	durationHours := duration.Hours()
	energyKWh := powerKW * durationHours
	co2KG := (energyKWh * carbonIntensity) / 1000.0
	return co2KG
}
