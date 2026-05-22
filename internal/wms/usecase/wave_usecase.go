package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	task_domain "github.com/rifqyar/wms-backend/internal/task/domain"
	task_repo "github.com/rifqyar/wms-backend/internal/task/repository"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// ---- Base Wave Use Case ----

type BaseWaveUseCase struct {
	OutboundRepo repository.OutboundRepository
	WaveRepo     repository.WaveRepository
	PickingRepo  repository.PickingRepository
	TaskRepo     task_repo.TaskRepository
	LoadPlanRepo repository.LoadPlanRepository
	OutboxRepo   OutboxSaver
	Uow          transaction.UnitOfWork
	Log          *zap.Logger
}

func (uc *BaseWaveUseCase) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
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

// Wave grouping criteria passed by the caller.
type WaveGroupingCriteria struct {
	Strategy         string     `json:"strategy,omitempty"`
	ShipmentDate     *time.Time `json:"shipment_date,omitempty"`
	TruckDeparture   *time.Time `json:"truck_departure,omitempty"`
	CarrierID        *uuid.UUID `json:"carrier_id,omitempty"`
	RouteID          *string    `json:"route_id,omitempty"`
	CarrierRoute     *string    `json:"carrier_route,omitempty"`
	CustomerPriority *int       `json:"customer_priority,omitempty"`
	SLADeadline      *time.Time `json:"sla_deadline,omitempty"`
	WarehouseZone    *string    `json:"warehouse_zone,omitempty"`
	ZoneCodes        []string   `json:"zone_codes,omitempty"`
	OrderPriority    *int       `json:"order_priority,omitempty"`
	PriorityLevels   []int16    `json:"priority_levels,omitempty"`
	TemperatureClass *string    `json:"temperature_class,omitempty"`
	ProductCategory  *string    `json:"product_category,omitempty"`
	MaxOrders        *int       `json:"max_orders,omitempty"`
	MaxLines         *int       `json:"max_lines,omitempty"`
	MaxWorkload      *float64   `json:"max_estimated_workload,omitempty"`
}

// ---- Generate Wave ----

type GenerateWaveInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	WaveType    *int16               `json:"wave_type,omitempty"`
	Priority    *int16               `json:"priority,omitempty"`
	Plan        bool                 `json:"plan,omitempty"`
	Grouping    WaveGroupingCriteria `json:"grouping"`
	OutboundIDs []uuid.UUID          `json:"outbound_ids"`
	UserID      uuid.UUID
}

type GenerateWaveOutput struct {
	WaveID            uuid.UUID            `json:"wave_id"`
	WaveNo            string               `json:"wave_no"`
	TotalOrders       int                  `json:"total_orders"`
	TotalLines        int                  `json:"total_lines"`
	TotalQty          float64              `json:"total_qty"`
	OutboundIDs       []uuid.UUID          `json:"outbound_ids"`
	GeneratedWaves    []WaveGeneratedItem  `json:"generated_waves"`
	IncludedOutbounds []WaveIncludedItem   `json:"included_outbounds"`
	ExcludedOutbounds []WaveExcludedItem   `json:"excluded_outbounds"`
	WorkloadEstimate  float64              `json:"workload_estimate"`
	Warnings          []string             `json:"warnings"`
	GroupingReason    string               `json:"grouping_reason"`
}

type WaveGeneratedItem struct {
	WaveID      uuid.UUID `json:"wave_id"`
	WaveNo      string    `json:"wave_no"`
	TotalOrders int       `json:"total_orders"`
	TotalLines  int       `json:"total_lines"`
	TotalQty    float64   `json:"total_qty"`
}

type WaveIncludedItem struct {
	OutboundID uuid.UUID `json:"outbound_id"`
	OutboundNo string    `json:"outbound_no"`
	Reason     string    `json:"reason"`
	Lines      int       `json:"lines"`
	Qty        float64   `json:"qty"`
}

type WaveExcludedItem struct {
	OutboundID *uuid.UUID `json:"outbound_id,omitempty"`
	OutboundNo string     `json:"outbound_no,omitempty"`
	Reason     string     `json:"reason"`
}

type GenerateWaveUseCase struct {
	BaseWaveUseCase
}

func NewGenerateWaveUseCase(base BaseWaveUseCase) *GenerateWaveUseCase {
	return &GenerateWaveUseCase{BaseWaveUseCase: base}
}

