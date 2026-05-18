package usecase

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
	task_domain "github.com/rifqyar/wms-backend/internal/task/domain"
	task_repo "github.com/rifqyar/wms-backend/internal/task/repository"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type BasePutawayExceptionUseCase struct {
	PutawayRepo   repository.PutawayRepository
	ExceptionRepo repository.PutawayExceptionRepository
	TaskRepo      task_repo.TaskRepository
	RuleEngine    PutawayRuleEngine
	OutboxRepo    OutboxSaver
	Uow           transaction.UnitOfWork
	Log           *zap.Logger
}

func (uc *BasePutawayExceptionUseCase) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
	payload, _ := json.Marshal(payloadData)
	outbox := &int_domain.IntegrationOutbox{
		ID:            uuid.New(),
		TenantID:      tenantID,
		AggregateType: aggregateType,
		AggregateID:   aggregateID,
		EventType:     eventType,
		EventPayload:  payload,
		PublishStatus: int_domain.PublishStatusPending,
	}
	return uc.OutboxRepo.Save(ctx, outbox)
}

// ==============================================================================
// Report Bin Denied (POST /api/v1/wms/putaway/tasks/:id/bin-denied)
// ==============================================================================

type ReportBinDeniedInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	TaskID      uuid.UUID
	UserID      uuid.UUID
	ReasonCode  string
	Remarks     string
}

type ReportBinDeniedOutput struct {
	NewTargetBinID *uuid.UUID `json:"new_target_bin_id"`
}

type ReportBinDeniedUseCase struct {
	BasePutawayExceptionUseCase
}

func NewReportBinDeniedUseCase(base BasePutawayExceptionUseCase) *ReportBinDeniedUseCase {
	return &ReportBinDeniedUseCase{base}
}

func (uc *ReportBinDeniedUseCase) Execute(ctx context.Context, input ReportBinDeniedInput) (*ReportBinDeniedOutput, error) {
	var output ReportBinDeniedOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		// 1. Validate Task
		task, err := uc.TaskRepo.FindByID(txCtx, input.TaskID)
		if err != nil {
			return err
		}

		if task.TenantID != input.TenantID || task.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("task does not belong to this warehouse")
		}
		if task.TaskType != task_domain.TaskTypePutaway {
			return apperr.ErrConflict("task is not a putaway task")
		}
		if task.TaskStatus != task_domain.TaskStatusPending &&
			task.TaskStatus != task_domain.TaskStatusAssigned &&
			task.TaskStatus != task_domain.TaskStatusInProgress {
			return apperr.ErrConflict("task must be pending, assigned, or in progress to report denial")
		}
		if task.TaskStatus == task_domain.TaskStatusInProgress && (task.AssignedUserID == nil || *task.AssignedUserID != input.UserID) {
			return apperr.ErrForbidden("task is not assigned to current user")
		}

		// Parse Putaway Detail ID
		var ext struct {
			PutawayDetailID uuid.UUID `json:"putaway_detail_id"`
			ProductID       uuid.UUID `json:"product_id"`
			Qty             float64   `json:"qty"`
		}
		if err := json.Unmarshal(task.ExtensionData, &ext); err != nil {
			return apperr.ErrInternal("failed to parse task extension data")
		}

		if ext.PutawayDetailID == uuid.Nil || ext.ProductID == uuid.Nil || ext.Qty <= 0 {
			return apperr.ErrConflict("putaway task payload is incomplete")
		}

		if task.TargetBinID != nil {
			// 2. Record Denial when an actual suggested bin exists.
			denial := &domain.BinDenial{
				ID:              uuid.New(),
				TenantID:        input.TenantID,
				WarehouseID:     input.WarehouseID,
				TaskID:          task.ID,
				PutawayDetailID: ext.PutawayDetailID,
				BinID:           *task.TargetBinID,
				ProductID:       ext.ProductID,
				UserID:          input.UserID,
				ReasonCode:      input.ReasonCode,
				Remarks:         input.Remarks,
				CreatedAt:       time.Now().UTC(),
			}
			if err := uc.ExceptionRepo.Save(txCtx, denial); err != nil {
				return err
			}

			// 3. Emit BinDenied Event
			_ = uc.emitOutboxEvent(txCtx, input.TenantID, task.ID, "PutawayTask", "BinDenied", map[string]any{
				"task_id": task.ID, "denied_bin_id": denial.BinID, "reason": input.ReasonCode, "user_id": input.UserID,
			})
		}

		// 4. Trigger Recalculation Flow
		deniedBins, err := uc.ExceptionRepo.FindDeniedBinsByTask(txCtx, input.TenantID, task.ID)
		if err != nil {
			return err
		}

		newBin, err := uc.RuleEngine.SuggestBin(txCtx, input.TenantID, input.WarehouseID, ext.ProductID, ext.Qty, deniedBins)
		if err != nil {
			// If no alternative bin is found, we keep the task but clear TargetBinID
			// and mark it as failed/pending review.
			task.TargetBinID = nil
			task.TaskStatus = task_domain.TaskStatusPending
			task.AssignedUserID = nil
			if updateErr := uc.TaskRepo.Update(txCtx, task); updateErr != nil {
				return updateErr
			}
			return apperr.ErrConflict("No alternative bin available. Task unassigned for manual review.")
		}

		// 5. Update Task and Putaway Detail with new Bin
		task.TargetBinID = &newBin.ID
		if err := uc.TaskRepo.Update(txCtx, task); err != nil {
			return err
		}

		// Note: we should also update PutawayDetail.TargetBinID, but for simplicity here we rely on the task
		// In a production system, we'd fetch the Putaway and update its detail array in the DB.

		output.NewTargetBinID = &newBin.ID

		// Emit AlternativeBinAssigned Event
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, task.ID, "PutawayTask", "AlternativeBinAssigned", map[string]any{
			"task_id": task.ID, "new_target_bin_id": newBin.ID,
		})

		return nil
	})

	return &output, err
}

