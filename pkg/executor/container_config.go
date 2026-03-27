package executor

import "time"

// ContainerConfig содержит конфигурацию для запуска Docker контейнера
type ContainerConfig struct {
	// Основные параметры
	Image   string   `json:"image"`
	Command []string `json:"command,omitempty"`
	Env     []string `json:"env,omitempty"`
	WorkDir string   `json:"work_dir,omitempty"`

	// Ресурсы
	CPU    float64 `json:"cpu"`
	Memory int64   `json:"memory"` // в байтах

	// Сеть
	Network   string            `json:"network,omitempty"`
	Ports     map[string]string `json:"ports,omitempty"`
	Hostname  string            `json:"hostname,omitempty"`

	// Хранение
	Volumes     []string          `json:"volumes,omitempty"`
	VolumeMount map[string]string `json:"volume_mount,omitempty"`

	// Лимиты
	Timeout       time.Duration `json:"timeout"`
	MaxRetries    int           `json:"max_retries"`
	RestartPolicy string        `json:"restart_policy,omitempty"`

	// Кастомные настройки
	Labels    map[string]string `json:"labels,omitempty"`
	Privileged bool             `json:"privileged,omitempty"`
}

// ContainerStatus представляет статус Docker контейнера
type ContainerStatus struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Status      string    `json:"status"`
	State       string    `json:"state"`
	Running     bool      `json:"running"`
	Paused      bool      `json:"paused"`
	Restarting  bool      `json:"restarting"`
	OOMKilled   bool      `json:"oom_killed"`
	Dead        bool      `json:"dead"`
	Pid         int       `json:"pid"`
	ExitCode    int       `json:"exit_code"`
	Error       string    `json:"error"`
	StartedAt   time.Time `json:"started_at"`
	FinishedAt  time.Time `json:"finished_at"`
	HealthCheck string    `json:"health_check,omitempty"`
}

// ContainerMetrics содержит метрики выполнения контейнера
type ContainerMetrics struct {
	Timestamp      time.Time `json:"timestamp"`
	ContainerID    string    `json:"container_id"`
	CPUPercent     float64   `json:"cpu_percent"`
	MemoryUsage    int64     `json:"memory_usage"`    // в байтах
	MemoryLimit    int64     `json:"memory_limit"`    // в байтах
	MemoryPercent  float64   `json:"memory_percent"`
	NetworkRxBytes int64     `json:"network_rx_bytes"`
	NetworkTxBytes int64     `json:"network_tx_bytes"`
	BlockReadBytes int64     `json:"block_read_bytes"`
	BlockWriteBytes int64    `json:"block_write_bytes"`
	PIDs           int       `json:"pids"`
	RestartCount   int       `json:"restart_count"`
}

// ContainerLog представляет одну строку лога контейнера
type ContainerLog struct {
	Timestamp time.Time `json:"timestamp"`
	Stream    string    `json:"stream"` // stdout или stderr
	Message   string    `json:"message"`
}