func (uc *GenerateWaveUseCase) Execute(ctx context.Context, input GenerateWaveInput) (*GenerateWaveOutput, error) {
	output := &GenerateWaveOutput{
		OutboundIDs:       make([]uuid.UUID, 0, len(input.OutboundIDs)),
		GeneratedWaves:    make([]WaveGeneratedItem, 0, 1),
		IncludedOutbounds: make([]WaveIncludedItem, 0),
		ExcludedOutbounds: make([]WaveExcludedItem, 0),
		Warnings:          make([]string, 0),
	}

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		if len(input.OutboundIDs) == 0 {
			selected, excluded, err := uc.selectOptimizedWaveOutbounds(txCtx, input, output)
			if err != nil {
				return err
			}
			input.OutboundIDs = selected
			output.ExcludedOutbounds = append(output.ExcludedOutbounds, excluded...)
		}
		if len(input.OutboundIDs) == 0 {
			return apperr.ErrConflict("no eligible outbound requests matched the wave grouping criteria")
		}

		now := time.Now().UTC()
		waveNo := fmt.Sprintf("WV-%s-%d", now.Format("20060102"), now.UnixNano()%100000)

		waveType := domain.WaveTypeManual
		if input.WaveType != nil {
			waveType = domain.WaveType(*input.WaveType)
		}

		priority := int16(3)
		if input.Priority != nil {
			priority = *input.Priority
		}

		groupingJSON, _ := json.Marshal(input.Grouping)

		totalOrders := 0
		var totalLines int
		var totalQty float64

		waveOrders := make([]domain.WaveOrder, 0, len(input.OutboundIDs))

		for _, outboundID := range input.OutboundIDs {
			header, err := uc.OutboundRepo.FindHeaderByID(txCtx, outboundID)
			if err != nil {
				return fmt.Errorf("find outbound %s: %w", outboundID, err)
			}
			if header.TenantID != input.TenantID {
				return apperr.ErrForbidden("outbound does not belong to tenant")
			}
			if header.WarehouseID != input.WarehouseID {
				return apperr.ErrForbidden("outbound does not belong to warehouse")
			}
			if header.OutboundStatus == domain.OutboundStatusCancelled {
				return apperr.ErrConflict("cannot add cancelled outbound to wave")
			}
			if header.OutboundStatus != domain.OutboundStatusConfirmed {
				return apperr.ErrConflict("only confirmed, allocated outbound requests can be added to a wave")
			}

			if header.WaveID != nil {
				return apperr.ErrConflict("outbound already assigned to a wave")
			}

			eligibleLines := 0
			var eligibleQty float64
			for _, d := range header.Details {
				if d.LineStatus == domain.OutboundLineAllocated || d.LineStatus == domain.OutboundLinePartial {
					if d.SourceBinID == nil {
						return apperr.ErrConflict("allocated outbound line is missing source bin")
					}
					eligibleLines++
					eligibleQty += d.OrderedQty
				}
			}
			if eligibleLines == 0 {
				return apperr.ErrConflict("outbound has no allocated lines eligible for wave planning")
			}
			totalOrders++
			totalLines += eligibleLines
			totalQty += eligibleQty
			output.WorkloadEstimate += estimateWaveWorkload(eligibleLines, eligibleQty)
			output.IncludedOutbounds = append(output.IncludedOutbounds, WaveIncludedItem{
				OutboundID: outboundID,
				OutboundNo: header.OutboundNo,
				Reason:     groupingReason(input.Grouping),
				Lines:      eligibleLines,
				Qty:        eligibleQty,
			})

			waveOrder := domain.WaveOrder{
				ID:               uuid.New(),
				TenantID:         input.TenantID,
				WaveID:           uuid.Nil, // will be set after wave creation
				OutboundHeaderID: outboundID,
			}
			waveOrders = append(waveOrders, waveOrder)
			output.OutboundIDs = append(output.OutboundIDs, outboundID)
		}

		wave := &domain.Wave{
			ID:               uuid.New(),
			TenantID:         input.TenantID,
			WarehouseID:      input.WarehouseID,
			WaveNo:           waveNo,
			WaveStatus:       domain.WaveStatusDraft,
			WaveType:         &waveType,
			Priority:         priority,
			GroupingCriteria: groupingJSON,
			PlannedShipDate:  input.Grouping.ShipmentDate,
			CarrierRoute:     input.Grouping.CarrierRoute,
			TemperatureClass: input.Grouping.TemperatureClass,
			TotalOrders:      totalOrders,
			TotalLines:       totalLines,
			TotalQty:         totalQty,
			CreatedBy:        &input.UserID,
			CreatedAt:        now,
		}
		if input.Plan {
			wave.WaveStatus = domain.WaveStatusPlanned
		}

		if err := uc.WaveRepo.Save(txCtx, wave); err != nil {
			return fmt.Errorf("save wave: %w", err)
		}

		// Update wave orders with the actual wave ID
		for i := range waveOrders {
			waveOrders[i].WaveID = wave.ID
		}
		if err := uc.WaveRepo.SaveWaveOrders(txCtx, waveOrders); err != nil {
			return fmt.Errorf("save wave orders: %w", err)
		}

		// Update outbound headers with wave_id
		for _, outboundID := range input.OutboundIDs {
			header, err := uc.OutboundRepo.FindHeaderByID(txCtx, outboundID)
			if err != nil {
				return fmt.Errorf("find outbound for wave update: %w", err)
			}
			waveIDCopy := wave.ID
			header.WaveID = &waveIDCopy
			if err := uc.OutboundRepo.UpdateHeader(txCtx, header); err != nil {
				return fmt.Errorf("update outbound header with wave: %w", err)
			}
		}

		output.WaveID = wave.ID
		output.WaveNo = wave.WaveNo
		output.TotalOrders = totalOrders
		output.TotalLines = totalLines
		output.TotalQty = totalQty
		output.GroupingReason = groupingReason(input.Grouping)
		output.GeneratedWaves = append(output.GeneratedWaves, WaveGeneratedItem{
			WaveID:      wave.ID,
			WaveNo:      wave.WaveNo,
			TotalOrders: totalOrders,
			TotalLines:  totalLines,
			TotalQty:    totalQty,
		})

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, wave.ID, "Wave", "WaveGenerated", map[string]any{
			"wave_id":      wave.ID.String(),
			"wave_no":      wave.WaveNo,
			"total_orders": totalOrders,
			"outbound_ids": input.OutboundIDs,
		})
		if input.Plan {
			_ = uc.emitOutboxEvent(txCtx, input.TenantID, wave.ID, "Wave", "WavePlanned", map[string]any{
				"wave_id":    wave.ID.String(),
				"wave_no":    wave.WaveNo,
				"planned_by": input.UserID.String(),
			})
		}

		return nil
	})

	return output, err
}

