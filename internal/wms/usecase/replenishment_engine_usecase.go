package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	task_domain "github.com/rifqyar/wms-backend/internal/task/domain"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

const (
	ReplenishmentTriggerMinMax = "MIN_MAX"
	ReplenishmentTriggerDemand = "DEMAND"
	ReplenishmentTriggerWave   = "WAVE"
)

type ReplenishmentDemand struct {
	ProductID   uuid.UUID  `json:"product_id"`
	TargetBinID uuid.UUID  `json:"target_bin_id"`
	Qty         float64    `json:"qty"`
	WaveID      *uuid.UUID `json:"wave_id,omitempty"`
}

type ReplenishmentCandidate struct {
	PolicyID           uuid.UUID  `json:"policy_id"`
	ProductID          uuid.UUID  `json:"product_id"`
	SourceBinID        uuid.UUID  `json:"source_bin_id"`
	TargetBinID        uuid.UUID  `json:"target_bin_id"`
	TriggerType        string     `json:"trigger_type"`
	WaveID             *uuid.UUID `json:"wave_id,omitempty"`
	TargetAvailableQty float64    `json:"target_available_qty"`
	SourceAvailableQty float64    `json:"source_available_qty"`
	MinQty             float64    `json:"min_qty"`
	MaxQty             float64    `json:"max_qty"`
	RequestedQty       float64    `json:"requested_qty"`
	TransferQty        float64    `json:"transfer_qty"`
	Priority           int16      `json:"priority"`
	Eligible           bool       `json:"eligible"`
	ExceptionCode      string     `json:"exception_code,omitempty"`
	ExistingTaskID     *uuid.UUID `json:"existing_task_id,omitempty"`
}

type EvaluateReplenishmentInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	TriggerType string
	Demands     []ReplenishmentDemand
}

type EvaluateReplenishmentOutput struct {
	TriggerType    string                   `json:"trigger_type"`
	Candidates     []ReplenishmentCandidate `json:"candidates"`
	ReadyCount     int                      `json:"ready_count"`
	ExceptionCount int                      `json:"exception_count"`
}

type EvaluateReplenishmentUseCase struct {
	BaseReplenishmentUseCase
}

func NewEvaluateReplenishmentUseCase(base BaseReplenishmentUseCase) *EvaluateReplenishmentUseCase {
	return &EvaluateReplenishmentUseCase{BaseReplenishmentUseCase: base}
}

func (uc *EvaluateReplenishmentUseCase) Execute(ctx context.Context, input EvaluateReplenishmentInput) (*EvaluateReplenishmentOutput, error) {
	trigger, err := normalizeReplenishmentTrigger(input.TriggerType)
	if err != nil {
		return nil, err
	}
	policies, err := uc.ReplenRepo.ListActivePolicies(ctx, input.TenantID, input.WarehouseID)
	if err != nil {
		return nil, fmt.Errorf("list replenishment policies: %w", err)
	}
	openTasks, err := uc.TaskRepo.FindQueuedTasks(ctx, input.TenantID, input.WarehouseID, replenishmentTaskType())
	if err != nil {
		return nil, fmt.Errorf("list open replenishment tasks: %w", err)
	}

	output := &EvaluateReplenishmentOutput{TriggerType: trigger, Candidates: []ReplenishmentCandidate{}}
	plannedBySource := make(map[string]float64)
	for _, policy := range policies {
		targetQty, sourceQty, largestSourceLot, err := uc.policyStock(ctx, input, policy)
		if err != nil {
			return nil, err
		}
		sourceKey := policy.ProductID.String() + "|" + policy.SourceBinID.String()
		sourceQty -= plannedBySource[sourceKey]
		if sourceQty < 0 {
			sourceQty = 0
		}
		if largestSourceLot > sourceQty {
			largestSourceLot = sourceQty
		}
		requestedQty, waveID := requiredReplenishmentQty(trigger, policy, targetQty, input.Demands)
		if requestedQty <= 0 {
			continue
		}
		candidate := ReplenishmentCandidate{
			PolicyID: policy.ID, ProductID: policy.ProductID, SourceBinID: policy.SourceBinID, TargetBinID: policy.TargetBinID,
			TriggerType: trigger, WaveID: waveID, TargetAvailableQty: targetQty, SourceAvailableQty: sourceQty,
			MinQty: policy.MinQty, MaxQty: policy.MaxQty, RequestedQty: requestedQty,
			Priority: replenishmentPriority(policy.BasePriority, trigger, requestedQty, policy.MaxQty),
		}
		if existingTask := matchingOpenTask(openTasks, policy); existingTask != nil {
			candidate.ExceptionCode = "OPEN_TASK_EXISTS"
			candidate.ExistingTaskID = &existingTask.ID
			output.Candidates = append(output.Candidates, candidate)
			continue
		}
		switch {
		case largestSourceLot >= requestedQty:
			candidate.TransferQty = requestedQty
			candidate.Eligible = true
			output.ReadyCount++
		case largestSourceLot > 0 && policy.AllowPartial:
			candidate.TransferQty = largestSourceLot
			candidate.Eligible = true
			candidate.ExceptionCode = "PARTIAL_SOURCE_STOCK_OR_LOT"
			output.ReadyCount++
			output.ExceptionCount++
		default:
			candidate.ExceptionCode = "INSUFFICIENT_RESERVE_STOCK"
			output.ExceptionCount++
		}
		if candidate.Eligible {
			plannedBySource[sourceKey] += candidate.TransferQty
		}
		output.Candidates = append(output.Candidates, candidate)
	}
	return output, nil
}

