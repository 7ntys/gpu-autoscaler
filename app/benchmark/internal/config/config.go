package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds the complete benchmark configuration.
type Config struct {
	Name       string           `yaml:"name"`
	Target     TargetConfig     `yaml:"target"`
	Prometheus PrometheusConfig `yaml:"prometheus"`
	Load       LoadConfig       `yaml:"load"`
	Output     OutputConfig     `yaml:"output"`
}

// TargetConfig defines the target service to benchmark.
type TargetConfig struct {
	URL     string            `yaml:"url"`
	Method  string            `yaml:"method"`
	Payload string            `yaml:"payload"`
	Headers map[string]string `yaml:"headers"`
}

// PrometheusConfig defines Prometheus connection and queries.
type PrometheusConfig struct {
	URL     string            `yaml:"url"`
	Timeout time.Duration     `yaml:"timeout"`
	Queries map[string]string `yaml:"queries"`
}

// LoadConfig defines load generation parameters.
type LoadConfig struct {
	Pattern   string        `yaml:"pattern"` // constant, ramp-up, burst, sine
	Duration  time.Duration `yaml:"duration"`
	Warmup    time.Duration `yaml:"warmup"`
	Cooldown  time.Duration `yaml:"cooldown"`
	Workers   int           `yaml:"workers"`
	RPS       int           `yaml:"rps"`
	BurstSize int           `yaml:"burstSize"` // for burst pattern
}

// OutputConfig defines result output settings.
type OutputConfig struct {
	Format string `yaml:"format"` // json, csv, markdown
	Dir    string `yaml:"dir"`
}

// LoadFromFile loads configuration from a YAML file.
func LoadFromFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	cfg.applyDefaults()
	return &cfg, nil
}

// applyDefaults sets sensible defaults for missing values.
func (c *Config) applyDefaults() {
	if c.Target.Method == "" {
		c.Target.Method = "GET"
	}
	if c.Prometheus.Timeout == 0 {
		c.Prometheus.Timeout = 10 * time.Second
	}
	if c.Load.Pattern == "" {
		c.Load.Pattern = "constant"
	}
	if c.Load.Duration == 0 {
		c.Load.Duration = 60 * time.Second
	}
	if c.Load.Workers == 0 {
		c.Load.Workers = 10
	}
	if c.Load.RPS == 0 {
		c.Load.RPS = 100
	}
	if c.Output.Format == "" {
		c.Output.Format = "json"
	}
	if c.Output.Dir == "" {
		c.Output.Dir = "./results"
	}
}

// DefaultConfig returns a minimal default configuration.
func DefaultConfig() *Config {
	cfg := &Config{
		Name: "default-benchmark",
		Target: TargetConfig{
			URL:    "http://localhost:8080/health",
			Method: "GET",
		},
		Prometheus: PrometheusConfig{
			URL:     "http://localhost:9090",
			Timeout: 10 * time.Second,
			Queries: map[string]string{
				"gpu_util": "avg(DCGM_FI_DEV_GPU_UTIL)",
			},
		},
		Load: LoadConfig{
			Pattern:  "constant",
			Duration: 60 * time.Second,
			Workers:  10,
			RPS:      100,
		},
		Output: OutputConfig{
			Format: "json",
			Dir:    "./results",
		},
	}
	return cfg
}
