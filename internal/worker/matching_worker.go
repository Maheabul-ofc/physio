package worker

import (
	"context"
	"log"
	"time"

	"github.com/elvis902/physio-backend/internal/service"
)

// MatchingWorker polls for PENDING booking requests and drives the matching flow.
// The actual therapist selection algorithm (availability, proximity, rating) is
// plugged in separately — this worker calls MatchingService.Match() once a therapist
// has been selected and a session time agreed.
type MatchingWorker struct {
	matchingService service.MatchingService
	pollInterval    time.Duration
}

func NewMatchingWorker(matchingService service.MatchingService, pollInterval time.Duration) *MatchingWorker {
	return &MatchingWorker{
		matchingService: matchingService,
		pollInterval:    pollInterval,
	}
}

// Run starts the polling loop. It exits cleanly when ctx is cancelled (graceful shutdown).
func (w *MatchingWorker) Run(ctx context.Context) {
	log.Println("[MatchingWorker] started")
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.processPendingRequests(ctx)
		case <-ctx.Done():
			log.Println("[MatchingWorker] stopped")
			return
		}
	}
}

// processPendingRequests is called on each tick.
// TODO: implement the full matching algorithm:
//  1. Query PENDING booking requests
//  2. Score and rank available therapists (location, availability, rating)
//  3. Send offer → create booking_attempt (status=SENT, expires_at=NOW()+20s)
//  4. Poll booking_attempt status until ACCEPTED / REJECTED / TIMEOUT
//  5. On ACCEPTED → call w.matchingService.Match(ctx, MatchInput{...})
//  6. On TIMEOUT/REJECTED → try next therapist in priority order
//  7. After all candidates exhausted → escalate to admin
func (w *MatchingWorker) processPendingRequests(ctx context.Context) {
	// Placeholder — matching algorithm will be implemented here
	log.Println("[MatchingWorker] polling for pending requests...")
}
