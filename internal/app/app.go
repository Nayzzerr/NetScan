package app

import (
	"context"
	"log/slog"
	"sync"

	"NetScan/internal/parser"
	"NetScan/internal/repository"
	"NetScan/internal/worker"
)

type App struct {
	log         *slog.Logger
	repo        *repository.ClickHouseRepo
	filePath    string
	workerCount int
	batchSize   int
}

func New(log *slog.Logger, repo *repository.ClickHouseRepo, filePath string, workerCount, batchSize int) *App {
	return &App{
		log:         log,
		repo:        repo,
		filePath:    filePath,
		workerCount: workerCount,
		batchSize:   batchSize,
	}
}

func (a *App) Run() error {
	a.log.Info("Starting application", "workers", a.workerCount)
	linesChan := make(chan []byte, a.workerCount*a.batchSize)

	var wg sync.WaitGroup
	for i := 1; i <= a.workerCount; i++ {
		workerInstance := worker.New(i, a.log, a.repo, a.batchSize)
		wg.Add(1)
		go workerInstance.Run(context.Background(), &wg, linesChan)
	}

	if err := parser.StreamLinesFromFile(a.filePath, linesChan); err != nil {
		a.log.Error("fatal file reading error", "error", err)
		return err
	}

	wg.Wait()

	a.log.Info("All workers finished. Application completed successfully.")
	return nil
}
