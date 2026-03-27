package executor

import (
	"context"
	"fmt"
	"strings"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/filters"
)

// MockRegion представляет симулируемый регион
type MockRegion struct {
	Code            string            `json:"code"`
	Name            string            `json:"name"`
	NetworkName     string            `json:"network_name"`
	CarbonIntensity float64           `json:"carbon_intensity"`
	LatencyMS       int               `json:"latency_ms"`
	Labels          map[string]string `json:"labels,omitempty"`
}

// MockRegionManager управляет симулируемыми регионами
type MockRegionManager struct {
	docker      *DockerExecutor
	regions     map[string]*MockRegion
	initialized bool
}

// NewMockRegionManager создает менеджер регионов
func NewMockRegionManager(docker *DockerExecutor) *MockRegionManager {
	return &MockRegionManager{
		docker:  docker,
		regions: make(map[string]*MockRegion),
	}
}

// Initialize создает Docker networks для всех регионов
func (m *MockRegionManager) Initialize() error {
	if m.initialized {
		return nil
	}

	// Создаем регионы для эмуляции
	m.regions = map[string]*MockRegion{
		"region-eu-north": {
			Code:            "region-eu-north",
			Name:            "EU North (Norway)",
			NetworkName:     "cawo-eu-north",
			CarbonIntensity: 25.0,
			LatencyMS:       10,
			Labels: map[string]string{
				"cawo.region":           "eu-north",
				"cawo.carbon-intensity": "25",
				"cawo.latency-ms":       "10",
			},
		},
		"region-eu-central": {
			Code:            "region-eu-central",
			Name:            "EU Central (Germany)",
			NetworkName:     "cawo-eu-central",
			CarbonIntensity: 200.0,
			LatencyMS:       15,
			Labels: map[string]string{
				"cawo.region":           "eu-central",
				"cawo.carbon-intensity": "200",
				"cawo.latency-ms":       "15",
			},
		},
		"region-eu-west": {
			Code:            "region-eu-west",
			Name:            "EU West (France)",
			NetworkName:     "cawo-eu-west",
			CarbonIntensity: 85.0,
			LatencyMS:       12,
			Labels: map[string]string{
				"cawo.region":           "eu-west",
				"cawo.carbon-intensity": "85",
				"cawo.latency-ms":       "12",
			},
		},
		"region-us-east": {
			Code:            "region-us-east",
			Name:            "US East (Virginia)",
			NetworkName:     "cawo-us-east",
			CarbonIntensity: 350.0,
			LatencyMS:       50,
			Labels: map[string]string{
				"cawo.region":           "us-east",
				"cawo.carbon-intensity": "350",
				"cawo.latency-ms":       "50",
			},
		},
		"region-us-west": {
			Code:            "region-us-west",
			Name:            "US West (California)",
			NetworkName:     "cawo-us-west",
			CarbonIntensity: 280.0,
			LatencyMS:       70,
			Labels: map[string]string{
				"cawo.region":           "us-west",
				"cawo.carbon-intensity": "280",
				"cawo.latency-ms":       "70",
			},
		},
	}

	// Создаем Docker networks для каждого региона
	ctx := context.Background()
	for _, region := range m.regions {
		// Проверяем, существует ли network
		networks, err := m.docker.client.NetworkList(ctx, types.NetworkListOptions{})
		if err != nil {
			return fmt.Errorf("failed to list networks: %w", err)
		}

		networkExists := false
		for _, net := range networks {
			if net.Name == region.NetworkName {
				networkExists = true
				break
			}
		}

		// Создаем network если не существует
		if !networkExists {
			opts := types.NetworkCreate{
				CheckDuplicate: true,
				Driver:         "bridge",
				EnableIPv6:     false,
				Labels: map[string]string{
					"cawo.network":           "true",
					"cawo.region":            region.Code,
					"cawo.carbon-intensity":  fmt.Sprintf("%.1f", region.CarbonIntensity),
					"cawo.latency-simulated": "true",
				},
				Options: map[string]string{
					"com.docker.network.bridge.name": region.NetworkName,
				},
			}

			_, err := m.docker.client.NetworkCreate(ctx, region.NetworkName, opts)
			if err != nil {
				return fmt.Errorf("failed to create network %s: %w", region.NetworkName, err)
			}

			fmt.Printf("Created mock region network: %s (%s)\n", region.NetworkName, region.Name)
		}
	}

	m.initialized = true
	return nil
}

