package api

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/yosekit/go-cawo/pkg/scheduler"
)

// Demo-лимиты для публичного стенда (не production quota / multitenant).
// Включаются через CAWO_DEMO_LIMITS_ENABLED или автоматически при CAWO_DEMO_API_KEY.

const (
	demoMaxCPUCores         = 4
	demoMaxRAMMB            = 2048
	demoMaxDiskMB           = 4096
	demoMaxDurationMinutes  = 30
	demoMaxActiveJobs       = 12
	demoMaxJobNameLen       = 80
	demoMaxEnvVars          = 16
	demoMaxEnvKeyLen        = 64
	demoMaxEnvValLen        = 256
	demoMaxCommandArgs      = 32
	demoMaxCommandArgLen    = 256
)

var (
	demoAllowedImages = map[string]struct{}{
		"busybox:1.36":     {},
		"polinux/stress":   {},
		"docker.io/polinux/stress": {},
	}

	demoBusyboxSleepRE = regexp.MustCompile(`^echo cawo && sleep [0-9]+$`)
)

// DemoLimits задаёт ограничения demo-стенда.
type DemoLimits struct {
	Enabled bool
}

// DemoLimitsFromEnv читает CAWO_DEMO_LIMITS_ENABLED (по умолчанию true, если задан CAWO_DEMO_API_KEY).
func DemoLimitsFromEnv() DemoLimits {
	enabled := false
	if raw := strings.TrimSpace(os.Getenv("CAWO_DEMO_LIMITS_ENABLED")); raw != "" {
		enabled = parseEnvBool(raw)
	} else if strings.TrimSpace(os.Getenv("CAWO_DEMO_API_KEY")) != "" {
		enabled = true
	}
	return DemoLimits{Enabled: enabled}
}