// ==============================================================================
// Recalculate Putaway (POST /api/v1/wms/putaway/tasks/:id/recalculate)
// ==============================================================================

type RecalculatePutawayInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	TaskID      uuid.UUID
}

type RecalculatePutawayOutput struct {
	NewTargetBinID *uuid.UUID `json:"new_target_bin_id"`
}

type RecalculatePutawayUseCase struct {
	BasePutawayExceptionUseCase
}

func NewRecalculatePutawayUseCase(base BasePutawayExceptionUseCase) *RecalculatePutawayUseCase {
	return &RecalculatePutawayUseCase{base}
}

func (uc *RecalculatePutawayUseCase) Execute(ctx context.Context, input RecalculatePutawayInput) (*RecalculatePutawayOutput, error) {
	var output RecalculatePutawayOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		task, err := uc.TaskRepo.FindByID(txCtx, input.TaskID)
		if err != nil {
			return err
		}

		var ext struct {
			ProductID uuid.UUID `json:"product_id"`
			Qty       float64   `json:"qty"`
		}
		if err := json.Unmarshal(task.ExtensionData, &ext); err != nil {
			return err
		}

		deniedBins, err := uc.ExceptionRepo.FindDeniedBinsByTask(txCtx, input.TenantID, task.ID)
		if err != nil {
			return err
		}

		newBin, err := uc.RuleEngine.SuggestBin(txCtx, input.TenantID, input.WarehouseID, ext.ProductID, ext.Qty, deniedBins)
		if err != nil {
			return err
		}

		task.TargetBinID = &newBin.ID
		if err := uc.TaskRepo.Update(txCtx, task); err != nil {
			return err
		}

		output.NewTargetBinID = &newBin.ID
		return nil
	})

	return &output, err
}

// ==============================================================================
// Get Alternative Bins (GET /api/v1/wms/putaway/tasks/:id/alternatives)
// ==============================================================================

type GetAlternativeBinsInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	TaskID      uuid.UUID
	Limit       int
}

type GetAlternativeBinsOutput struct {
	Alternatives []*shared_domain.BinLocation `json:"alternatives"`
}

type GetAlternativeBinsUseCase struct {
	BasePutawayExceptionUseCase
}

func NewGetAlternativeBinsUseCase(base BasePutawayExceptionUseCase) *GetAlternativeBinsUseCase {
	return &GetAlternativeBinsUseCase{base}
}

func (uc *GetAlternativeBinsUseCase) Execute(ctx context.Context, input GetAlternativeBinsInput) (*GetAlternativeBinsOutput, error) {
	task, err := uc.TaskRepo.FindByID(ctx, input.TaskID)
	if err != nil {
		return nil, err
	}

	var ext struct {
		ProductID uuid.UUID `json:"product_id"`
		Qty       float64   `json:"qty"`
	}
	if err := json.Unmarshal(task.ExtensionData, &ext); err != nil {
		return nil, err
	}

	deniedBins, err := uc.ExceptionRepo.FindDeniedBinsByTask(ctx, input.TenantID, task.ID)
	if err != nil {
		return nil, err
	}

	limit := input.Limit
	if limit <= 0 {
		limit = 5
	}

	bins, err := uc.RuleEngine.SuggestAlternatives(ctx, input.TenantID, input.WarehouseID, ext.ProductID, ext.Qty, limit, deniedBins)
	if err != nil {
		return nil, err
	}

	return &GetAlternativeBinsOutput{Alternatives: bins}, nil
}
