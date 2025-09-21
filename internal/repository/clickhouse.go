package repository

import (
	"context"
	"fmt"
	"time"

	"NetScan/internal/config"
	"NetScan/internal/model"

	"github.com/ClickHouse/clickhouse-go/v2"
)

type ClickHouseRepo struct {
	dbCfg config.ClickHouseConfig
}

func NewClickHouseRepo(dbCfg config.ClickHouseConfig) *ClickHouseRepo {
	return &ClickHouseRepo{
		dbCfg: dbCfg,
	}
}

func (r *ClickHouseRepo) NewConn(ctx context.Context) (clickhouse.Conn, error) {
	addr := fmt.Sprintf("%s:%d", r.dbCfg.Host, r.dbCfg.Port)

	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{addr},
		Auth: clickhouse.Auth{
			Database: r.dbCfg.Database,
			Username: r.dbCfg.User,
			Password: r.dbCfg.Password,
		},
		ClientInfo: clickhouse.ClientInfo{
			Products: []struct {
				Name    string
				Version string
			}{
				{Name: "parser-service", Version: "1.0"},
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open clickhouse connection: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := conn.Ping(pingCtx); err != nil {
		conn.Close()
		return nil, fmt.Errorf("clickhouse ping failed: %w", err)
	}

	return conn, nil
}

func (r *ClickHouseRepo) SaveBatch(ctx context.Context, conn clickhouse.Conn, results []model.ScanResult) error {
	batch, err := conn.PrepareBatch(ctx, "INSERT INTO network_scans.scan_results")
	if err != nil {
		return fmt.Errorf("failed to prepare batch: %w", err)
	}

	for i := range results {
		values := results[i].ToClickHouseValues()
		if err := batch.Append(values...); err != nil {
			return fmt.Errorf("failed to append row to batch: %w", err)
		}
	}

	return batch.Send()
}
