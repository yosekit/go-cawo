package executor

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/docker/docker/api/types"
)

// MetricsCollector собирает и агрегирует метрики выполнения
type MetricsCollector struct {
	metricsHistory map[string][]ContainerMetrics
	maxHistory     int
}

// NewMetricsCollector создает новый сборщик метрик
func NewMetricsCollector(maxHistory int) *MetricsCollector {
	return &MetricsCollector{
		metricsHistory: make(map[string][]ContainerMetrics),
		maxHistory:     maxHistory,
	}
}

// ParseStatsResponse парсит ответ Docker stats API
func (mc *MetricsCollector) ParseStatsResponse(containerID string, stats *types.StatsJSON) (*ContainerMetrics, error) {
	// Рассчитываем процент использования CPU
	cpuDelta := float64(stats.CPUStats.CPUUsage.TotalUsage) - float64(stats.PreCPUStats.CPUUsage.TotalUsage)
	systemDelta := float64(stats.CPUStats.SystemUsage) - float64(stats.PreCPUStats.SystemUsage)

	var cpuPercent float64
	if systemDelta > 0 && cpuDelta > 0 {
		cpuPercent = (cpuDelta / systemDelta) * float64(len(stats.CPUStats.CPUUsage.PercpuUsage)) * 100.0
	}

	// Рассчитываем использование памяти
	memoryUsage := stats.MemoryStats.Usage
	memoryLimit := stats.MemoryStats.Limit
	var memoryPercent float64
	if memoryLimit > 0 {
		memoryPercent = (float64(memoryUsage) / float64(memoryLimit)) * 100.0
	}

	// Сетевые метрики
	var networkRxBytes, networkTxBytes uint64
	if len(stats.Networks) > 0 {
		for _, netStats := range stats.Networks {
			networkRxBytes += netStats.RxBytes
			networkTxBytes += netStats.TxBytes
		}
	}

	// IO метрики
	var blockReadBytes, blockWriteBytes uint64
	for _, blkioStat := range stats.BlkioStats.IoServiceBytesRecursive {
		switch blkioStat.Op {
		case "Read":
			blockReadBytes += blkioStat.Value
		case "Write":
			blockWriteBytes += blkioStat.Value
		}
	}

	// Создаем метрики
	metrics := &ContainerMetrics{
		Timestamp:       time.Now(),
		ContainerID:     containerID,
		CPUPercent:      cpuPercent,
		MemoryUsage:     int64(stats.MemoryStats.Usage),
		MemoryLimit:     int64(stats.MemoryStats.Limit),
		MemoryPercent:   memoryPercent,
		NetworkRxBytes:  int64(networkRxBytes),
		NetworkTxBytes:  int64(networkTxBytes),
		BlockReadBytes:  int64(blockReadBytes),
		BlockWriteBytes: int64(blockWriteBytes),
		PIDs:            int(stats.PidsStats.Current),
	}

	// Сохраняем в историю
	mc.AddMetrics(containerID, metrics)

	return metrics, nil
}

// AddMetrics добавляет метрики в историю
func (mc *MetricsCollector) AddMetrics(containerID string, metrics *ContainerMetrics) {
	if _, exists := mc.metricsHistory[containerID]; !exists {
		mc.metricsHistory[containerID] = make([]ContainerMetrics, 0, mc.maxHistory)
	}

	history := mc.metricsHistory[containerID]
	history = append(history, *metrics)

	// Ограничиваем размер истории
	if len(history) > mc.maxHistory {
		history = history[len(history)-mc.maxHistory:]
	}

	mc.metricsHistory[containerID] = history
}

// GetMetricsHistory возвращает историю метрик контейнера
func (mc *MetricsCollector) GetMetricsHistory(containerID string, limit int) ([]ContainerMetrics, error) {
	history, exists := mc.metricsHistory[containerID]
	if !exists {
		return nil, fmt.Errorf("no metrics history for container %s", containerID)
	}

	if limit <= 0 || limit > len(history) {
		limit = len(history)
	}

	// Возвращаем последние limit метрик
	return history[len(history)-limit:], nil
}