func parseEnvBool(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func normalizeContainerImage(img string) string {
	s := strings.TrimSpace(img)
	s = strings.TrimPrefix(s, "docker.io/")
	s = strings.TrimPrefix(s, "library/")
	return strings.ToLower(s)
}

func isDemoAllowedImage(img string) bool {
	_, ok := demoAllowedImages[normalizeContainerImage(img)]
	return ok
}

// ValidateCreateJob проверяет запрос на создание задачи (demo-стенд).
func (d DemoLimits) ValidateCreateJob(req *CreateJobRequest, activeJobCount int) error {
	if !d.Enabled || req == nil {
		return nil
	}

	if len(strings.TrimSpace(req.Name)) > demoMaxJobNameLen {
		return fmt.Errorf("demo: имя задачи не длиннее %d символов", demoMaxJobNameLen)
	}

	if err := d.validateResources(req.Resources, req.DurationMinutes); err != nil {
		return err
	}

	if activeJobCount >= demoMaxActiveJobs {
		return fmt.Errorf("demo: слишком много активных задач (%d), максимум %d (дождитесь завершения или удалите старые)", activeJobCount, demoMaxActiveJobs)
	}

	img := strings.TrimSpace(req.ContainerImage)
	if img == "" {
		img = "busybox:1.36"
	}
	if !isDemoAllowedImage(img) {
		return fmt.Errorf("demo: образ %q не разрешён; допустимы busybox:1.36 и polinux/stress", img)
	}

	if err := d.validateEnvironment(req.Environment); err != nil {
		return err
	}

	return d.validateWorkload(normalizeContainerImage(img), req.ContainerCommand, req.Resources.CPU, req.DurationMinutes)
}

// ValidateRecommendation проверяет только ресурсы/длительность (без контейнера).
func (d DemoLimits) ValidateRecommendation(req *RecommendationRequest) error {
	if !d.Enabled || req == nil {
		return nil
	}
	return d.validateResources(req.Resources, req.DurationMinutes)
}

// ValidateCAWOJobSpec — те же правила для POST /api/v1/k8s/cawojobs.
func (d DemoLimits) ValidateCAWOJobSpec(spec *CAWOJobSpecDTO, activeJobCount int) error {
	if !d.Enabled || spec == nil {
		return nil
	}
	req := CreateJobRequest{
		Name:               spec.Name,
		Type:               scheduler.JobType(spec.Type),
		Resources:          scheduler.Resources{CPU: spec.Resources.CPU, RAMMB: spec.Resources.RamMB, DiskMB: spec.Resources.DiskMB},
		DurationMinutes:    spec.DurationMinutes,
		ContainerImage:     spec.ContainerImage,
		ContainerCommand: spec.Command,
		Environment:        spec.Environment,
	}
	return d.ValidateCreateJob(&req, activeJobCount)
}

func (d DemoLimits) validateResources(res scheduler.Resources, durationMin int) error {
	if res.CPU < 1 || res.CPU > demoMaxCPUCores {
		return fmt.Errorf("demo: cpu от 1 до %d ядер", demoMaxCPUCores)
	}
	if res.RAMMB < 1 || res.RAMMB > demoMaxRAMMB {
		return fmt.Errorf("demo: ram_mb от 1 до %d", demoMaxRAMMB)
	}
	if res.DiskMB < 0 || res.DiskMB > demoMaxDiskMB {
		return fmt.Errorf("demo: disk_mb от 0 до %d", demoMaxDiskMB)
	}
	if durationMin < 1 || durationMin > demoMaxDurationMinutes {
		return fmt.Errorf("demo: duration_minutes от 1 до %d", demoMaxDurationMinutes)
	}
	return nil
}

func (d DemoLimits) validateEnvironment(env map[string]string) error {
	if len(env) > demoMaxEnvVars {
		return fmt.Errorf("demo: не более %d переменных окружения", demoMaxEnvVars)
	}
	for k, v := range env {
		if len(k) > demoMaxEnvKeyLen || len(v) > demoMaxEnvValLen {
			return fmt.Errorf("demo: слишком длинные ключ/значение env (макс. %d / %d)", demoMaxEnvKeyLen, demoMaxEnvValLen)
		}
	}
	return nil
}

func (d DemoLimits) validateWorkload(normImage string, cmd []string, cpuCores, durationMin int) error {
	if len(cmd) > demoMaxCommandArgs {
		return fmt.Errorf("demo: не более %d аргументов command", demoMaxCommandArgs)
	}
	for _, a := range cmd {
		if len(a) > demoMaxCommandArgLen {
			return fmt.Errorf("demo: аргумент command слишком длинный (макс. %d)", demoMaxCommandArgLen)
		}
	}

	switch normImage {
	case "busybox:1.36":
		if len(cmd) == 0 {
			return nil
		}
		if len(cmd) == 3 && cmd[0] == "sh" && cmd[1] == "-c" {
			if demoBusyboxSleepRE.MatchString(strings.TrimSpace(cmd[2])) {
				return nil
			}
		}
		return fmt.Errorf("demo: для busybox разрешена только команда sleep (по умолчанию или sh -c \"echo cawo && sleep N\")")

	case "polinux/stress":
		if len(cmd) == 0 {
			return nil
		}
		return validateStressCommand(cmd, cpuCores, durationMin)

	default:
		return fmt.Errorf("demo: неподдерживаемый образ %q", normImage)
	}
}

func validateStressCommand(cmd []string, maxCPU, durationMin int) error {
	if len(cmd) < 1 || cmd[0] != "stress" {
		return fmt.Errorf("demo: для polinux/stress command должен начинаться с stress")
	}
	maxSec := durationMin * 60
	if maxSec < 30 {
		maxSec = 30
	}
	stressCPU := 0
	stressSec := 0
	for i := 1; i < len(cmd); i++ {
		switch cmd[i] {
		case "--cpu":
			if i+1 >= len(cmd) {
				return fmt.Errorf("demo: --cpu требует значение")
			}
			n, err := strconv.Atoi(cmd[i+1])
			if err != nil || n < 1 || n > maxCPU {
				return fmt.Errorf("demo: --cpu от 1 до %d", maxCPU)
			}
			stressCPU = n
			i++
		case "--timeout":
			if i+1 >= len(cmd) {
				return fmt.Errorf("demo: --timeout требует значение")
			}
			t := strings.TrimSuffix(cmd[i+1], "s")
			sec, err := strconv.Atoi(t)
			if err != nil || sec < 1 || sec > maxSec {
				return fmt.Errorf("demo: --timeout до %ds", maxSec)
			}
			stressSec = sec
			i++
		default:
			return fmt.Errorf("demo: для stress разрешены только --cpu и --timeout")
		}
	}
	if stressCPU == 0 {
		return fmt.Errorf("demo: укажите --cpu для stress")
	}
	if stressSec == 0 {
		return fmt.Errorf("demo: укажите --timeout для stress")
	}
	return nil
}
