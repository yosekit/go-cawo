package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config представляет полную конфигурацию приложения
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Carbon   CarbonConfig   `yaml:"carbon"`
	Executor ExecutorConfig `yaml:"executor"`
	Metrics  MetricsConfig  `yaml:"metrics"`
	Logging  LoggingConfig  `yaml:"logging"`
}

// ServerConfig содержит настройки HTTP сервера
type ServerConfig struct {
	Host         string        `yaml:"host"`
	Port         int           `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	IdleTimeout  time.Duration `yaml:"idle_timeout"`
}

// DatabaseConfig — только PostgreSQL (lib/pq DSN собирается в GetDatabaseDSN).
type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Name     string `yaml:"name"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	SSLMode  string `yaml:"ssl_mode"`
}

// CarbonConfig содержит настройки для Carbon Intensity API
type CarbonConfig struct {
	APIKey       string        `yaml:"api_key"`
	MockMode     bool          `yaml:"mock_mode"`
	CacheTTL     time.Duration `yaml:"cache_ttl"`
	RateLimitRPS int           `yaml:"rate_limit_rps"`
}

// ExecutorConfig содержит настройки исполнителя (Docker)
type ExecutorConfig struct {
	MaxConcurrentJobs int           `yaml:"max_concurrent_jobs"`
	DefaultTimeout    time.Duration `yaml:"default_timeout"`
	DockerSocket      string        `yaml:"docker_socket"`
	CleanupRetention  time.Duration `yaml:"cleanup_retention"`
}

// MetricsConfig содержит настройки метрик
type MetricsConfig struct {
	Enabled        bool   `yaml:"enabled"`
	PrometheusPort int    `yaml:"prometheus_port"`
	Path           string `yaml:"path"`
}

// LoggingConfig содержит настройки логирования
type LoggingConfig struct {
	Level  string `yaml:"level"`  // debug, info, warn, error
	Format string `yaml:"format"` // json, console
	Output string `yaml:"output"` // stdout, file
	File   string `yaml:"file"`   // путь к файлу если output=file
}

// LoadConfig загружает конфигурацию из файла и переменных окружения
func LoadConfig() (*Config, error) {
	cfg := &Config{}

	// 1. Установить значения по умолчанию
	cfg.setDefaults()

	// 2. YAML (опционально): CAWO_CONFIG_PATH или стандартные пути
	if err := cfg.loadFromFile(); err != nil {
		return nil, err
	}

	// 3. Переменные окружения (переопределяют файл)
	cfg.loadFromEnv()
	cfg.applyLegacyEnvs()

	// 4. Валидация
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return cfg, nil
}

// loadFromFile загружает YAML; отсутствие файла — не ошибка.
func (c *Config) loadFromFile() error {
	var paths []string
	if p := strings.TrimSpace(os.Getenv("CAWO_CONFIG_PATH")); p != "" {
		paths = append(paths, p)
	}
	paths = append(paths, "config.yaml", "config.yml", "/etc/cawo/config.yaml")

	for _, filename := range paths {
		if filename == "" {
			continue
		}
		if _, err := os.Stat(filename); err != nil {
			continue
		}
		data, err := os.ReadFile(filename)
		if err != nil {
			return fmt.Errorf("read config %s: %w", filename, err)
		}
		if err := yaml.Unmarshal(data, c); err != nil {
			return fmt.Errorf("parse config %s: %w", filename, err)
		}
		return nil
	}
	return nil
}

func (c *Config) applyLegacyEnvs() {
	if c.Carbon.APIKey == "" {
		if v := os.Getenv("ELECTRICITY_MAPS_API_KEY"); v != "" {
			c.Carbon.APIKey = v
		}
	}
}

