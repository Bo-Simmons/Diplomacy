package database

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type HealthStatus struct {
	Status     string
	ServerTime time.Time
}

func Open(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}

	poolConfig.MaxConns = 5
	poolConfig.MinConns = 0
	poolConfig.MaxConnLifetime = 30 * time.Minute
	poolConfig.MaxConnIdleTime = 5 * time.Minute

	return pgxpool.NewWithConfig(ctx, poolConfig)
}

func Ping(ctx context.Context, databasePool *pgxpool.Pool) error {
	return databasePool.Ping(ctx)
}

func CheckHealth(ctx context.Context, databasePool *pgxpool.Pool) (HealthStatus, error) {
	var serverTime time.Time

	err := databasePool.QueryRow(ctx, "SELECT NOW()").Scan(&serverTime)
	if err != nil {
		return HealthStatus{Status: "unavailable"}, err
	}

	return HealthStatus{
		Status:     "ok",
		ServerTime: serverTime,
	}, nil
}