func (uc *BaseWaveUseCase) selectOptimizedWaveOutbounds(ctx context.Context, input GenerateWaveInput, output *GenerateWaveOutput) ([]uuid.UUID, []WaveExcludedItem, error) {
	status := domain.OutboundStatusConfirmed
	candidates, _, err := uc.OutboundRepo.ListHeaders(ctx, input.TenantID, input.WarehouseID, 1000, 0, &status)
	if err != nil {
		return nil, nil, err
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if uuidString(a.CarrierID) != uuidString(b.CarrierID) {
			return uuidString(a.CarrierID) < uuidString(b.CarrierID)
		}
		if dateString(a.ShipmentDate) != dateString(b.ShipmentDate) {
			return dateString(a.ShipmentDate) < dateString(b.ShipmentDate)
		}
		if a.Priority != b.Priority {
			return a.Priority < b.Priority
		}
		return a.OutboundNo < b.OutboundNo
	})

	var selected []uuid.UUID
	var excluded []WaveExcludedItem
	totalLines := 0
	var workload float64
	for _, header := range candidates {
		lines, qty, reason := eligibleOutboundForWave(header, input.Grouping)
		if reason != "" {
			id := header.ID
			excluded = append(excluded, WaveExcludedItem{OutboundID: &id, OutboundNo: header.OutboundNo, Reason: reason})
			continue
		}
		if input.Grouping.MaxOrders != nil && len(selected) >= *input.Grouping.MaxOrders {
			id := header.ID
			excluded = append(excluded, WaveExcludedItem{OutboundID: &id, OutboundNo: header.OutboundNo, Reason: "max orders reached"})
			continue
		}
		if input.Grouping.MaxLines != nil && totalLines+lines > *input.Grouping.MaxLines {
			id := header.ID
			excluded = append(excluded, WaveExcludedItem{OutboundID: &id, OutboundNo: header.OutboundNo, Reason: "max lines reached"})
			continue
		}
		lineWorkload := estimateWaveWorkload(lines, qty)
		if input.Grouping.MaxWorkload != nil && workload+lineWorkload > *input.Grouping.MaxWorkload {
			id := header.ID
			excluded = append(excluded, WaveExcludedItem{OutboundID: &id, OutboundNo: header.OutboundNo, Reason: "max workload reached"})
			continue
		}
		selected = append(selected, header.ID)
		totalLines += lines
		workload += lineWorkload
	}
	if len(candidates) == 1000 {
		output.Warnings = append(output.Warnings, "candidate scan capped at 1000 confirmed outbound requests")
	}
	return selected, excluded, nil
}

func eligibleOutboundForWave(header *domain.OutboundHeader, criteria WaveGroupingCriteria) (int, float64, string) {
	if header.WaveID != nil {
		return 0, 0, "outbound already assigned to an active wave"
	}
	if criteria.CarrierID != nil && (header.CarrierID == nil || *header.CarrierID != *criteria.CarrierID) {
		return 0, 0, "carrier filter mismatch"
	}
	if criteria.ShipmentDate != nil && (header.ShipmentDate == nil || !sameDate(*header.ShipmentDate, *criteria.ShipmentDate)) {
		return 0, 0, "ship date filter mismatch"
	}
	if criteria.RouteID != nil {
		route := ""
		if header.ReferenceNo != nil {
			route = *header.ReferenceNo
		}
		if route != *criteria.RouteID {
			return 0, 0, "route filter mismatch"
		}
	}
	if len(criteria.PriorityLevels) > 0 && !containsPriority(criteria.PriorityLevels, header.Priority) {
		return 0, 0, "priority filter mismatch"
	}
	lines := 0
	var qty float64
	for _, d := range header.Details {
		if d.LineStatus != domain.OutboundLineAllocated && d.LineStatus != domain.OutboundLinePartial {
			continue
		}
		if d.SourceBinID == nil {
			return 0, 0, "allocated line is missing source bin"
		}
		if len(criteria.ZoneCodes) > 0 && !containsString(criteria.ZoneCodes, d.SourceBinID.String()) {
			return 0, 0, "zone filter mismatch"
		}
		lines++
		qty += d.OrderedQty
	}
	if lines == 0 {
		return 0, 0, "no allocated lines eligible for wave planning"
	}
	return lines, qty, ""
}

