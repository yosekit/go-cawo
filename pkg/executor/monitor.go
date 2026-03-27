package executor

import (
	"fmt"
	"sync"
	"time"

	"github.com/yosekit/go-cawo/pkg/scheduler"
)

// Monitor управляет мониторингом выполнения задач
type Monitor struct {
	executor        *Executor
	updateInterval  time.Duration
	subscribers     map[string]map[string]chan JobUpdate
	subscribersMutex sync.RWMutex
	shutdownChan    chan struct{}
	wg              sync.WaitGroup
}

// JobUpdate представляет обновление статуса задачи
type JobUpdate struct {
	JobID        string                 `json:"job_id"`
	Timestamp    time.Time              `json:"timestamp"`
	Status       scheduler.JobStatus    `json:"status"`
	Metrics      *ContainerMetrics      `json:"metrics,omitempty"`
	Progress     float64                `json:"progress,omitempty"`
	EstimatedCO2 float64                `json:"estimated_co2,omitempty"`
	Message      string                 `json:"message,omitempty"`
}

// NewMonitor создает новый монитор
func NewMonitor(executor *Executor, updateInterval time.Duration) *Monitor {
	return &Monitor{
		executor:       executor,
		updateInterval: updateInterval,
		subscribers:    make(map[string]map[string]chan JobUpdate),
		shutdownChan:   make(chan struct{}),
	}
}

// Start запускает мониторинг
func (m *Monitor) Start() {
	m.wg.Add(1)
	go m.monitoringLoop()
}

// Subscribe подписывает на обновления задачи
func (m *Monitor) Subscribe(jobID string, clientID string) (<-chan JobUpdate, error) {
	m.subscribersMutex.Lock()
	defer m.subscribersMutex.Unlock()

	// Создаем map для задачи, если не существует
	if _, exists := m.subscribers[jobID]; !exists {
		m.subscribers[jobID] = make(map[string]chan JobUpdate)
	}

	// Проверяем, существует ли уже подписчик
	if _, exists := m.subscribers[jobID][clientID]; exists {
		return nil, fmt.Errorf("client %s already subscribed to job %s", clientID, jobID)
	}

	// Создаем канал для подписчика
	ch := make(chan JobUpdate, 10)
	m.subscribers[jobID][clientID] = ch

	return ch, nil
}

// Unsubscribe отписывает от обновлений задачи
func (m *Monitor) Unsubscribe(jobID string, clientID string) {
	m.subscribersMutex.Lock()
	defer m.subscribersMutex.Unlock()

	if jobSubscribers, exists := m.subscribers[jobID]; exists {
		if ch, exists := jobSubscribers[clientID]; exists {
			close(ch)
			delete(jobSubscribers, clientID)
		}

		// Если больше нет подписчиков на эту задачу, удаляем map
		if len(jobSubscribers) == 0 {
			delete(m.subscribers, jobID)
		}
	}
}

// BroadcastUpdate отправляет обновление всем подписчикам задачи
func (m *Monitor) BroadcastUpdate(update JobUpdate) {
	m.subscribersMutex.RLock()
	defer m.subscribersMutex.RUnlock()

	if subscribers, exists := m.subscribers[update.JobID]; exists {
		for clientID, ch := range subscribers {
			select {
			case ch <- update:
				// Обновление отправлено
			default:
				// Канал полон, удаляем подписчика
				fmt.Printf("Subscriber %s for job %s has full channel, unsubscribing\n", clientID, update.JobID)
				go m.Unsubscribe(update.JobID, clientID)
			}
		}
	}
}

// monitoringLoop основной цикл мониторинга
func (m *Monitor) monitoringLoop() {
	defer m.wg.Done()

	ticker := time.NewTicker(m.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-m.shutdownChan:
			// Мониторинг останавливается
			return

		case <-ticker.C:
			// Получаем список активных задач
			activeJobs := m.executor.GetActiveJobs()

			for _, jobID := range activeJobs {
				m.checkJobStatus(jobID)
			}
		}
	}
}

