package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func conn(databaseUrl string) (*pgxpool.Pool, error) {
	if databaseUrl == "" {
		databaseUrl = "postgres://giang:12345@127.0.0.1:5432/app_db?sslmode=disable"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseUrl)
	if err != nil {
		return nil, fmt.Errorf("Open database pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("Ping database: %w", err)
	}

	return pool, nil
}
