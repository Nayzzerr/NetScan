package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type AppConfig struct {
	BatchSize   int `yaml:"batch_size"`
	WorkerCount int `yaml:"worker_count"`
}
type ClickHouseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Database string `yaml:"database"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
}
type FileConfig struct {
	Path string `yaml:"path"`
}
type Config struct {
	InputFile  FileConfig       `yaml:"input_file"`
	ClickHouse ClickHouseConfig `yaml:"clickhouse"`
	App        AppConfig        `yaml:"app"`
}

func Load(configPath string) (*Config, error) {
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file does not exist at path: %s", configPath)
	}

	configFile, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file at %s: %w", configPath, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(configFile, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if cfg.App.BatchSize <= 0 {
		return nil, fmt.Errorf("invalid configuration: batch_size must be a positive integer, but got %d", cfg.App.BatchSize)
	}
	if cfg.App.WorkerCount <= 0 {
		return nil, fmt.Errorf("invalid configuration: worker_count must be a positive integer, but got %d", cfg.App.WorkerCount)
	}

	return &cfg, nil
}