func (uc *EvaluateReplenishmentUseCase) policyStock(ctx context.Context, input EvaluateReplenishmentInput, policy domain.ReplenishmentPolicy) (float64, float64, float64, error) {
	balances, err := uc.StockRepo.FindAvailableByProductAndWarehouse(ctx, input.TenantID, input.WarehouseID, policy.ProductID)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("find policy stock: %w", err)
	}
	var targetQty, sourceQty, largestSourceLot float64
	for _, balance := range balances {
		if balance.BinLocationID == policy.TargetBinID {
			targetQty += balance.QtyAvailable
		}
		if balance.BinLocationID == policy.SourceBinID {
			sourceQty += balance.QtyAvailable
			if balance.QtyAvailable > largestSourceLot {
				largestSourceLot = balance.QtyAvailable
			}
		}
	}
	return targetQty, sourceQty, largestSourceLot, nil
}

type GenerateEngineReplenishmentInput struct {
	EvaluateReplenishmentInput
	UserID uuid.UUID
}

type GenerateEngineReplenishmentOutput struct {
	Evaluation       *EvaluateReplenishmentOutput  `json:"evaluation"`
	Generated        []GenerateReplenishmentOutput `json:"generated"`
	ExceptionsLogged int                           `json:"exceptions_logged"`
}

type GenerateEngineReplenishmentUseCase struct {
	BaseReplenishmentUseCase
	Evaluate *EvaluateReplenishmentUseCase
	Generate *GenerateReplenishmentUseCase
}

func NewGenerateEngineReplenishmentUseCase(base BaseReplenishmentUseCase, evaluate *EvaluateReplenishmentUseCase, generate *GenerateReplenishmentUseCase) *GenerateEngineReplenishmentUseCase {
	return &GenerateEngineReplenishmentUseCase{BaseReplenishmentUseCase: base, Evaluate: evaluate, Generate: generate}
}

func (uc *GenerateEngineReplenishmentUseCase) Execute(ctx context.Context, input GenerateEngineReplenishmentInput) (*GenerateEngineReplenishmentOutput, error) {
	evaluation, err := uc.Evaluate.Execute(ctx, input.EvaluateReplenishmentInput)
	if err != nil {
		return nil, err
	}
	output := &GenerateEngineReplenishmentOutput{Evaluation: evaluation, Generated: []GenerateReplenishmentOutput{}}
	for _, candidate := range evaluation.Candidates {
		if !candidate.Eligible {
			if candidate.ExceptionCode != "" && candidate.ExceptionCode != "OPEN_TASK_EXISTS" {
				if err := uc.saveException(ctx, input, candidate); err != nil {
					return nil, err
				}
				output.ExceptionsLogged++
			}
			continue
		}
		notes := ""
		if candidate.ExceptionCode != "" {
			notes = candidate.ExceptionCode
		}
		generated, err := uc.Generate.Execute(ctx, GenerateReplenishmentInput{
			TenantID: input.TenantID, WarehouseID: input.WarehouseID, UserID: input.UserID,
			ProductID: candidate.ProductID, SourceBinID: candidate.SourceBinID, TargetBinID: candidate.TargetBinID,
			Qty: candidate.TransferQty, Priority: candidate.Priority, PolicyID: &candidate.PolicyID,
			TriggerType: candidate.TriggerType, RequestedQty: candidate.RequestedQty,
			AvailableSourceQty: candidate.SourceAvailableQty, Notes: notes,
		})
		if err != nil {
			return nil, err
		}
		output.Generated = append(output.Generated, *generated)
	}
	return output, nil
}