// checkJobStatus проверяет статус задачи и отправляет обновления
func (m *Monitor) checkJobStatus(jobID string) {
	// Получаем статус выполнения задачи
	execution, err := m.executor.GetJobStatus(jobID)
	if err != nil {
		// Задача больше не активна
		m.sendFinalUpdate(jobID)
		return
	}

	// Получаем метрики контейнера
	metrics, err := m.executor.GetContainerMetrics(jobID)
	if err != nil {
		fmt.Printf("Failed to get metrics for job %s: %v\n", jobID, err)
		return
	}

	// Получаем задачу из хранилища
	job, err := m.executor.storage.GetJob(jobID)
	if err != nil {
		fmt.Printf("Failed to get job %s: %v\n", jobID, err)
		return
	}

	// Рассчитываем прогресс
	duration := time.Since(execution.StartedAt)
	expectedDuration := time.Duration(job.DurationMinutes) * time.Minute
	progress := float64(duration) / float64(expectedDuration)
	if progress > 1.0 {
		progress = 1.0
	}

	// Рассчитываем текущий CO2
	currentCO2 := m.calculateCurrentCO2(job, execution.Region.CarbonIntensity, duration)

	// Создаем обновление
	update := JobUpdate{
		JobID:        jobID,
		Timestamp:    time.Now(),
		Status:       job.Status,
		Metrics:      metrics,
		Progress:     progress,
		EstimatedCO2: currentCO2,
		Message:      fmt.Sprintf("Job is %d%% complete", int(progress*100)),
	}

	// Отправляем обновление подписчикам
	m.BroadcastUpdate(update)
}

// sendFinalUpdate отправляет финальное обновление для задачи
func (m *Monitor) sendFinalUpdate(jobID string) {
	// Получаем задачу из хранилища
	job, err := m.executor.storage.GetJob(jobID)
	if err != nil {
		fmt.Printf("Failed to get job %s for final update: %v\n", jobID, err)
		return
	}

	update := JobUpdate{
		JobID:     jobID,
		Timestamp: time.Now(),
		Status:    job.Status,
	}

	if job.Status == scheduler.JobStatusCompleted {
		update.Message = "Job completed successfully"
		update.Progress = 1.0
	} else if job.Status == scheduler.JobStatusFailed {
		update.Message = fmt.Sprintf("Job failed: %s", job.ErrorMessage)
	} else if job.Status == scheduler.JobStatusCancelled {
		update.Message = "Job cancelled by user"
	}

	m.BroadcastUpdate(update)

	// Удаляем всех подписчиков после финального обновления
	m.subscribersMutex.Lock()
	if subscribers, exists := m.subscribers[jobID]; exists {
		for clientID, ch := range subscribers {
			close(ch)
			delete(subscribers, clientID)
		}
		delete(m.subscribers, jobID)
	}
	m.subscribersMutex.Unlock()
}

// calculateCurrentCO2 рассчитывает текущий CO2 для задачи
func (m *Monitor) calculateCurrentCO2(job *scheduler.Job, carbonIntensity float64, duration time.Duration) float64 {
	powerKW := float64(job.Resources.CPU) * 0.1
	durationHours := duration.Hours()
	energyKWh := powerKW * durationHours
	co2KG := (energyKWh * carbonIntensity) / 1000.0
	return co2KG
}

// GetJobUpdates возвращает историю обновлений задачи
func (m *Monitor) GetJobUpdates(jobID string, limit int) ([]JobUpdate, error) {
	// TODO: Реализовать хранение истории обновлений
	// Пока возвращаем пустой список
	return []JobUpdate{}, nil
}

// Shutdown останавливает мониторинг
func (m *Monitor) Shutdown() {
	close(m.shutdownChan)
	m.wg.Wait()

	// Закрываем все каналы подписчиков
	m.subscribersMutex.Lock()
	for jobID, subscribers := range m.subscribers {
		for clientID, ch := range subscribers {
			close(ch)
			delete(subscribers, clientID)
		}
		delete(m.subscribers, jobID)
	}
	m.subscribersMutex.Unlock()
}

// GetActiveSubscribers возвращает список активных подписчиков
func (m *Monitor) GetActiveSubscribers() map[string][]string {
	m.subscribersMutex.RLock()
	defer m.subscribersMutex.RUnlock()

	result := make(map[string][]string)
	for jobID, subscribers := range m.subscribers {
		clientIDs := make([]string, 0, len(subscribers))
		for clientID := range subscribers {
			clientIDs = append(clientIDs, clientID)
		}
		result[jobID] = clientIDs
	}

	return result
}