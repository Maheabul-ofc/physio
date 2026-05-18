package db

import (
	"context"
	"time"

	"github.com/elvis902/physio-backend/internal/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

var Pool *pgxpool.Pool

func Init(databaseURL string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error
	Pool, err = pgxpool.New(ctx, databaseURL)
	if err != nil {
		logger.Fatal("Unable to create connection pool", zap.Error(err))
	}

	// Test connection
	err = Pool.Ping(ctx)
	if err != nil {
		logger.Fatal("Unable to connect to database", zap.Error(err))
	}

	logger.Info("Connected to PostgreSQL successfully")
}

func Close() {
	if Pool != nil {
		Pool.Close()
	}
}