func groupingReason(criteria WaveGroupingCriteria) string {
	parts := []string{}
	if criteria.Strategy != "" {
		parts = append(parts, criteria.Strategy)
	}
	if criteria.CarrierID != nil {
		parts = append(parts, "carrier")
	}
	if criteria.RouteID != nil || criteria.CarrierRoute != nil {
		parts = append(parts, "route")
	}
	if criteria.SLADeadline != nil {
		parts = append(parts, "SLA")
	}
	if criteria.ShipmentDate != nil {
		parts = append(parts, "ship date")
	}
	if len(criteria.PriorityLevels) > 0 || criteria.OrderPriority != nil {
		parts = append(parts, "priority")
	}
	if len(criteria.ZoneCodes) > 0 || criteria.WarehouseZone != nil {
		parts = append(parts, "zone")
	}
	if criteria.TemperatureClass != nil {
		parts = append(parts, "temperature")
	}
	if criteria.ProductCategory != nil {
		parts = append(parts, "product category")
	}
	if len(parts) == 0 {
		return "confirmed allocated outbounds"
	}
	return strings.Join(parts, ", ")
}

func estimateWaveWorkload(lines int, qty float64) float64 {
	return float64(lines*5) + qty
}

func sameDate(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func containsPriority(values []int16, target int16) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}

func containsString(values []string, target string) bool {
	for _, v := range values {
		if strings.EqualFold(v, target) {
			return true
		}
	}
	return false
}

func uuidString(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}

func dateString(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02")
}

// ---- Plan Wave ----

type PlanWaveInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	WaveID      uuid.UUID
	UserID      uuid.UUID
}

type PlanWaveOutput struct {
	WaveID uuid.UUID `json:"wave_id"`
	WaveNo string    `json:"wave_no"`
	Status string    `json:"status"`
}

type PlanWaveUseCase struct {
	BaseWaveUseCase
}

func NewPlanWaveUseCase(base BaseWaveUseCase) *PlanWaveUseCase {
	return &PlanWaveUseCase{BaseWaveUseCase: base}
}

func (uc *PlanWaveUseCase) Execute(ctx context.Context, input PlanWaveInput) (*PlanWaveOutput, error) {
	var output PlanWaveOutput
	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		wave, err := uc.WaveRepo.FindByID(txCtx, input.WaveID)
		if err != nil {
			return apperr.ErrNotFound("wave not found")
		}
		if wave.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if wave.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if wave.WaveStatus == domain.WaveStatusPlanned {
			output = PlanWaveOutput{WaveID: wave.ID, WaveNo: wave.WaveNo, Status: wave.WaveStatus.String()}
			return nil
		}
		if wave.WaveStatus != domain.WaveStatusDraft {
			return apperr.ErrConflict("wave can only be planned from DRAFT status")
		}
		wave.WaveStatus = domain.WaveStatusPlanned
		if err := uc.WaveRepo.Update(txCtx, wave); err != nil {
			return fmt.Errorf("plan wave: %w", err)
		}
		output = PlanWaveOutput{WaveID: wave.ID, WaveNo: wave.WaveNo, Status: wave.WaveStatus.String()}
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, wave.ID, "Wave", "WavePlanned", map[string]any{
			"wave_id":    wave.ID.String(),
			"wave_no":    wave.WaveNo,
			"planned_by": input.UserID.String(),
		})
		return nil
	})
	return &output, err
}

// ---- List Waves ----

type ListWavesInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	Limit           int
	Offset          int
	Status          *domain.WaveStatus
	ValidForPicking bool
}

type ListWavesOutput struct {
	Waves []*domain.Wave `json:"waves"`
	Total int64          `json:"total"`
}

type ListWavesUseCase struct {
	BaseWaveUseCase
}

func NewListWavesUseCase(base BaseWaveUseCase) *ListWavesUseCase {
	return &ListWavesUseCase{BaseWaveUseCase: base}
}

func (uc *ListWavesUseCase) Execute(ctx context.Context, input ListWavesInput) (*ListWavesOutput, error) {
	if input.ValidForPicking {
		status := domain.WaveStatusReleased
		input.Status = &status
	}
	rows, total, err := uc.WaveRepo.List(ctx, input.TenantID, input.WarehouseID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	if input.ValidForPicking {
		filtered := make([]*domain.Wave, 0, len(rows))
		for _, wave := range rows {
			if len(wave.Orders) > 0 && wave.TotalLines > 0 {
				filtered = append(filtered, wave)
			}
		}
		rows = filtered
		total = int64(len(filtered))
	}
	return &ListWavesOutput{Waves: rows, Total: total}, nil
}

// ---- Get Wave By ID ----

type GetWaveByIDInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ID          uuid.UUID
}

type GetWaveByIDOutput struct {
	Wave *domain.Wave `json:"wave"`
}

