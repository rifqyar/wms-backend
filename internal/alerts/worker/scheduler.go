package worker

import (
	"context"
	"time"

	alertUC "github.com/rifqyar/wms-backend/internal/alerts/usecase"
	"go.uber.org/zap"
)

type Scheduler struct {
	engine     *alertUC.AlertEngine
	log        *zap.Logger
	interval   time.Duration
	workerName string
}

func NewScheduler(engine *alertUC.AlertEngine, log *zap.Logger, interval time.Duration) *Scheduler {
	if interval <= 0 {
		interval = time.Minute
	}
	return &Scheduler{
		engine:     engine,
		log:        log,
		interval:   interval,
		workerName: "alert_rule_engine",
	}
}

func (s *Scheduler) Run(ctx context.Context) {
	s.log.Info("alert rule engine started", zap.Duration("interval", s.interval))
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.log.Info("alert rule engine stopping")
			return
		case <-ticker.C:
			if err := s.engine.EvaluateScheduledRules(ctx); err != nil {
				s.log.Error("alert scheduled evaluation failed", zap.String("worker", s.workerName), zap.Error(err))
			}
		}
	}
}
