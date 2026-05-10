package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/task/domain"
	"github.com/rifqyar/wms-backend/internal/task/repository"
)

// TaskTimeoutScannerUseCase scans for stale tasks and resets them.
type TaskTimeoutScannerUseCase struct {
	BaseTaskOrchestration
	LaborRepo repository.LaborRepository
}

func NewTaskTimeoutScannerUseCase(base BaseTaskOrchestration, laborRepo repository.LaborRepository) *TaskTimeoutScannerUseCase {
	return &TaskTimeoutScannerUseCase{
		BaseTaskOrchestration: base,
		LaborRepo:             laborRepo,
	}
}

func (uc *TaskTimeoutScannerUseCase) Execute(ctx context.Context, timeoutDuration time.Duration) (int, error) {
	var resetCount int

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		tasks, err := uc.TaskRepo.FindTimedOutTasks(txCtx, timeoutDuration)
		if err != nil {
			return err
		}

		if len(tasks) == 0 {
			uc.Log.Debug("No timed out tasks found")
			return nil
		}

		for _, task := range tasks {
			oldStatus := task.TaskStatus
			var assignedUserID *uuid.UUID

			if task.AssignedUserID != nil {
				assignedUserID = task.AssignedUserID
			}

			// Reset task to pending
			task.TaskStatus = domain.TaskStatusPending
			task.AssignedUserID = nil
			task.StartedAt = nil
			task.AssignedDeviceID = nil

			if err := uc.TaskRepo.Update(txCtx, &task); err != nil {
				return err
			}

			// Free worker capacity if they were assigned
			if assignedUserID != nil {
				worker, err := uc.LaborRepo.FindWorkerProfile(txCtx, *assignedUserID)
				if err == nil && worker != nil {
					if worker.ActiveTasks > 0 {
						worker.ActiveTasks--
						worker.UpdatedAt = time.Now().UTC()
						_ = uc.LaborRepo.UpdateWorkerProfile(txCtx, worker)
					}
				}
			}

			// Record history
			_ = uc.recordHistory(txCtx, task.ID, oldStatus, domain.TaskStatusPending, "Task reset due to timeout / scanner disconnect", nil)

			// Emit event
			_ = uc.emitOutboxEvent(txCtx, task.TenantID, task.ID, "Task", "TaskTimeoutReset", map[string]any{
				"task_id":          task.ID,
				"previous_user_id": assignedUserID,
				"duration":         timeoutDuration.String(),
			})

			resetCount++
		}

		uc.Log.Info("Task timeout scanner completed", zap.Int("tasks_reset", resetCount))
		return nil
	})

	return resetCount, err
}
