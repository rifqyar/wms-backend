package projection

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	task_domain "github.com/rifqyar/wms-backend/internal/task/domain"
)

// TaskCompletedEvent represents the payload when a task is finished.
type TaskCompletedEvent struct {
	TaskID uuid.UUID `json:"task_id"`
	UserID uuid.UUID `json:"user_id"`
}

// WorkerProductivityProjection handles real-time increments to the daily productivity KPI.
type WorkerProductivityProjection struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewWorkerProductivityProjection(db *gorm.DB, log *zap.Logger) *WorkerProductivityProjection {
	return &WorkerProductivityProjection{
		db:  db,
		log: log,
	}
}

func (p *WorkerProductivityProjection) Handle(ctx context.Context, record *int_domain.IntegrationOutbox) error {
	var event TaskCompletedEvent
	if err := json.Unmarshal(record.EventPayload, &event); err != nil {
		p.log.Error("failed to unmarshal TaskCompletedEvent payload", zap.Error(err))
		return err
	}

	// We need the Task to get the warehouse_id and the duration
	var task task_domain.Task
	if err := p.db.WithContext(ctx).First(&task, "id = ?", event.TaskID).Error; err != nil {
		p.log.Warn("worker productivity projection skipped: task not found", zap.String("task_id", event.TaskID.String()))
		return nil
	}

	// Calculate task duration safely
	var durationSecs float64 = 0
	if task.StartedAt != nil && task.CompletedAt != nil {
		durationSecs = task.CompletedAt.Sub(*task.StartedAt).Seconds()
	}

	// CQRS Upsert into worker_daily_productivity
	// We increment tasks_completed. We also accumulate avg_task_duration_secs using an iterative moving average approximation
	// or we just track total_active_hours and tasks_completed and compute avg on the fly.
	// For simplicity, we just add the duration to total_active_hours.
	activeHoursIncrement := durationSecs / 3600.0

	query := `
		INSERT INTO projection.worker_daily_productivity (
			tenant_id, warehouse_id, user_id, record_date,
			tasks_completed, total_active_hours, updated_at
		) VALUES (
			?, ?, ?, CURRENT_DATE,
			1, ?, NOW()
		)
		ON CONFLICT (tenant_id, warehouse_id, user_id, record_date)
		DO UPDATE SET
			tasks_completed = projection.worker_daily_productivity.tasks_completed + 1,
			total_active_hours = projection.worker_daily_productivity.total_active_hours + EXCLUDED.total_active_hours,
			updated_at = NOW();
	`

	err := p.db.WithContext(ctx).Exec(query,
		task.TenantID,
		task.WarehouseID,
		event.UserID,
		activeHoursIncrement,
	).Error

	if err != nil {
		p.log.Error("failed to upsert worker productivity projection", zap.Error(err))
		return err
	}

	p.log.Info("worker productivity projection updated", zap.String("user_id", event.UserID.String()))
	return nil
}

// BinHeatmapProjection increments the heat score for a bin when movement occurs.
type BinHeatmapProjection struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewBinHeatmapProjection(db *gorm.DB, log *zap.Logger) *BinHeatmapProjection {
	return &BinHeatmapProjection{
		db:  db,
		log: log,
	}
}

func (p *BinHeatmapProjection) Handle(ctx context.Context, record *int_domain.IntegrationOutbox) error {
	var event InventoryMovementEvent
	if err := json.Unmarshal(record.EventPayload, &event); err != nil {
		p.log.Error("failed to unmarshal InventoryMovementEvent payload for heatmap", zap.Error(err))
		return err
	}

	// If qty is positive, it's a putaway/receive. If negative, it's a pick.
	var picks, putaways int
	if event.Qty > 0 {
		putaways = 1
	} else if event.Qty < 0 {
		picks = 1
	} else {
		return nil // Zero qty movement
	}

	query := `
		INSERT INTO projection.bin_heatmap (
			tenant_id, warehouse_id, bin_id,
			total_picks, total_putaways, last_activity_date, updated_at
		) VALUES (
			?, ?, ?,
			?, ?, NOW(), NOW()
		)
		ON CONFLICT (tenant_id, warehouse_id, bin_id)
		DO UPDATE SET
			total_picks = projection.bin_heatmap.total_picks + EXCLUDED.total_picks,
			total_putaways = projection.bin_heatmap.total_putaways + EXCLUDED.total_putaways,
			last_activity_date = NOW(),
			heat_score = (projection.bin_heatmap.total_picks + EXCLUDED.total_picks) * 1.5 + (projection.bin_heatmap.total_putaways + EXCLUDED.total_putaways) * 1.0,
			updated_at = NOW();
	`

	err := p.db.WithContext(ctx).Exec(query,
		event.TenantID,
		event.WarehouseID,
		event.BinLocationID,
		picks,
		putaways,
	).Error

	if err != nil {
		p.log.Error("failed to upsert bin heatmap projection", zap.Error(err))
		return err
	}

	p.log.Info("bin heatmap projection updated", zap.String("bin_id", event.BinLocationID.String()))
	return nil
}
