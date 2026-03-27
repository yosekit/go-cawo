package executor

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
)

// DockerExecutor реализует интерфейс для работы с Docker
type DockerExecutor struct {
	client *client.Client
	ctx    context.Context
}

// NewDockerExecutor создает новый Docker executor
func NewDockerExecutor() (*DockerExecutor, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to create docker client: %w", err)
	}

	return &DockerExecutor{
		client: cli,
		ctx:    context.Background(),
	}, nil
}

// StartContainer запускает Docker контейнер
func (d *DockerExecutor) StartContainer(config ContainerConfig) (string, error) {
	// Pull image if needed
	reader, err := d.client.ImagePull(d.ctx, config.Image, types.ImagePullOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to pull image %s: %w", config.Image, err)
	}
	io.Copy(io.Discard, reader)
	reader.Close()

	// Prepare container config
	containerConfig := &container.Config{
		Image:           config.Image,
		Cmd:             config.Command,
		Env:             config.Env,
		WorkingDir:      config.WorkDir,
		Labels:          config.Labels,
		NetworkDisabled: config.Network == "",
	}

	// Prepare host config
	hostConfig := &container.HostConfig{
		Resources: container.Resources{
			CPUPeriod:         100000,
			CPUQuota:          int64(config.CPU * 100000),
			Memory:            config.Memory,
			MemorySwap:        config.Memory * 2, // Allow swap up to 2x memory
			MemoryReservation: config.Memory / 2,
		},
		RestartPolicy: container.RestartPolicy{
			Name: config.RestartPolicy,
		},
		Privileged: config.Privileged,
	}

	// Add network if specified
	if config.Network != "" {
		hostConfig.NetworkMode = container.NetworkMode(config.Network)
	}

	// Add ports if specified
	if config.Ports != nil {
		hostConfig.PortBindings = make(nat.PortMap)
		for containerPort, hostPort := range config.Ports {
			port, err := nat.NewPort("tcp", containerPort)
			if err != nil {
				return "", fmt.Errorf("invalid port %s: %w", containerPort, err)
			}
			hostConfig.PortBindings[port] = []nat.PortBinding{
				{HostPort: hostPort},
			}
		}
	}
	// Create container
	resp, err := d.client.ContainerCreate(d.ctx, containerConfig, hostConfig, nil, nil, "")
	if err != nil {
		return "", fmt.Errorf("failed to create container: %w", err)
	}

	// Start container
	if err := d.client.ContainerStart(d.ctx, resp.ID, types.ContainerStartOptions{}); err != nil {
		return "", fmt.Errorf("failed to start container: %w", err)
	}

	return resp.ID, nil
}

// StopContainer останавливает Docker контейнер
func (d *DockerExecutor) StopContainer(containerID string) error {
	timeout := 30
	return d.client.ContainerStop(d.ctx, containerID, container.StopOptions{
		Timeout: &timeout,
	})
}

// RemoveContainer удаляет Docker контейнер
func (d *DockerExecutor) RemoveContainer(containerID string) error {
	return d.client.ContainerRemove(d.ctx, containerID, types.ContainerRemoveOptions{
		Force: true,
	})
}

// GetContainerStatus возвращает статус контейнера
func (d *DockerExecutor) GetContainerStatus(containerID string) (*ContainerStatus, error) {
	info, err := d.client.ContainerInspect(d.ctx, containerID)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect container %s: %w", containerID, err)
	}

	// Docker возвращает время как RFC3339 строки, парсим с fallback на zero value
	startedAt, err := time.Parse(time.RFC3339Nano, info.State.StartedAt)
	if err != nil {
		startedAt = time.Time{}
	}

	finishedAt, err := time.Parse(time.RFC3339Nano, info.State.FinishedAt)
	if err != nil {
		finishedAt = time.Time{}
	}

	status := &ContainerStatus{
		ID:         info.ID,
		Name:       info.Name,
		Status:     info.State.Status,
		State:      info.State.Status,
		Running:    info.State.Running,
		Paused:     info.State.Paused,
		Restarting: info.State.Restarting,
		OOMKilled:  info.State.OOMKilled,
		Dead:       info.State.Dead,
		Pid:        info.State.Pid,
		ExitCode:   info.State.ExitCode,
		Error:      info.State.Error,
		StartedAt:  startedAt,
		FinishedAt: finishedAt,
	}

	return status, nil
}

// GetContainerLogs возвращает логи контейнера
func (d *DockerExecutor) GetContainerLogs(containerID string) ([]ContainerLog, error) {
	options := types.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Timestamps: true,
		Tail:       "100",
	}

	reader, err := d.client.ContainerLogs(d.ctx, containerID, options)
	if err != nil {
		return nil, fmt.Errorf("failed to get logs for container %s: %w", containerID, err)
	}
	defer reader.Close()

	// Parse logs
	logs := make([]ContainerLog, 0)
	// TODO: Parse docker logs format
	// Docker logs use special format with 8-byte header
	// For now, we'll return empty logs and implement parsing later

	return logs, nil
}

// ListContainersByLabel возвращает список контейнеров по label
func (d *DockerExecutor) ListContainersByLabel(label string, value string) ([]ContainerStatus, error) {
	filter := filters.NewArgs()
	filter.Add("label", fmt.Sprintf("%s=%s", label, value))

	containers, err := d.client.ContainerList(d.ctx, types.ContainerListOptions{
		All:     true,
		Filters: filter,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list containers: %w", err)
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

// GetContainerMetrics возвращает метрики использования ресурсов контейнера
func (d *DockerExecutor) GetContainerMetrics(containerID string) (*ContainerMetrics, error) {
	stats, err := d.client.ContainerStats(d.ctx, containerID, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get container stats: %w", err)
	}
	defer stats.Body.Close()

	// TODO: Parse docker stats JSON and calculate metrics
	// Docker stats provide detailed CPU, memory, network, and block IO data

	return &ContainerMetrics{
		Timestamp:   time.Now(),
		ContainerID: containerID,
	}, nil
}

// Ping проверяет соединение с Docker daemon
func (d *DockerExecutor) Ping() error {
	_, err := d.client.Ping(d.ctx)
	return err
}
