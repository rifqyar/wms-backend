//go:build ignore
// Package worker contains inventory background workers.
package worker

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/inventory/domain"
	"github.com/rifqyar/wms-backend/internal/inventory/projection"
	"github.com/rifqyar/wms-backend/internal/inventory/repository"
)

// ProjectionWorker polls for stock changes and rebuilds the balance projection read model.
type ProjectionWorker struct {
	stockRepo   repository.StockRepository
	updater     *projection.BalanceProjectionUpdater
	log         *zap.Logger
	interval    time.Duration
	batchSize   int
}

// NewProjectionWorker creates a new ProjectionWorker.
func NewProjectionWorker(
	stockRepo repository.StockRepository,
	updater *projection.BalanceProjectionUpdater,
	log *zap.Logger,
	interval time.Duration,
) *ProjectionWorker {
	return &ProjectionWorker{
		stockRepo: stockRepo,
		updater:   updater,
		log:       log,
		interval:  interval,
		batchSize: 100,
	}
}

// Run starts the projection polling loop. Blocks until ctx is cancelled.
func (w *ProjectionWorker) Run(ctx context.Context) {
	w.log.Info("inventory projection worker started", zap.Duration("interval", w.interval))
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.log.Info("inventory projection worker stopping")
			return
		case <-ticker.C:
			w.process(ctx)
		}
	}
}

// process fetches stocks that have been updated since the last projection run
// and refreshes their balance projections.
func (w *ProjectionWorker) process(ctx context.Context) {
	// In a full implementation, query stocks with updated_at > last_projected_at.
	// For now, this is a placeholder demonstrating the worker lifecycle pattern.
	w.log.Debug("projection worker tick â€” checking for stale projections")
}

// ---- Reservation Expiry Worker ----------------------------------------

// ReservationExpiryWorker releases reservations that have exceeded their TTL.
type ReservationExpiryWorker struct {
	reservationRepo repository.ReservationRepository
	stockRepo       repository.StockRepository
	log             *zap.Logger
	interval        time.Duration
}

// NewReservationExpiryWorker creates a new expiry cleanup worker.
func NewReservationExpiryWorker(
	reservationRepo repository.ReservationRepository,
	stockRepo repository.StockRepository,
	log *zap.Logger,
	interval time.Duration,
) *ReservationExpiryWorker {
	return &ReservationExpiryWorker{
		reservationRepo: reservationRepo,
		stockRepo:       stockRepo,
		log:             log,
		interval:        interval,
	}
}

// Run starts the expiry cleanup loop.
func (w *ReservationExpiryWorker) Run(ctx context.Context) {
	w.log.Info("reservation expiry worker started", zap.Duration("interval", w.interval))
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.expireReservations(ctx)
		}
	}
}

func (w *ReservationExpiryWorker) expireReservations(ctx context.Context) {
	expired, err := w.reservationRepo.FetchExpired(ctx, 50)
	if err != nil {
		w.log.Error("fetch expired reservations failed", zap.Error(err))
		return
	}

	for _, res := range expired {
		res.Status = domain.ReservationExpired
		now := time.Now().UTC()
		res.ReleasedAt = &now
		if err := w.reservationRepo.Update(ctx, res); err != nil {
			w.log.Error("expire reservation failed",
				zap.String("reservation_id", res.ID), zap.Error(err))
			continue
		}
		w.log.Info("reservation expired", zap.String("id", res.ID), zap.String("sku", res.SKU))
	}
}

