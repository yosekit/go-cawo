package logging

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

// Logger обертка над zerolog для структурированного логирования
type Logger struct {
	logger zerolog.Logger
	level  zerolog.Level
}

// NewLogger создает новый логгер
func NewLogger(level, format, output string) *Logger {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	// Устанавливаем уровень логирования
	logLevel, err := zerolog.ParseLevel(level)
	if err != nil {
		logLevel = zerolog.InfoLevel
	}

	// Настраиваем вывод
	var writer io.Writer
	switch output {
	case "file":
		// В реальном приложении нужно использовать ротацию логов
		file, err := os.OpenFile("cawo.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			writer = os.Stdout
		} else {
			writer = file
		}
	default:
		writer = os.Stdout
	}

	// Настраиваем формат
	switch format {
	case "json":
		// JSON формат по умолчанию для zerolog
	default:
		// Console формат для разработки
		writer = zerolog.ConsoleWriter{
			Out:        writer,
			TimeFormat: time.RFC3339,
		}
	}

	logger := zerolog.New(writer).
		Level(logLevel).
		With().
		Timestamp().
		Caller().
		Logger()

	return &Logger{
		logger: logger,
		level:  logLevel,
	}
}

// Debug логирует сообщение уровня debug
func (l *Logger) Debug(msg string, fields ...interface{}) {
	l.logger.Debug().Fields(fields).Msg(msg)
}

// Info логирует сообщение уровня info
func (l *Logger) Info(msg string, fields ...interface{}) {
	l.logger.Info().Fields(fields).Msg(msg)
}

// Warn логирует сообщение уровня warn
func (l *Logger) Warn(msg string, fields ...interface{}) {
	l.logger.Warn().Fields(fields).Msg(msg)
}

// Error логирует сообщение уровня error
func (l *Logger) Error(msg string, fields ...interface{}) {
	l.logger.Error().Fields(fields).Msg(msg)
}

// Fatal логирует сообщение уровня fatal и завершает программу
func (l *Logger) Fatal(msg string, fields ...interface{}) {
	l.logger.Fatal().Fields(fields).Msg(msg)
}

// JobCreated логирует создание задачи
func (l *Logger) JobCreated(jobID, name, jobType, region string, carbonIntensity float64) {
	l.Info("Job created and scheduled",
		"job_id", jobID,
		"name", name,
		"type", jobType,
		"region", region,
		"carbon_intensity", carbonIntensity,
	)
}

// JobScheduled логирует планирование задачи
func (l *Logger) JobScheduled(jobID, region string, strategy string, score float64) {
	l.Info("Job scheduled",
		"job_id", jobID,
		"region", region,
		"strategy", strategy,
		"score", score,
	)
}

// JobStarted логирует начало выполнения задачи
func (l *Logger) JobStarted(jobID, containerID string) {
	l.Info("Job started",
		"job_id", jobID,
		"container_id", containerID,
	)
}

// JobCompleted логирует завершение задачи
func (l *Logger) JobCompleted(jobID, status string, co2Saved float64, durationMs int64) {
	l.Info("Job completed",
		"job_id", jobID,
		"status", status,
		"co2_saved_kg", co2Saved,
		"duration_ms", durationMs,
	)
}

// JobFailed логирует ошибку выполнения задачи
func (l *Logger) JobFailed(jobID, errorMsg string, exitCode int) {
	l.Error("Job failed",
		"job_id", jobID,
		"error", errorMsg,
		"exit_code", exitCode,
	)
}

// RegionSelected логирует выбор региона
func (l *Logger) RegionSelected(candidateRegions []string, selectedRegion string, reason string) {
	l.Debug("Region selected",
		"candidates", candidateRegions,
		"selected", selectedRegion,
		"reason", reason,
	)
}

// CarbonDataFetched логирует получение данных об углеродной интенсивности
func (l *Logger) CarbonDataFetched(region string, intensity float64, source string) {
	l.Debug("Carbon data fetched",
		"region", region,
		"intensity", intensity,
		"source", source,
	)
}

// ContainerCreated логирует создание контейнера
func (l *Logger) ContainerCreated(jobID, containerID, image string) {
	l.Debug("Container created",
		"job_id", jobID,
		"container_id", containerID,
		"image", image,
	)
}

// ContainerStopped логирует остановку контейнера
func (l *Logger) ContainerStopped(jobID, containerID string, exitCode int) {
	l.Debug("Container stopped",
		"job_id", jobID,
		"container_id", containerID,
		"exit_code", exitCode,
	)
}

// MetricsCollected логирует сбор метрик
func (l *Logger) MetricsCollected(jobID string, cpuPercent, memoryMB int) {
	l.Debug("Metrics collected",
		"job_id", jobID,
		"cpu_percent", cpuPercent,
		"memory_mb", memoryMB,
	)
}

// StorageOperation логирует операцию с хранилищем
func (l *Logger) StorageOperation(operation, entity string, duration time.Duration, success bool) {
	level := "debug"
	if !success {
		level = "warn"
	}

	// Создаем событие с нужным уровнем
	event := l.logger.Log()

	// Добавляем стандартные поля
	event = event.
		Str("component", "storage").
		Str("operation", operation).
		Str("entity", entity).
		Dur("duration", duration).
		Bool("success", success)

	// Добавляем дополнительные поля для ошибок
	if !success {
		event = event.
			Str("level", "error").
			Str("severity", "high")
	}

	// Логируем с соответствующим уровнем
	switch level {
	case "debug":
		event.Msg("Storage operation completed")
	case "warn":
		event.Msg("Storage operation failed")
	default:
		event.Msg("Storage operation")
	}
}

// APIRequest логирует HTTP запрос
func (l *Logger) APIRequest(method, path string, statusCode int, duration time.Duration) {
	level := "info"
	if statusCode >= 400 {
		level = "warn"
	}
	if statusCode >= 500 {
		level = "error"
	}

	event := l.logger.Log().
		Str("method", method).
		Str("path", path).
		Int("status", statusCode).
		Dur("duration", duration)

	switch level {
	case "debug":
		event.Msg("API request")
	case "warn":
		event.Msg("API request warning")
	case "error":
		event.Msg("API request error")
	default:
		event.Msg("API request")
	}
}

// ConfigLoaded логирует загрузку конфигурации
func (l *Logger) ConfigLoaded(configType string, source string) {
	l.Info("Configuration loaded",
		"type", configType,
		"source", source,
	)
}

// ServiceStarted логирует запуск сервиса
func (l *Logger) ServiceStarted(serviceName, version string) {
	l.Info("Service started",
		"service", serviceName,
		"version", version,
	)
}

// ServiceStopped логирует остановку сервиса
func (l *Logger) ServiceStopped(serviceName string, reason string) {
	l.Info("Service stopped",
		"service", serviceName,
		"reason", reason,
	)
}

// WithFields создает дочерний логгер с дополнительными полями
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	context := l.logger.With()
	for key, value := range fields {
		context = context.Interface(key, value)
	}

	return &Logger{
		logger: context.Logger(),
		level:  l.level,
	}
}

// GetLevel возвращает текущий уровень логирования
func (l *Logger) GetLevel() string {
	return l.level.String()
}

// IsDebugEnabled проверяет, включен ли debug уровень
func (l *Logger) IsDebugEnabled() bool {
	return l.level <= zerolog.DebugLevel
}

// IsInfoEnabled проверяет, включен ли info уровень
func (l *Logger) IsInfoEnabled() bool {
	return l.level <= zerolog.InfoLevel
}