type GetWaveByIDUseCase struct {
	BaseWaveUseCase
}

func NewGetWaveByIDUseCase(base BaseWaveUseCase) *GetWaveByIDUseCase {
	return &GetWaveByIDUseCase{BaseWaveUseCase: base}
}

func (uc *GetWaveByIDUseCase) Execute(ctx context.Context, input GetWaveByIDInput) (*GetWaveByIDOutput, error) {
	wave, err := uc.WaveRepo.FindByID(ctx, input.ID)
	if err != nil {
		return nil, apperr.ErrNotFound("wave not found")
	}
	if wave.TenantID != input.TenantID {
		return nil, apperr.ErrForbidden("tenant mismatch")
	}
	if wave.WarehouseID != input.WarehouseID {
		return nil, apperr.ErrForbidden("warehouse mismatch")
	}
	return &GetWaveByIDOutput{Wave: wave}, nil
}

// ---- Release Wave ----

type ReleaseWaveInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	WaveID      uuid.UUID
	UserID      uuid.UUID
}

type ReleaseWaveOutput struct {
	WaveID     uuid.UUID `json:"wave_id"`
	WaveNo     string    `json:"wave_no"`
	Status     string    `json:"status"`
	ReleasedAt time.Time `json:"released_at"`
}

type ReleaseWaveUseCase struct {
	BaseWaveUseCase
	GeneratePickingUC *GeneratePickingUseCase
}

func NewReleaseWaveUseCase(base BaseWaveUseCase, generatePickingUC *GeneratePickingUseCase) *ReleaseWaveUseCase {
	return &ReleaseWaveUseCase{BaseWaveUseCase: base, GeneratePickingUC: generatePickingUC}
}

func (uc *ReleaseWaveUseCase) Execute(ctx context.Context, input ReleaseWaveInput) (*ReleaseWaveOutput, error) {
	var output ReleaseWaveOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		wave, err := uc.WaveRepo.FindByID(txCtx, input.WaveID)
		if err != nil {
			return apperr.ErrNotFound("wave not found")
		}
		if wave.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if wave.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if wave.WaveStatus == domain.WaveStatusReleased || wave.WaveStatus == domain.WaveStatusPicking {
			output.WaveID = wave.ID
			output.WaveNo = wave.WaveNo
			output.Status = wave.WaveStatus.String()
			if wave.ReleasedAt != nil {
				output.ReleasedAt = *wave.ReleasedAt
			}
			return nil
		}
		if wave.WaveStatus != domain.WaveStatusPlanned {
			return apperr.ErrConflict("wave can only be released from PLANNED status")
		}

		now := time.Now().UTC()
		wave.WaveStatus = domain.WaveStatusReleased
		wave.ReleasedAt = &now

		if err := uc.WaveRepo.Update(txCtx, wave); err != nil {
			return fmt.Errorf("update wave: %w", err)
		}

		// Update linked outbound headers to PICKING status
		for _, wo := range wave.Orders {
			header, err := uc.OutboundRepo.FindHeaderByID(txCtx, wo.OutboundHeaderID)
			if err != nil {
				uc.Log.Warn("outbound header not found for wave order", zap.Error(err))
				continue
			}
			if header.OutboundStatus == domain.OutboundStatusConfirmed {
				header.OutboundStatus = domain.OutboundStatusPicking
				if err := uc.OutboundRepo.UpdateHeader(txCtx, header); err != nil {
					return fmt.Errorf("update outbound header status: %w", err)
				}
			}
		}

		output.WaveID = wave.ID
		output.WaveNo = wave.WaveNo
		output.Status = domain.WaveStatusReleased.String()
		output.ReleasedAt = now

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, wave.ID, "Wave", "WaveReleased", map[string]any{
			"wave_id":     wave.ID.String(),
			"wave_no":     wave.WaveNo,
			"released_by": input.UserID.String(),
			"released_at": now.Format(time.RFC3339),
		})

		return nil
	})

	if err == nil && output.Status == domain.WaveStatusReleased.String() {
		// Automatically generate picking tasks
		pickingInput := GeneratePickingInput{
			TenantID:        input.TenantID,
			WarehouseID:     input.WarehouseID,
			WaveID:          output.WaveID,
			UserID:          input.UserID,
			PickingStrategy: 1, // Order-based default
		}
		_, pickErr := uc.GeneratePickingUC.Execute(ctx, pickingInput)
		if pickErr != nil {
			uc.Log.Warn("failed to automatically generate picking tasks after wave release", zap.Error(pickErr), zap.String("wave_id", output.WaveID.String()))
		}
	}

	return &output, err
}

// ---- Cancel Wave ----

type CancelWaveInput struct {
	TenantID           uuid.UUID
	WarehouseID        uuid.UUID
	WaveID             uuid.UUID
	UserID             uuid.UUID
	Reason             string
	SupervisorOverride bool
}

type CancelWaveOutput struct {
	WaveID uuid.UUID `json:"wave_id"`
	WaveNo string    `json:"wave_no"`
	Status string    `json:"status"`
	Reason string    `json:"reason,omitempty"`
}

