package matching

import (
	"context"
	"time"

	"github.com/elvis902/physio-backend/internal/logger"
	"go.uber.org/zap"
)

type MatchingWorker struct {
	svc          MatchingService
	pollInterval time.Duration
}

func NewMatchingWorker(svc MatchingService, pollInterval time.Duration) *MatchingWorker {
	return &MatchingWorker{
		svc:          svc,
		pollInterval: pollInterval,
	}
}

func (w *MatchingWorker) Run(ctx context.Context) {
	logger.Info("Modular MatchingWorker started", zap.Duration("pollInterval", w.pollInterval))
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.processPendingRequests(ctx)
		case <-ctx.Done():
			logger.Info("Modular MatchingWorker stopping...")
			return
		}
	}
}

func (w *MatchingWorker) processPendingRequests(ctx context.Context) {
	// Polling logic for pending requests
	// This will call the algorithm in the future
	logger.Info("MatchingWorker polling for pending requests (modular)...")
}