// GetAverageMetrics возвращает средние метрики за период
func (mc *MetricsCollector) GetAverageMetrics(containerID string, period time.Duration) (*ContainerMetrics, error) {
	history, err := mc.GetMetricsHistory(containerID, 0)
	if err != nil {
		return nil, err
	}

	if len(history) == 0 {
		return nil, fmt.Errorf("no metrics available for container %s", containerID)
	}

	// Фильтруем метрики по периоду
	cutoff := time.Now().Add(-period)
	filteredMetrics := make([]ContainerMetrics, 0)
	for _, metric := range history {
		if metric.Timestamp.After(cutoff) {
			filteredMetrics = append(filteredMetrics, metric)
		}
	}

	if len(filteredMetrics) == 0 {
		return nil, fmt.Errorf("no metrics in the specified period for container %s", containerID)
	}

	// Рассчитываем средние значения
	var (
		totalCPUPercent      float64
		totalMemoryUsage     int64
		totalMemoryPercent   float64
		totalNetworkRxBytes  int64
		totalNetworkTxBytes  int64
		totalBlockReadBytes  int64
		totalBlockWriteBytes int64
		totalPIDs            int
	)

	for _, metric := range filteredMetrics {
		totalCPUPercent += metric.CPUPercent
		totalMemoryUsage += metric.MemoryUsage
		totalMemoryPercent += metric.MemoryPercent
		totalNetworkRxBytes += metric.NetworkRxBytes
		totalNetworkTxBytes += metric.NetworkTxBytes
		totalBlockReadBytes += metric.BlockReadBytes
		totalBlockWriteBytes += metric.BlockWriteBytes
		totalPIDs += metric.PIDs
	}

	count := len(filteredMetrics)
	return &ContainerMetrics{
		Timestamp:       time.Now(),
		ContainerID:     containerID,
		CPUPercent:      totalCPUPercent / float64(count),
		MemoryUsage:     totalMemoryUsage / int64(count),
		MemoryLimit:     filteredMetrics[0].MemoryLimit, // Берем из первой метрики
		MemoryPercent:   totalMemoryPercent / float64(count),
		NetworkRxBytes:  totalNetworkRxBytes / int64(count),
		NetworkTxBytes:  totalNetworkTxBytes / int64(count),
		BlockReadBytes:  totalBlockReadBytes / int64(count),
		BlockWriteBytes: totalBlockWriteBytes / int64(count),
		PIDs:            totalPIDs / count,
	}, nil
}

// CalculateCO2FromMetrics рассчитывает CO2 на основе метрик
func (mc *MetricsCollector) CalculateCO2FromMetrics(metrics []ContainerMetrics, carbonIntensity float64) float64 {
	if len(metrics) < 2 {
		return 0.0
	}

	// Рассчитываем общее потребление энергии
	var totalEnergyKWh float64

	for i := 1; i < len(metrics); i++ {
		prev := metrics[i-1]
		current := metrics[i]

		// Время между измерениями в часах
		timeDiff := current.Timestamp.Sub(prev.Timestamp).Hours()

		// Средний процент CPU за период
		avgCPUPercent := (prev.CPUPercent + current.CPUPercent) / 2.0

		// Предполагаем, что CPU при 100% потребляет TDP ватт
		// Упрощенная модель: 10W на ядро при 100% использовании
		cpuPowerW := (avgCPUPercent / 100.0) * 10.0 * 4.0 // 4 ядра

		// Потребление памяти: ~1W на 8GB
		avgMemoryGB := float64(prev.MemoryUsage+current.MemoryUsage) / 2.0 / 1024.0 / 1024.0 / 1024.0
		memoryPowerW := avgMemoryGB / 8.0

		// Общая мощность в ваттах
		totalPowerW := cpuPowerW + memoryPowerW + 5.0 // +5W базовая нагрузка

		// Энергия в кВт*ч
		energyKWh := totalPowerW * timeDiff / 1000.0
		totalEnergyKWh += energyKWh
	}

	// CO2 в кг
	co2KG := totalEnergyKWh * carbonIntensity / 1000.0
	return co2KG
}