// loadFromEnv загружает конфигурацию из переменных окружения
func (c *Config) loadFromEnv() {
	// Server
	if val := os.Getenv("CAWO_SERVER_HOST"); val != "" {
		c.Server.Host = val
	}
	if val := os.Getenv("CAWO_SERVER_PORT"); val != "" {
		if port, err := strconv.Atoi(val); err == nil {
			c.Server.Port = port
		}
	}

	// Database (PostgreSQL)
	if val := os.Getenv("CAWO_DB_HOST"); val != "" {
		c.Database.Host = val
	}
	if val := os.Getenv("CAWO_DB_PORT"); val != "" {
		if port, err := strconv.Atoi(val); err == nil {
			c.Database.Port = port
		}
	}
	if val := os.Getenv("CAWO_DB_NAME"); val != "" {
		c.Database.Name = val
	}
	if val := os.Getenv("CAWO_DB_USER"); val != "" {
		c.Database.User = val
	}
	if val := os.Getenv("CAWO_DB_PASSWORD"); val != "" {
		c.Database.Password = val
	}
	if val := os.Getenv("CAWO_DB_SSL_MODE"); val != "" {
		c.Database.SSLMode = val
	}

	// Carbon
	if val := os.Getenv("CAWO_CARBON_API_KEY"); val != "" {
		c.Carbon.APIKey = val
	}
	if val := os.Getenv("CAWO_CARBON_MOCK_MODE"); val != "" {
		c.Carbon.MockMode = parseBoolEnv(val)
	}

	// Executor
	if val := os.Getenv("CAWO_EXECUTOR_MAX_JOBS"); val != "" {
		if max, err := strconv.Atoi(val); err == nil {
			c.Executor.MaxConcurrentJobs = max
		}
	}
	if val := os.Getenv("CAWO_EXECUTOR_DOCKER_SOCKET"); val != "" {
		c.Executor.DockerSocket = val
	}

	// Metrics
	if val := os.Getenv("CAWO_METRICS_ENABLED"); val != "" {
		c.Metrics.Enabled = parseBoolEnv(val)
	}
	if val := os.Getenv("CAWO_METRICS_PATH"); val != "" {
		c.Metrics.Path = val
	}
	if val := os.Getenv("CAWO_METRICS_PROMETHEUS_PORT"); val != "" {
		if p, err := strconv.Atoi(val); err == nil {
			c.Metrics.PrometheusPort = p
		}
	}

	// Logging
	if val := os.Getenv("CAWO_LOG_LEVEL"); val != "" {
		c.Logging.Level = val
	}
	if val := os.Getenv("CAWO_LOG_FORMAT"); val != "" {
		c.Logging.Format = val
	}
}

// validate проверяет корректность конфигурации
func (c *Config) validate() error {
	if strings.TrimSpace(c.Database.Name) == "" {
		return fmt.Errorf("database name is required (database.name / CAWO_DB_NAME)")
	}

	// Validate server port
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	// Validate timeouts
	if c.Server.ReadTimeout <= 0 {
		return fmt.Errorf("invalid read timeout: %v", c.Server.ReadTimeout)
	}
	if c.Server.WriteTimeout <= 0 {
		return fmt.Errorf("invalid write timeout: %v", c.Server.WriteTimeout)
	}
	if c.Server.IdleTimeout <= 0 {
		return fmt.Errorf("invalid idle timeout: %v", c.Server.IdleTimeout)
	}

	// Validate executor
	if c.Executor.MaxConcurrentJobs <= 0 {
		return fmt.Errorf("invalid max concurrent jobs: %d", c.Executor.MaxConcurrentJobs)
	}
	if c.Executor.DefaultTimeout <= 0 {
		return fmt.Errorf("invalid default timeout: %v", c.Executor.DefaultTimeout)
	}

	// Validate metrics
	if c.Metrics.PrometheusPort < 1 || c.Metrics.PrometheusPort > 65535 {
		return fmt.Errorf("invalid prometheus port: %d", c.Metrics.PrometheusPort)
	}

	// Validate logging level
	validLevels := map[string]bool{
		"debug": true,
		"info":  true,
		"warn":  true,
		"error": true,
	}
	if !validLevels[strings.ToLower(c.Logging.Level)] {
		return fmt.Errorf("invalid log level: %s. Must be debug, info, warn, or error", c.Logging.Level)
	}

	// Validate logging format
	if c.Logging.Format != "json" && c.Logging.Format != "console" {
		return fmt.Errorf("invalid log format: %s. Must be 'json' or 'console'", c.Logging.Format)
	}

	return nil
}

func parseBoolEnv(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// GetDatabaseDSN возвращает DSN для github.com/lib/pq.
func (c *DatabaseConfig) GetDatabaseDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		strings.TrimSpace(c.Host), c.Port, strings.TrimSpace(c.User), c.Password, strings.TrimSpace(c.Name), strings.TrimSpace(c.SSLMode))
}

// String возвращает строковое представление конфигурации (без паролей)
func (c *Config) String() string {
	return fmt.Sprintf(`Server:
  Host: %s
  Port: %d
  Timeouts: Read=%v, Write=%v, Idle=%v
Database (PostgreSQL):
  Host: %s
  Port: %d
  Name: %s
  User: %s
  SSLMode: %s
Carbon:
  MockMode: %v
  CacheTTL: %v
  RateLimit: %d RPS
Executor:
  MaxJobs: %d
  Timeout: %v
  DockerSocket: %s
Metrics:
  Enabled: %v
  PrometheusPort: %d
  Path: %s
Logging:
  Level: %s
  Format: %s
  Output: %s`,
		c.Server.Host, c.Server.Port,
		c.Server.ReadTimeout, c.Server.WriteTimeout, c.Server.IdleTimeout,
		c.Database.Host, c.Database.Port,
		c.Database.Name, c.Database.User, c.Database.SSLMode,
		c.Carbon.MockMode, c.Carbon.CacheTTL, c.Carbon.RateLimitRPS,
		c.Executor.MaxConcurrentJobs, c.Executor.DefaultTimeout, c.Executor.DockerSocket,
		c.Metrics.Enabled, c.Metrics.PrometheusPort, c.Metrics.Path,
		c.Logging.Level, c.Logging.Format, c.Logging.Output)
}