type CancelWaveUseCase struct {
	BaseWaveUseCase
}

func NewCancelWaveUseCase(base BaseWaveUseCase) *CancelWaveUseCase {
	return &CancelWaveUseCase{BaseWaveUseCase: base}
}

func (uc *CancelWaveUseCase) rejectCancel(ctx context.Context, tenantID uuid.UUID, wave *domain.Wave, reason string, userID uuid.UUID) error {
	_ = uc.emitOutboxEvent(ctx, tenantID, wave.ID, "Wave", "WaveCancelRejected", map[string]any{
		"wave_id":      wave.ID.String(),
		"wave_no":      wave.WaveNo,
		"reason":       reason,
		"requested_by": userID.String(),
	})
	return apperr.ErrConflict(reason)
}

func (uc *CancelWaveUseCase) Execute(ctx context.Context, input CancelWaveInput) (*CancelWaveOutput, error) {
	var output CancelWaveOutput
	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		wave, err := uc.WaveRepo.FindByID(txCtx, input.WaveID)
		if err != nil {
			return apperr.ErrNotFound("wave not found")
		}
		if wave.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if wave.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if wave.WaveStatus == domain.WaveStatusCancelled {
			output = CancelWaveOutput{WaveID: wave.ID, WaveNo: wave.WaveNo, Status: wave.WaveStatus.String(), Reason: input.Reason}
			return nil
		}
		if wave.WaveStatus == domain.WaveStatusCompleted {
			return uc.rejectCancel(txCtx, input.TenantID, wave, "completed wave cannot be cancelled", input.UserID)
		}

		pickings := []*domain.Picking{}
		if uc.PickingRepo != nil {
			pickings, err = uc.PickingRepo.FindByWaveID(txCtx, input.TenantID, input.WarehouseID, wave.ID)
			if err != nil {
				return fmt.Errorf("load wave picking tasks: %w", err)
			}
		}
		started := false
		for _, picking := range pickings {
			if picking.StartedAt != nil || picking.PickingStatus == domain.PickingStatusInProgress || picking.PickingStatus == domain.PickingStatusPartiallyPicked || picking.PickedQty > 0 || picking.ShortQty > 0 {
				started = true
				break
			}
		}

		switch wave.WaveStatus {
		case domain.WaveStatusDraft, domain.WaveStatusPlanned:
		case domain.WaveStatusReleased:
			if started {
				return uc.rejectCancel(txCtx, input.TenantID, wave, "released wave cannot be cancelled because picking has started", input.UserID)
			}
		case domain.WaveStatusPicking:
			if !input.SupervisorOverride {
				return uc.rejectCancel(txCtx, input.TenantID, wave, "wave is already PICKING; supervisor override is required", input.UserID)
			}
		default:
			return uc.rejectCancel(txCtx, input.TenantID, wave, "wave status is not safe for cancellation", input.UserID)
		}

		now := time.Now().UTC()
		for _, picking := range pickings {
			if input.SupervisorOverride || picking.PickingStatus == domain.PickingStatusPending {
				picking.PickingStatus = domain.PickingStatusFailed
				if picking.CompletedAt == nil {
					picking.CompletedAt = &now
				}
				for i := range picking.Details {
					if !isWavePickingLineResolved(picking.Details[i].LineStatus) {
						reason := input.Reason
						if reason == "" {
							reason = "WAVE_CANCELLED"
						}
						picking.Details[i].LineStatus = domain.PickingLineCancelled
						picking.Details[i].DenialReason = &reason
						picking.Details[i].ConfirmedAt = &now
					}
				}
				if uc.PickingRepo != nil {
					if err := uc.PickingRepo.Update(txCtx, picking); err != nil {
						return fmt.Errorf("cancel picking for wave: %w", err)
					}
				}
			}
		}

		if uc.TaskRepo != nil {
			docType := int16(9)
			for _, wo := range wave.Orders {
				tasks, err := uc.TaskRepo.FindBySourceDocument(txCtx, input.TenantID, wo.OutboundHeaderID, docType)
				if err != nil {
					return fmt.Errorf("load wave tasks: %w", err)
				}
				for _, task := range tasks {
					if task.TaskType != task_domain.TaskTypePicking || !taskBelongsToWave(task, wave.ID) {
						continue
					}
					if task.TaskStatus == task_domain.TaskStatusCompleted {
						continue
					}
					task.TaskStatus = task_domain.TaskStatusCancelled
					if task.CompletedAt == nil {
						task.CompletedAt = &now
					}
					if err := uc.TaskRepo.Update(txCtx, task); err != nil {
						return fmt.Errorf("cancel wave task: %w", err)
					}
					oldStatus := int16(task_domain.TaskStatusPending)
					newStatus := int16(task_domain.TaskStatusCancelled)
					_ = uc.TaskRepo.SaveHistory(txCtx, &task_domain.TaskHistory{
						ID:        uuid.New(),
						TaskID:    task.ID,
						OldStatus: &oldStatus,
						NewStatus: &newStatus,
						Remarks:   "wave cancelled: " + input.Reason,
						ChangedBy: &input.UserID,
						ChangedAt: now,
					})
				}
			}
		}

		for _, wo := range wave.Orders {
			header, err := uc.OutboundRepo.FindHeaderByID(txCtx, wo.OutboundHeaderID)
			if err != nil {
				uc.Log.Warn("outbound header not found while cancelling wave", zap.Error(err))
				continue
			}
			if header.TenantID != input.TenantID || header.WarehouseID != input.WarehouseID {
				return apperr.ErrForbidden("outbound is outside current warehouse scope")
			}
			if header.OutboundStatus != domain.OutboundStatusShipped && header.OutboundStatus != domain.OutboundStatusCancelled {
				header.OutboundStatus = domain.OutboundStatusConfirmed
			}
			header.WaveID = nil
			if err := uc.OutboundRepo.UpdateHeader(txCtx, header); err != nil {
				return fmt.Errorf("clear outbound wave assignment: %w", err)
			}
		}

		wave.WaveStatus = domain.WaveStatusCancelled
		if wave.CompletedAt == nil {
			wave.CompletedAt = &now
		}
		if err := uc.WaveRepo.Update(txCtx, wave); err != nil {
			return fmt.Errorf("cancel wave: %w", err)
		}

		eventType := "WaveCancelled"
		if input.SupervisorOverride {
			eventType = "WaveSupervisorCancelled"
		}
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, wave.ID, "Wave", eventType, map[string]any{
			"wave_id":      wave.ID.String(),
			"wave_no":      wave.WaveNo,
			"cancelled_by": input.UserID.String(),
			"reason":       input.Reason,
			"cancelled_at": now.Format(time.RFC3339),
		})

		output = CancelWaveOutput{WaveID: wave.ID, WaveNo: wave.WaveNo, Status: wave.WaveStatus.String(), Reason: input.Reason}
		return nil
	})
	return &output, err
}

