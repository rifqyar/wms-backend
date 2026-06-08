package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/task/domain"
	"github.com/rifqyar/wms-backend/internal/task/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// TaskBatchingEngine implements Waveless Task Optimization.
// It continuously re-evaluates the queue to assign tasks to the optimal workers.
type TaskBatchingEngine struct {
	BaseTaskOrchestration
	LaborRepo repository.LaborRepository
}

func NewTaskBatchingEngine(base BaseTaskOrchestration, laborRepo repository.LaborRepository) *TaskBatchingEngine {
	return &TaskBatchingEngine{
		BaseTaskOrchestration: base,
		LaborRepo:             laborRepo,
	}
}

// OptimizeQueue evaluates pending tasks and available workers to create optimal assignments.
func (e *TaskBatchingEngine) OptimizeQueue(ctx context.Context, tenantID, warehouseID uuid.UUID) error {
	return e.Uow.Do(ctx, func(txCtx context.Context) error {
		// 1. Get all available workers (not fatigued, active)
		workers, err := e.LaborRepo.ListAvailableWorkers(txCtx, tenantID, warehouseID, nil, nil)
		if err != nil {
			return err
		}

		if len(workers) == 0 {
			e.Log.Info("Waveless Engine: No available workers to assign tasks")
			return nil
		}

		// 2. Get high priority queued tasks (Pending and Assigned)
		tasks, err := e.TaskRepo.FindQueuedTasks(txCtx, tenantID, warehouseID, nil)
		if err != nil {
			return err
		}

		// 3. Initialize Congestion Tracking
		// Track how many tasks are active (Assigned) per zone. Limit is 5 per zone.
		zoneActiveCount := make(map[uuid.UUID]int)
		for i := range tasks {
			if tasks[i].TaskStatus == domain.TaskStatusAssigned {
				if tasks[i].SourceZoneID != nil {
					zoneActiveCount[*tasks[i].SourceZoneID]++
				}
				if tasks[i].TargetZoneID != nil {
					zoneActiveCount[*tasks[i].TargetZoneID]++
				}
			}
		}

		// 4. Assign pending tasks to optimal workers
		assignmentsMade := 0

		for i := range tasks {
			task := &tasks[i]
			if task.TaskStatus != domain.TaskStatusPending {
				continue
			}

			// Congestion Avoidance: Skip task if source or target zone is congested (>= 5 active)
			if task.SourceZoneID != nil && zoneActiveCount[*task.SourceZoneID] >= 5 {
				e.Log.Debug("Congestion Avoidance: Skipping task due to SourceZone congestion", zap.String("task_id", task.ID.String()))
				continue
			}
			if task.TargetZoneID != nil && zoneActiveCount[*task.TargetZoneID] >= 5 {
				e.Log.Debug("Congestion Avoidance: Skipping task due to TargetZone congestion", zap.String("task_id", task.ID.String()))
				continue
			}

			// Find best worker for this task (Proximity Routing / Interleaving)
			var bestWorker *domain.WorkerProfile
			var bestWorkerIdx int

			// Pass 1: Proximity match (worker's CurrentZoneID == task's SourceZoneID)
			for j := range workers {
				w := workers[j]
				if !w.CanAcceptTask() || !w.HasSkill(task.TaskType) {
					continue
				}
				// Check ResourceQueueID if task mandates a specific queue
				if task.ResourceQueueID != nil && (w.AssignedQueueID == nil || *w.AssignedQueueID != *task.ResourceQueueID) {
					continue
				}
				// Check proximity
				if w.CurrentZoneID != nil && task.SourceZoneID != nil && *w.CurrentZoneID == *task.SourceZoneID {
					bestWorker = w
					bestWorkerIdx = j
					break
				}
			}

			// Pass 2: Fallback to general availability if no proximity match found
			if bestWorker == nil {
				for j := range workers {
					w := workers[j]
					if !w.CanAcceptTask() || !w.HasSkill(task.TaskType) {
						continue
					}
					if task.ResourceQueueID != nil && (w.AssignedQueueID == nil || *w.AssignedQueueID != *task.ResourceQueueID) {
						continue
					}
					bestWorker = w
					bestWorkerIdx = j
					break
				}
			}

			if bestWorker != nil {
				// Assign task
				task.Assign(bestWorker.UserID)
				if err := e.TaskRepo.Update(txCtx, task); err != nil {
					return err
				}

				now := time.Now().UTC()
				assignment := &domain.TaskAssignment{
					ID:             uuid.New(),
					TaskID:         task.ID,
					AssignedUserID: bestWorker.UserID,
					AssignedAt:     now,
				}
				if err := e.TaskRepo.SaveAssignment(txCtx, assignment); err != nil {
					return err
				}

				history := &domain.TaskHistory{
					ID:        uuid.New(),
					TaskID:    task.ID,
					NewStatus: (*int16)(&task.TaskStatus),
					Remarks:   "Assigned by SAP EWM-Class Orchestration",
					ChangedAt: now,
				}
				if err := e.TaskRepo.SaveHistory(txCtx, history); err != nil {
					return err
				}

				// Update worker profile
				bestWorker.ActiveTasks++
				// Simulate worker moving to the target zone
				bestWorker.CurrentZoneID = task.TargetZoneID
				if err := e.LaborRepo.UpdateWorkerProfile(txCtx, bestWorker); err != nil {
					return err
				}

				// Re-insert updated worker into slice or remove if full
				if !bestWorker.CanAcceptTask() {
					// Remove from available pool
					workers = append(workers[:bestWorkerIdx], workers[bestWorkerIdx+1:]...)
				}

				// Update congestion tracking
				if task.SourceZoneID != nil {
					zoneActiveCount[*task.SourceZoneID]++
				}
				if task.TargetZoneID != nil {
					zoneActiveCount[*task.TargetZoneID]++
				}

				assignmentsMade++
				_ = e.emitOutboxEvent(txCtx, tenantID, task.ID, "Task", "TaskAssigned", map[string]any{
					"task_id": task.ID, "user_id": bestWorker.UserID,
				})
			}
		}

		e.Log.Info("Waveless EWM Engine: Optimization cycle complete", zap.Int("assignments_made", assignmentsMade))
		return nil
	})
}

