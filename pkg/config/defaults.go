package config

import "time"

func (c *Config) setDefaults() {
	c.Server = ServerConfig{
		Host:         "localhost",
		Port:         8080,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	c.Database = DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		Name:     "cawo",
		User:     "cawo",
		Password: "",
		SSLMode:  "disable",
	}

	c.Carbon = CarbonConfig{
		MockMode:     true,
		CacheTTL:     5 * time.Minute,
		RateLimitRPS: 10,
	}

	c.Executor = ExecutorConfig{
		MaxConcurrentJobs: 10,
		DefaultTimeout:    30 * time.Minute,
		DockerSocket:      "/var/run/docker.sock",
		CleanupRetention:  24 * time.Hour,
	}

	c.Metrics = MetricsConfig{
		Enabled:        true,
		PrometheusPort: 9090,
		Path:           "/metrics",
	}

	c.Logging = LoggingConfig{
		Level:  "info",
		Format: "console",
		Output: "stdout",
		File:   "cawo.log",
	}
}