func isWavePickingLineResolved(status domain.PickingLineStatus) bool {
	return status == domain.PickingLinePicked ||
		status == domain.PickingLineShortPick ||
		status == domain.PickingLineFailed ||
		status == domain.PickingLineSkipped ||
		status == domain.PickingLineCancelled
}

func taskBelongsToWave(task *task_domain.Task, waveID uuid.UUID) bool {
	var payload struct {
		WaveID string `json:"wave_id"`
	}
	if len(task.ExtensionData) == 0 {
		return false
	}
	if err := json.Unmarshal(task.ExtensionData, &payload); err != nil {
		return false
	}
	return payload.WaveID == waveID.String()
}

// ---- Create Load Plan ----

type CreateLoadPlanInput struct {
	TenantID          uuid.UUID
	WarehouseID       uuid.UUID
	WaveID            uuid.UUID
	CarrierID         *uuid.UUID  `json:"carrier_id,omitempty"`
	VehicleNo         *string     `json:"vehicle_no,omitempty"`
	DockDoorID        *uuid.UUID  `json:"dock_door_id,omitempty"`
	StagingArea       *string     `json:"staging_area,omitempty"`
	LoadSequence      int         `json:"load_sequence"`
	PlannedDeparture  *time.Time  `json:"planned_departure,omitempty"`
	OutboundHeaderIDs []uuid.UUID `json:"outbound_header_ids"`
	UserID            uuid.UUID
}

type CreateLoadPlanOutput struct {
	LoadPlanID  uuid.UUID   `json:"load_plan_id"`
	LoadPlanNo  string      `json:"load_plan_no"`
	WaveID      uuid.UUID   `json:"wave_id"`
	OutboundIDs []uuid.UUID `json:"outbound_ids"`
}

type CreateLoadPlanUseCase struct {
	BaseWaveUseCase
}

func NewCreateLoadPlanUseCase(base BaseWaveUseCase) *CreateLoadPlanUseCase {
	return &CreateLoadPlanUseCase{BaseWaveUseCase: base}
}

