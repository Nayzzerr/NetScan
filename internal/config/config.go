package config

import (
	"log"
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

func MustLoad(configPath string) *Config {
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("config file does not exist at path: %s", configPath)
	}

	configFile, err := os.ReadFile(configPath)
	if err != nil {
		log.Fatalf("failed to read config file at %s: %v", configPath, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(configFile, &cfg); err != nil {
		log.Fatalf("failed to parse config file: %v", err)
	}

	if cfg.App.BatchSize <= 0 {
		log.Fatalf("invalid configuration: batch_size must be a positive integer, but got %d", cfg.App.BatchSize)
	}
	if cfg.App.WorkerCount <= 0 {
		log.Fatalf("invalid configuration: worker_count must be a positive integer, but got %d", cfg.App.WorkerCount)
	}

	return &cfg
}