// ==============================================================================
// Manage Worker Profiles & Forecasts
// ==============================================================================

type UpsertWorkerProfileInput struct {
	UserID             uuid.UUID `json:"user_id"`
	TenantID           uuid.UUID
	WarehouseID        uuid.UUID
	ZoneID             *uuid.UUID `json:"zone_id"`
	MaxConcurrentTasks int        `json:"max_concurrent_tasks"`
	SkillsBitmap       int        `json:"skills_bitmap"`
}

type UpsertWorkerProfileUseCase struct {
	BaseTaskOrchestration
	LaborRepo repository.LaborRepository
}

func NewUpsertWorkerProfileUseCase(base BaseTaskOrchestration, laborRepo repository.LaborRepository) *UpsertWorkerProfileUseCase {
	return &UpsertWorkerProfileUseCase{BaseTaskOrchestration: base, LaborRepo: laborRepo}
}

func (uc *UpsertWorkerProfileUseCase) Execute(ctx context.Context, input UpsertWorkerProfileInput) error {
	profile, err := uc.LaborRepo.FindWorkerProfile(ctx, input.UserID)

	if err != nil {
		// Create new
		profile = &domain.WorkerProfile{
			UserID:             input.UserID,
			TenantID:           input.TenantID,
			WarehouseID:        input.WarehouseID,
			ZoneID:             input.ZoneID,
			MaxConcurrentTasks: input.MaxConcurrentTasks,
			SkillsBitmap:       input.SkillsBitmap,
			IsActive:           true,
			CreatedAt:          time.Now().UTC(),
			UpdatedAt:          time.Now().UTC(),
		}
		return uc.LaborRepo.SaveWorkerProfile(ctx, profile)
	}

	// Update existing
	profile.ZoneID = input.ZoneID
	profile.MaxConcurrentTasks = input.MaxConcurrentTasks
	profile.SkillsBitmap = input.SkillsBitmap
	profile.UpdatedAt = time.Now().UTC()
	return uc.LaborRepo.UpdateWorkerProfile(ctx, profile)
}

type UpsertLaborStandardInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	UserID          uuid.UUID
	TaskType        domain.TaskType `json:"task_type"`
	StandardSeconds float64         `json:"standard_seconds"`
	TravelSeconds   float64         `json:"travel_seconds"`
	EffectiveFrom   *time.Time      `json:"effective_from,omitempty"`
	IsActive        *bool           `json:"is_active,omitempty"`
}

type LaborStandardsUseCase struct {
	BaseTaskOrchestration
	LaborRepo repository.LaborRepository
}

func NewLaborStandardsUseCase(base BaseTaskOrchestration, laborRepo repository.LaborRepository) *LaborStandardsUseCase {
	return &LaborStandardsUseCase{BaseTaskOrchestration: base, LaborRepo: laborRepo}
}

func (uc *LaborStandardsUseCase) List(ctx context.Context, tenantID, warehouseID uuid.UUID) ([]domain.LaborStandard, error) {
	return uc.LaborRepo.ListLaborStandards(ctx, tenantID, warehouseID)
}

func (uc *LaborStandardsUseCase) Upsert(ctx context.Context, input UpsertLaborStandardInput) (*domain.LaborStandard, error) {
	if input.TaskType <= 0 {
		return nil, apperr.ErrValidation("task_type is required")
	}
	if input.StandardSeconds <= 0 {
		return nil, apperr.ErrValidation("standard_seconds must be positive")
	}
	if input.TravelSeconds < 0 {
		return nil, apperr.ErrValidation("travel_seconds must not be negative")
	}
	now := time.Now().UTC()
	effectiveFrom := now
	if input.EffectiveFrom != nil {
		effectiveFrom = *input.EffectiveFrom
	}
	active := true
	if input.IsActive != nil {
		active = *input.IsActive
	}
	standard := &domain.LaborStandard{
		ID: uuid.New(), TenantID: input.TenantID, WarehouseID: input.WarehouseID, TaskType: input.TaskType,
		StandardSeconds: input.StandardSeconds, TravelSeconds: input.TravelSeconds, EffectiveFrom: effectiveFrom,
		IsActive: active, CreatedBy: &input.UserID, CreatedAt: now, UpdatedAt: now,
	}
	if err := uc.LaborRepo.UpsertLaborStandard(ctx, standard); err != nil {
		return nil, err
	}
	return standard, nil
}

