package worker

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"go.uber.org/zap"

	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	"github.com/rifqyar/wms-backend/internal/task/domain"
	"github.com/rifqyar/wms-backend/internal/task/repository"
	"github.com/rifqyar/wms-backend/internal/task/usecase"
)

// TaskCompletedEvent payload
type TaskCompletedEvent struct {
	TaskID  uuid.UUID `json:"task_id"`
	UserID  uuid.UUID `json:"user_id"`
}

// OptimizationWorker hooks into system events to trigger the Waveless EWM Engine.
type OptimizationWorker struct {
	engine   *usecase.TaskBatchingEngine
	taskRepo repository.TaskRepository
	log      *zap.Logger
}

func NewOptimizationWorker(engine *usecase.TaskBatchingEngine, taskRepo repository.TaskRepository, log *zap.Logger) *OptimizationWorker {
	return &OptimizationWorker{
		engine:   engine,
		taskRepo: taskRepo,
		log:      log,
	}
}

// HandleTaskCompleted listens for task completions and triggers an optimization cycle.
func (w *OptimizationWorker) HandleTaskCompleted(ctx context.Context, record *int_domain.IntegrationOutbox) error {
	var event TaskCompletedEvent
	if err := json.Unmarshal(record.EventPayload, &event); err != nil {
		w.log.Error("OptimizationWorker: failed to unmarshal TaskCompletedEvent", zap.Error(err))
		return err
	}

	// Fetch the task to know the tenant and warehouse ID
	task, err := w.taskRepo.FindByID(ctx, event.TaskID)
	if err != nil {
		w.log.Warn("OptimizationWorker: task not found", zap.String("task_id", event.TaskID.String()))
		return nil
	}

	w.log.Info("OptimizationWorker: Triggering dynamic optimization cycle", zap.String("trigger_task_id", event.TaskID.String()))

	// Step 1: Execute the AI Reprioritization Hook
	w.executeAIHook(ctx, task.TenantID, task.WarehouseID)

	// Step 2: Run the optimization/interleaving engine
	if err := w.engine.OptimizeQueue(ctx, task.TenantID, task.WarehouseID); err != nil {
		w.log.Error("OptimizationWorker: optimize queue failed", zap.Error(err))
		return err
	}

	return nil
}

// executeAIHook is a placeholder for a complex Machine Learning routing/priority model.
// Currently, it simulates a simplistic reprioritization logic.
func (w *OptimizationWorker) executeAIHook(ctx context.Context, tenantID, warehouseID uuid.UUID) {
	w.log.Debug("OptimizationWorker: Running AI Reprioritization Hook")

	// Get pending tasks
	tasks, err := w.taskRepo.FindQueuedTasks(ctx, tenantID, warehouseID, nil)
	if err != nil {
		w.log.Error("AI Hook failed to fetch queued tasks", zap.Error(err))
		return
	}

	// Simulate AI scoring logic: bump priority of picking tasks
	for i := range tasks {
		t := &tasks[i]
		if t.TaskStatus == domain.TaskStatusPending {
			// Example ML heuristic: If it's a Pick task, slowly increase dynamic priority
			// In reality, this would evaluate SLA deadlines, vehicle types, distance to dock, etc.
			newScore := t.DynamicPriority
			if t.TaskType == domain.TaskTypePicking {
				newScore += 1.5
			} else if t.TaskType == domain.TaskTypePutaway {
				newScore += 0.5
			}

			if newScore != t.DynamicPriority {
				t.DynamicPriority = newScore
				if err := w.taskRepo.Update(ctx, t); err != nil {
					w.log.Error("AI Hook failed to update task priority", zap.Error(err))
				}
			}
		}
	}
}