// GetRegion возвращает регион по коду
func (m *MockRegionManager) GetRegion(code string) (*MockRegion, error) {
	if !m.initialized {
		if err := m.Initialize(); err != nil {
			return nil, err
		}
	}

	region, exists := m.regions[code]
	if !exists {
		return nil, fmt.Errorf("region not found: %s", code)
	}

	return region, nil
}

// GetAllRegions возвращает все регионы
func (m *MockRegionManager) GetAllRegions() ([]*MockRegion, error) {
	if !m.initialized {
		if err := m.Initialize(); err != nil {
			return nil, err
		}
	}

	regions := make([]*MockRegion, 0, len(m.regions))
	for _, region := range m.regions {
		regions = append(regions, region)
	}

	return regions, nil
}

// GetRegionForJob возвращает конфигурацию региона для задачи
func (m *MockRegionManager) GetRegionForJob(regionCode string, jobID string) (*MockRegion, map[string]string, error) {
	region, err := m.GetRegion(regionCode)
	if err != nil {
		return nil, nil, err
	}

	// Создаем labels для контейнера
	labels := make(map[string]string)
	for k, v := range region.Labels {
		labels[k] = v
	}
	labels["cawo.job-id"] = jobID
	labels["cawo.execution"] = "true"

	return region, labels, nil
}

// Cleanup удаляет все созданные сети
func (m *MockRegionManager) Cleanup() error {
	if !m.initialized {
		return nil
	}

	ctx := context.Background()
	for _, region := range m.regions {
		// Удаляем контейнеры в сети
		containers, err := m.docker.client.ContainerList(ctx, types.ContainerListOptions{
			All: true,
			Filters: func() filters.Args {
				f := filters.NewArgs()
				f.Add("network", region.NetworkName)
				return f
			}(),
		})
		if err != nil {
			fmt.Printf("Warning: failed to list containers in network %s: %v\n", region.NetworkName, err)
			continue
		}

		// Удаляем контейнеры
		for _, container := range containers {
			err := m.docker.client.ContainerRemove(ctx, container.ID, types.ContainerRemoveOptions{
				Force: true,
			})
			if err != nil {
				fmt.Printf("Warning: failed to remove container %s: %v\n", container.ID, err)
			}
		}

		// Удаляем сеть
		err = m.docker.client.NetworkRemove(ctx, region.NetworkName)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				continue
			}
			fmt.Printf("Warning: failed to remove network %s: %v\n", region.NetworkName, err)
		}
	}

	m.initialized = false
	return nil
}

// GetContainerRegion возвращает регион контейнера по его ID
func (m *MockRegionManager) GetContainerRegion(containerID string) (*MockRegion, error) {
	_, err := m.docker.GetContainerStatus(containerID)
	if err != nil {
		return nil, err
	}

	// Получаем информацию о сетях контейнера
	ctx := context.Background()
	info, err := m.docker.client.ContainerInspect(ctx, containerID)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect container %s: %w", containerID, err)
	}

	// Ищем сеть с префиксом cawo-
	for networkName := range info.NetworkSettings.Networks {
		if strings.HasPrefix(networkName, "cawo-") {
			for _, region := range m.regions {
				if region.NetworkName == networkName {
					return region, nil
				}
			}
		}
	}

	return nil, fmt.Errorf("container %s not in any cawo region network", containerID)
}

// ListContainersInRegion возвращает все контейнеры в регионе
func (m *MockRegionManager) ListContainersInRegion(regionCode string) ([]ContainerStatus, error) {
	region, err := m.GetRegion(regionCode)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	containers, err := m.docker.client.ContainerList(ctx, types.ContainerListOptions{
		All: true,
		Filters: func() filters.Args {
			f := filters.NewArgs()
			f.Add("network", region.NetworkName)
			return f
		}(),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list containers in region %s: %w", regionCode, err)
	}

	statuses := make([]ContainerStatus, len(containers))
	for i, c := range containers {
		statuses[i] = ContainerStatus{
			ID:      c.ID,
			Name:    c.Names[0],
			Status:  c.Status,
			State:   c.State,
			Running: c.State == "running",
		}
	}

	return statuses, nil
}