// ==============================================================================

type OptimizeQueueInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
}

type TriggerOptimizationUseCase struct {
	Engine *TaskBatchingEngine
}

func NewTriggerOptimizationUseCase(engine *TaskBatchingEngine) *TriggerOptimizationUseCase {
	return &TriggerOptimizationUseCase{Engine: engine}
}

func (uc *TriggerOptimizationUseCase) Execute(ctx context.Context, input OptimizeQueueInput) error {
	// In a real scenario, this might trigger a background job.
	// For API response purposes, we run it synchronously here.
	return uc.Engine.OptimizeQueue(ctx, input.TenantID, input.WarehouseID)
}

// ==============================================================================
// Task Completion Hook to free up worker capacity
// ==============================================================================

// CompleteTaskWithLabor implements task completion and frees the worker's capacity.
type CompleteTaskWithLaborUseCase struct {
	BaseTaskOrchestration
	LaborRepo repository.LaborRepository
}

func NewCompleteTaskWithLaborUseCase(base BaseTaskOrchestration, laborRepo repository.LaborRepository) *CompleteTaskWithLaborUseCase {
	return &CompleteTaskWithLaborUseCase{BaseTaskOrchestration: base, LaborRepo: laborRepo}
}

func (uc *CompleteTaskWithLaborUseCase) Execute(ctx context.Context, taskID uuid.UUID, userID uuid.UUID) error {
	return uc.Uow.Do(ctx, func(txCtx context.Context) error {
		task, err := uc.TaskRepo.FindByID(txCtx, taskID)
		if err != nil {
			return err
		}

		if task.TaskType == domain.TaskTypePutaway {
			return apperr.ErrConflict("Putaway tasks must be confirmed from Putaway Execution so inventory movement is recorded")
		}

		if task.TaskStatus != domain.TaskStatusInProgress {
			return apperr.ErrConflict("Task is not in progress")
		}
		if task.AssignedUserID == nil || *task.AssignedUserID != userID {
			return apperr.ErrConflict("Task is not assigned to you")
		}

		// Complete the task
		oldStatus := int16(task.TaskStatus)
		task.Complete()
		actualSecs := 0.0
		if task.StartedAt != nil && task.CompletedAt != nil {
			actualSecs = task.CompletedAt.Sub(*task.StartedAt).Seconds()
		}
		expectedSecs := actualSecs
		travelSecs := 0.0
		if standard, err := uc.LaborRepo.FindActiveLaborStandard(txCtx, task.TenantID, task.WarehouseID, task.TaskType); err == nil && standard != nil {
			travelSecs = standard.TravelSeconds
			expectedSecs = standard.StandardSeconds + standard.TravelSeconds
		}
		productivityPct := 0.0
		if actualSecs > 0 && expectedSecs > 0 {
			productivityPct = (expectedSecs / actualSecs) * 100
		}
		task.ActualDurationSecs = actualSecs
		task.ExpectedDurationSecs = expectedSecs
		task.TravelTimeSecs = travelSecs
		task.ProductivityPct = productivityPct
		if err := uc.TaskRepo.Update(txCtx, task); err != nil {
			return err
		}
		if err := uc.syncPickingTaskCompleted(txCtx, task, userID); err != nil {
			return err
		}

		// Save history
		now := time.Now().UTC()
		history := &domain.TaskHistory{
			ID:        uuid.New(),
			TaskID:    task.ID,
			OldStatus: &oldStatus,
			NewStatus: (*int16)(&task.TaskStatus),
			ChangedBy: &userID,
			ChangedAt: now,
		}
		if err := uc.TaskRepo.SaveHistory(txCtx, history); err != nil {
			return err
		}

		// Free worker capacity
		worker, err := uc.LaborRepo.FindWorkerProfile(txCtx, userID)
		if err == nil && worker != nil {
			if worker.ActiveTasks > 0 {
				worker.ActiveTasks--
			}
			worker.FatigueLevel += 0.5 // Arbitrary fatigue increment per task
			worker.LastActiveAt = now
			worker.UpdatedAt = now
			if err := uc.LaborRepo.UpdateWorkerProfile(txCtx, worker); err != nil {
				return err
			}
		}

		_ = uc.emitOutboxEvent(txCtx, task.TenantID, task.ID, "Task", "TaskCompleted", map[string]any{
			"task_id": task.ID, "user_id": userID, "task_type": task.TaskType,
			"expected_duration_secs": task.ExpectedDurationSecs,
			"actual_duration_secs":   task.ActualDurationSecs,
			"travel_time_secs":       task.TravelTimeSecs,
			"productivity_pct":       task.ProductivityPct,
		})

		return nil
	})
}
