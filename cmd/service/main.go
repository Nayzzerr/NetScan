package main

import (
	"flag"
	"log/slog"
	"os"

	"NetScan/internal/app"
	"NetScan/internal/config"
	"NetScan/internal/repository"
)

func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "./config/config.yml", "Path to the configuration file")
	flag.Parse()

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg := config.MustLoad(configPath)
	repo := repository.NewClickHouseRepo(cfg.ClickHouse)

	application := app.New(
		log,
		repo,
		cfg.InputFile.Path,
		cfg.App.WorkerCount,
		cfg.App.BatchSize,
	)

	if err := application.Run(); err != nil {
		log.Error("application run failed", "error", err)
		os.Exit(1)
	}
}