func (uc *CreateLoadPlanUseCase) Execute(ctx context.Context, input CreateLoadPlanInput) (*CreateLoadPlanOutput, error) {
	if len(input.OutboundHeaderIDs) == 0 {
		return nil, apperr.ErrBadRequest("at least one outbound header ID is required")
	}

	output := &CreateLoadPlanOutput{
		OutboundIDs: make([]uuid.UUID, 0, len(input.OutboundHeaderIDs)),
	}

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()
		loadPlanNo := fmt.Sprintf("LP-%s-%d", now.Format("20060102"), now.UnixNano()%100000)

		wave, err := uc.WaveRepo.FindByID(txCtx, input.WaveID)
		if err != nil {
			return apperr.ErrNotFound("wave not found")
		}
		if wave.TenantID != input.TenantID {
			return apperr.ErrForbidden("wave tenant mismatch")
		}
		if wave.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("wave warehouse mismatch")
		}
		if wave.WaveStatus != domain.WaveStatusReleased && wave.WaveStatus != domain.WaveStatusPicking && wave.WaveStatus != domain.WaveStatusCompleted {
			return apperr.ErrConflict("wave must be released before load planning")
		}

		waveOutboundIDs := make(map[uuid.UUID]struct{}, len(wave.Orders))
		for _, order := range wave.Orders {
			waveOutboundIDs[order.OutboundHeaderID] = struct{}{}
		}

		loadPlan := &domain.LoadPlan{
			ID:               uuid.New(),
			TenantID:         input.TenantID,
			WarehouseID:      input.WarehouseID,
			LoadPlanNo:       loadPlanNo,
			WaveID:           input.WaveID,
			CarrierID:        input.CarrierID,
			VehicleNo:        input.VehicleNo,
			DockDoorID:       input.DockDoorID,
			StagingArea:      input.StagingArea,
			LoadSequence:     input.LoadSequence,
			LoadStatus:       domain.LoadPlanStatusPlanned,
			PlannedDeparture: input.PlannedDeparture,
			CreatedBy:        &input.UserID,
			CreatedAt:        now,
			UpdatedAt:        now,
		}

		details := make([]domain.LoadPlanDetail, 0, len(input.OutboundHeaderIDs))
		for i, outboundID := range input.OutboundHeaderIDs {
			if _, ok := waveOutboundIDs[outboundID]; !ok {
				return apperr.ErrConflict("outbound is not assigned to this wave")
			}
			header, err := uc.OutboundRepo.FindHeaderByID(txCtx, outboundID)
			if err != nil {
				return apperr.ErrNotFound("outbound not found")
			}
			if header.TenantID != input.TenantID {
				return apperr.ErrForbidden("outbound tenant mismatch")
			}
			if header.WarehouseID != input.WarehouseID {
				return apperr.ErrForbidden("outbound warehouse mismatch")
			}
			if header.WaveID == nil || *header.WaveID != input.WaveID {
				return apperr.ErrConflict("outbound wave assignment mismatch")
			}
			if header.OutboundStatus == domain.OutboundStatusCancelled {
				return apperr.ErrConflict("cannot load-plan cancelled outbound")
			}
			details = append(details, domain.LoadPlanDetail{
				ID:               uuid.New(),
				TenantID:         input.TenantID,
				LoadPlanID:       loadPlan.ID,
				OutboundHeaderID: outboundID,
				LoadSequence:     i + 1,
			})
			output.OutboundIDs = append(output.OutboundIDs, outboundID)
		}
		loadPlan.Details = details

		if err := uc.LoadPlanRepo.Save(txCtx, loadPlan); err != nil {
			return fmt.Errorf("save load plan: %w", err)
		}

		output.LoadPlanID = loadPlan.ID
		output.LoadPlanNo = loadPlanNo
		output.WaveID = input.WaveID

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, loadPlan.ID, "LoadPlan", "LoadPlanCreated", map[string]any{
			"load_plan_id":   loadPlan.ID.String(),
			"load_plan_no":   loadPlanNo,
			"wave_id":        input.WaveID.String(),
			"outbound_count": len(input.OutboundHeaderIDs),
		})

		return nil
	})

	return output, err
}

// ---- Get Load Plan By ID ----

type GetLoadPlanByIDInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ID          uuid.UUID
}

type GetLoadPlanByIDOutput struct {
	LoadPlan *domain.LoadPlan `json:"load_plan"`
}

type GetLoadPlanByIDUseCase struct {
	BaseWaveUseCase
}

func NewGetLoadPlanByIDUseCase(base BaseWaveUseCase) *GetLoadPlanByIDUseCase {
	return &GetLoadPlanByIDUseCase{BaseWaveUseCase: base}
}

func (uc *GetLoadPlanByIDUseCase) Execute(ctx context.Context, input GetLoadPlanByIDInput) (*GetLoadPlanByIDOutput, error) {
	plan, err := uc.LoadPlanRepo.FindByID(ctx, input.ID)
	if err != nil {
		return nil, apperr.ErrNotFound("load plan not found")
	}
	if plan.TenantID != input.TenantID {
		return nil, apperr.ErrForbidden("tenant mismatch")
	}
	if plan.WarehouseID != input.WarehouseID {
		return nil, apperr.ErrForbidden("warehouse mismatch")
	}
	return &GetLoadPlanByIDOutput{LoadPlan: plan}, nil
}

// ---- List Load Plans ----

type ListLoadPlansInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	Limit       int
	Offset      int
	Status      *domain.LoadPlanStatus
}

type ListLoadPlansOutput struct {
	LoadPlans []*domain.LoadPlan `json:"load_plans"`
	Total     int64              `json:"total"`
}

type ListLoadPlansUseCase struct {
	BaseWaveUseCase
}

func NewListLoadPlansUseCase(base BaseWaveUseCase) *ListLoadPlansUseCase {
	return &ListLoadPlansUseCase{BaseWaveUseCase: base}
}

func (uc *ListLoadPlansUseCase) Execute(ctx context.Context, input ListLoadPlansInput) (*ListLoadPlansOutput, error) {
	rows, total, err := uc.LoadPlanRepo.List(ctx, input.TenantID, input.WarehouseID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	return &ListLoadPlansOutput{LoadPlans: rows, Total: total}, nil
}