func (uc *GenerateEngineReplenishmentUseCase) saveException(ctx context.Context, input GenerateEngineReplenishmentInput, candidate ReplenishmentCandidate) error {
	now := time.Now().UTC()
	code := candidate.ExceptionCode
	requestedQty := candidate.RequestedQty
	sourceQty := candidate.SourceAvailableQty
	doc := &domain.Replenishment{
		ID: uuid.New(), TenantID: input.TenantID, WarehouseID: input.WarehouseID,
		ReplenishmentNo:     fmt.Sprintf("RPL-EX-%s-%06d", now.Format("20060102"), now.UnixNano()%1000000),
		ReplenishmentStatus: domain.ReplenishmentStatusException, ProductID: candidate.ProductID,
		SourceBinID: candidate.SourceBinID, TargetBinID: candidate.TargetBinID, Qty: candidate.RequestedQty,
		PolicyID: &candidate.PolicyID, TriggerType: candidate.TriggerType, Priority: candidate.Priority,
		RequestedQty: &requestedQty, AvailableSourceQty: &sourceQty, ShortageQty: requestedQty - sourceQty,
		ExceptionCode: &code, CreatedBy: &input.UserID, CreatedAt: now, UpdatedAt: now,
	}
	if err := uc.ReplenRepo.Save(ctx, doc); err != nil {
		return fmt.Errorf("save replenishment exception: %w", err)
	}
	return uc.emitOutboxEvent(ctx, input.TenantID, doc.ID, "Replenishment", "ReplenishmentExceptionRaised", map[string]any{
		"replenishment_id": doc.ID, "exception_code": code, "requested_qty": requestedQty,
		"source_available_qty": sourceQty, "product_id": candidate.ProductID,
	})
}

func normalizeReplenishmentTrigger(trigger string) (string, error) {
	trigger = strings.ToUpper(strings.TrimSpace(trigger))
	if trigger == "" {
		return ReplenishmentTriggerMinMax, nil
	}
	switch trigger {
	case ReplenishmentTriggerMinMax, ReplenishmentTriggerDemand, ReplenishmentTriggerWave:
		return trigger, nil
	default:
		return "", apperr.ErrBadRequest("trigger_type must be MIN_MAX, DEMAND, or WAVE")
	}
}

func requiredReplenishmentQty(trigger string, policy domain.ReplenishmentPolicy, available float64, demands []ReplenishmentDemand) (float64, *uuid.UUID) {
	if trigger == ReplenishmentTriggerMinMax {
		if available < policy.MinQty {
			return policy.MaxQty - available, nil
		}
		return 0, nil
	}
	var demandQty float64
	var waveID *uuid.UUID
	for _, demand := range demands {
		if demand.ProductID == policy.ProductID && demand.TargetBinID == policy.TargetBinID {
			demandQty += demand.Qty
			if demand.WaveID != nil {
				waveID = demand.WaveID
			}
		}
	}
	if demandQty <= available {
		return 0, waveID
	}
	return demandQty - available, waveID
}

func replenishmentPriority(base int16, trigger string, shortage, maxQty float64) int16 {
	priority := base
	switch trigger {
	case ReplenishmentTriggerWave:
		priority += 30
	case ReplenishmentTriggerDemand:
		priority += 20
	default:
		priority += 10
	}
	if maxQty > 0 {
		priority += int16((shortage / maxQty) * 20)
	}
	if priority > 99 {
		return 99
	}
	if priority < 1 {
		return 1
	}
	return priority
}

func matchingOpenTask(tasks []task_domain.Task, policy domain.ReplenishmentPolicy) *task_domain.Task {
	for i := range tasks {
		if tasks[i].TargetBinID != nil && tasks[i].SourceBinID != nil &&
			*tasks[i].TargetBinID == policy.TargetBinID && *tasks[i].SourceBinID == policy.SourceBinID {
			return &tasks[i]
		}
	}
	return nil
}

func replenishmentTaskType() *task_domain.TaskType {
	taskType := task_domain.TaskTypeReplenishment
	return &taskType
}
