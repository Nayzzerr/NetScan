package worker

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	"NetScan/internal/model"
	"NetScan/internal/repository"

	"github.com/ClickHouse/clickhouse-go/v2"
)

type Worker struct {
	id        int
	log       *slog.Logger
	repo      *repository.ClickHouseRepo
	batchSize int
}

func New(id int, log *slog.Logger, repo *repository.ClickHouseRepo, batchSize int) *Worker {
	return &Worker{
		id:        id,
		log:       log,
		repo:      repo,
		batchSize: batchSize,
	}
}

func (w *Worker) Run(ctx context.Context, wg *sync.WaitGroup, linesChan <-chan []byte) {
	defer wg.Done()
	w.log.Info("Worker started", "id", w.id)

	conn, err := w.repo.NewConn(ctx)
	if err != nil {
		w.log.Error("worker failed to connect to ClickHouse", "id", w.id, "error", err)
		return
	}
	defer conn.Close()

	batch := make([]model.ScanResult, 0, w.batchSize)
	totalSavedByWorker := 0

	for line := range linesChan {
		if len(line) == 0 {
			continue
		}

		var result model.ScanResult
		if err := json.Unmarshal(line, &result); err != nil {
			w.log.Error("failed to unmarshal json line", "worker_id", w.id, "error", err)
			continue
		}

		batch = append(batch, result)

		if len(batch) >= w.batchSize {
			w.saveBatch(ctx, conn, batch, &totalSavedByWorker)
			batch = batch[:0]
		}
	}

	if len(batch) > 0 {
		w.saveBatch(ctx, conn, batch, &totalSavedByWorker)
	}

	w.log.Info("Worker finished", "id", w.id, "total_saved", totalSavedByWorker)
}

func (w *Worker) saveBatch(ctx context.Context, conn clickhouse.Conn, batch []model.ScanResult, totalSaved *int) {
	if err := w.repo.SaveBatch(ctx, conn, batch); err != nil {
		w.log.Error("failed to save batch", "worker_id", w.id, "error", err)
	} else {
		*totalSaved += len(batch)
		w.log.Info("Saved batch to ClickHouse",
			"worker_id", w.id,
			"count", len(batch),
			"total_saved_by_worker", *totalSaved,
		)
	}
}