// GetMetricsSummary возвращает сводку метрик
func (mc *MetricsCollector) GetMetricsSummary(containerID string) (*MetricsSummary, error) {
	history, err := mc.GetMetricsHistory(containerID, 0)
	if err != nil {
		return nil, err
	}

	if len(history) == 0 {
		return nil, fmt.Errorf("no metrics available for container %s", containerID)
	}

	// Находим min/max значения
	minCPU := history[0].CPUPercent
	maxCPU := history[0].CPUPercent
	minMemory := history[0].MemoryPercent
	maxMemory := history[0].MemoryPercent

	var totalCPU, totalMemory float64

	for _, metric := range history {
		if metric.CPUPercent < minCPU {
			minCPU = metric.CPUPercent
		}
		if metric.CPUPercent > maxCPU {
			maxCPU = metric.CPUPercent
		}
		if metric.MemoryPercent < minMemory {
			minMemory = metric.MemoryPercent
		}
		if metric.MemoryPercent > maxMemory {
			maxMemory = metric.MemoryPercent
		}

		totalCPU += metric.CPUPercent
		totalMemory += metric.MemoryPercent
	}

	avgCPU := totalCPU / float64(len(history))
	avgMemory := totalMemory / float64(len(history))

	return &MetricsSummary{
		ContainerID:         containerID,
		TotalSamples:        len(history),
		TimeRange:           history[len(history)-1].Timestamp.Sub(history[0].Timestamp),
		AvgCPUPercent:       avgCPU,
		MinCPUPercent:       minCPU,
		MaxCPUPercent:       maxCPU,
		AvgMemoryPercent:    avgMemory,
		MinMemoryPercent:    minMemory,
		MaxMemoryPercent:    maxMemory,
		TotalNetworkRxBytes: history[len(history)-1].NetworkRxBytes - history[0].NetworkRxBytes,
		TotalNetworkTxBytes: history[len(history)-1].NetworkTxBytes - history[0].NetworkTxBytes,
	}, nil
}

// MetricsSummary содержит сводку метрик
type MetricsSummary struct {
	ContainerID         string        `json:"container_id"`
	TotalSamples        int           `json:"total_samples"`
	TimeRange           time.Duration `json:"time_range"`
	AvgCPUPercent       float64       `json:"avg_cpu_percent"`
	MinCPUPercent       float64       `json:"min_cpu_percent"`
	MaxCPUPercent       float64       `json:"max_cpu_percent"`
	AvgMemoryPercent    float64       `json:"avg_memory_percent"`
	MinMemoryPercent    float64       `json:"min_memory_percent"`
	MaxMemoryPercent    float64       `json:"max_memory_percent"`
	TotalNetworkRxBytes int64         `json:"total_network_rx_bytes"`
	TotalNetworkTxBytes int64         `json:"total_network_tx_bytes"`
}

// Cleanup очищает историю метрик для контейнера
func (mc *MetricsCollector) Cleanup(containerID string) {
	delete(mc.metricsHistory, containerID)
}

// MarshalJSON преобразует метрики в JSON
func (cm *ContainerMetrics) MarshalJSON() ([]byte, error) {
	type Alias ContainerMetrics
	return json.Marshal(&struct {
		Timestamp string `json:"timestamp"`
		*Alias
	}{
		Timestamp: cm.Timestamp.Format(time.RFC3339),
		Alias:     (*Alias)(cm),
	})
}

// UnmarshalJSON парсит метрики из JSON
func (cm *ContainerMetrics) UnmarshalJSON(data []byte) error {
	type Alias ContainerMetrics
	aux := &struct {
		Timestamp string `json:"timestamp"`
		*Alias
	}{
		Alias: (*Alias)(cm),
	}

	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}

	t, err := time.Parse(time.RFC3339, aux.Timestamp)
	if err != nil {
		return err
	}

	cm.Timestamp = t
	return nil
}
