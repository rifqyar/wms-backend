package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	int_domain "github.com/rifqyar/wms-backend/internal/integration/domain"
	inv_repo "github.com/rifqyar/wms-backend/internal/inventory/repository"
	task_domain "github.com/rifqyar/wms-backend/internal/task/domain"
	task_repo "github.com/rifqyar/wms-backend/internal/task/repository"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	"github.com/rifqyar/wms-backend/internal/wms/repository"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

type BasePickingUseCase struct {
	OutboundRepo    repository.OutboundRepository
	PickingRepo     repository.PickingRepository
	WaveRepo        repository.WaveRepository
	TaskRepo        task_repo.TaskRepository
	LaborRepo       task_repo.LaborRepository
	StockRepo       inv_repo.StockRepository
	ReservationRepo inv_repo.ReservationRepository
	MovementRepo    inv_repo.MovementRepository
	OutboxRepo      OutboxSaver
	Uow             transaction.UnitOfWork
	Log             *zap.Logger
}

func (uc *BasePickingUseCase) emitOutboxEvent(ctx context.Context, tenantID, aggregateID uuid.UUID, aggregateType, eventType string, payloadData map[string]any) error {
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

// ---- Generate Picking ----------------------------------------------------

type GeneratePickingInput struct {
	TenantID        uuid.UUID
	WarehouseID     uuid.UUID
	WaveID          uuid.UUID
	UserID          uuid.UUID
	PickingStrategy int16
	ClusterSize     int
	CartID          string
}

type GeneratePickingOutput struct {
	PickingTasks []PickingTaskSummary `json:"picking_tasks"`
}

type PickingTaskSummary struct {
	PickingID        uuid.UUID `json:"picking_id"`
	PickingNo        string    `json:"picking_no"`
	OutboundHeaderID uuid.UUID `json:"outbound_header_id"`
	TotalLines       int       `json:"total_lines"`
	TotalQty         float64   `json:"total_qty"`
	PickingStrategy  string    `json:"picking_strategy"`
	ClusterID        string    `json:"cluster_id,omitempty"`
	CartID           string    `json:"cart_id,omitempty"`
	ZoneID           string    `json:"zone_id,omitempty"`
}

type PickingStrategy int16

const (
	PickingStrategyOrder   PickingStrategy = 1
	PickingStrategyZone    PickingStrategy = 2
	PickingStrategyCluster PickingStrategy = 3
)

type pickingMetadata struct {
	PickingStrategy     string      `json:"picking_strategy"`
	PickingStrategyCode int16       `json:"picking_strategy_code"`
	WaveID              string      `json:"wave_id,omitempty"`
	ZoneID              *uuid.UUID  `json:"zone_id,omitempty"`
	ClusterID           string      `json:"cluster_id,omitempty"`
	CartID              string      `json:"cart_id,omitempty"`
	OutboundHeaderIDs   []uuid.UUID `json:"outbound_header_ids,omitempty"`
}

type pickCandidate struct {
	Header       *domain.OutboundHeader
	Detail       domain.OutboundDetail
	SourceBinID  uuid.UUID
	SourceZoneID uuid.UUID
}

func normalizePickingStrategy(strategy int16) PickingStrategy {
	switch PickingStrategy(strategy) {
	case PickingStrategyZone, PickingStrategyCluster:
		return PickingStrategy(strategy)
	default:
		return PickingStrategyOrder
	}
}

func pickingStrategyName(strategy PickingStrategy) string {
	switch strategy {
	case PickingStrategyZone:
		return "zone"
	case PickingStrategyCluster:
		return "cluster"
	default:
		return "order"
	}
}

func sourceZoneIDForBin(warehouseID, binID uuid.UUID) uuid.UUID {
	return uuid.NewMD5(uuid.NameSpaceOID, []byte("wms-pick-zone:"+warehouseID.String()+":"+binID.String()))
}

func encodePickingMetadata(metadata pickingMetadata) []byte {
	raw, _ := json.Marshal(metadata)
	return raw
}

func decodePickingMetadata(raw []byte) pickingMetadata {
	var metadata pickingMetadata
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &metadata)
	}
	return metadata
}

func isResolvedPickLine(status domain.PickingLineStatus) bool {
	return status == domain.PickingLinePicked ||
		status == domain.PickingLineShortPick ||
		status == domain.PickingLineFailed ||
		status == domain.PickingLineSkipped ||
		status == domain.PickingLineCancelled
}

func aggregatePickingStatus(picking *domain.Picking) (domain.PickingStatus, float64, float64, bool) {
	var totalPicked float64
	var totalShort float64
	allResolved := len(picking.Details) > 0
	hasShort := false
	hasActive := false

	for _, d := range picking.Details {
		totalPicked += d.ConfirmedQty
		totalShort += d.ShortQty
		if d.LineStatus == domain.PickingLineShortPick || d.ShortQty > 0 {
			hasShort = true
		}
		if !isResolvedPickLine(d.LineStatus) {
			allResolved = false
		}
		if d.LineStatus != domain.PickingLinePending || d.ConfirmedQty > 0 || d.ShortQty > 0 {
			hasActive = true
		}
	}

	switch {
	case allResolved && hasShort:
		return domain.PickingStatusPartiallyPicked, totalPicked, totalShort, true
	case allResolved:
		return domain.PickingStatusCompleted, totalPicked, totalShort, true
	case hasActive || picking.StartedAt != nil:
		return domain.PickingStatusInProgress, totalPicked, totalShort, false
	default:
		return domain.PickingStatusPending, totalPicked, totalShort, false
	}
}

func outboundStatusForPicking(pickingStatus domain.PickingStatus) domain.OutboundStatus {
	if pickingStatus == domain.PickingStatusPartiallyPicked {
		return domain.OutboundStatusPartiallyPicked
	}
	if pickingStatus == domain.PickingStatusCompleted {
		return domain.OutboundStatusPicked
	}
	return domain.OutboundStatusPicking
}

func pickableOutboundQty(detail domain.OutboundDetail) float64 {
	if detail.LineStatus == domain.OutboundLineAllocated {
		return detail.OrderedQty
	}
	if detail.LineStatus != domain.OutboundLinePartial {
		return 0
	}

	var metadata struct {
		AllocatedQty float64 `json:"allocated_qty"`
		ShortageQty  float64 `json:"shortage_qty"`
	}
	if len(detail.ExtensionData) > 0 {
		_ = json.Unmarshal(detail.ExtensionData, &metadata)
	}
	if metadata.AllocatedQty > 0 {
		return metadata.AllocatedQty
	}
	if metadata.ShortageQty > 0 && detail.OrderedQty > metadata.ShortageQty {
		return detail.OrderedQty - metadata.ShortageQty
	}
	return 0
}

func (uc *BasePickingUseCase) syncOutboundFromResolvedPicking(ctx context.Context, picking *domain.Picking, status domain.PickingStatus) error {
	confirmedByOutboundDetail := make(map[uuid.UUID]float64, len(picking.Details))
	shortByOutboundDetail := make(map[uuid.UUID]float64, len(picking.Details))
	for _, d := range picking.Details {
		confirmedByOutboundDetail[d.OutboundDetailID] = d.ConfirmedQty
		shortByOutboundDetail[d.OutboundDetailID] = d.ShortQty
	}
	updatedHeaders := make(map[uuid.UUID]bool)
	for outboundDetailID := range confirmedByOutboundDetail {
		header, err := uc.OutboundRepo.FindHeaderByDetailID(ctx, picking.TenantID, outboundDetailID)
		if err != nil {
			uc.Log.Warn("outbound header not found on picking sync", zap.Error(err), zap.String("outbound_detail_id", outboundDetailID.String()))
			continue
		}
		if updatedHeaders[header.ID] {
			continue
		}
		for _, d := range header.Details {
			confirmedQty, ok := confirmedByOutboundDetail[d.ID]
			if !ok {
				continue
			}
			shortQty := shortByOutboundDetail[d.ID]
			d.PickedQty = confirmedQty
			if d.LineStatus == domain.OutboundLineCancelled {
				// Cancelled outbound lines are intentionally excluded from completion math.
			} else if shortQty > 0 {
				d.LineStatus = domain.OutboundLinePartial
			} else {
				d.LineStatus = domain.OutboundLinePicked
			}
			if err := uc.OutboundRepo.UpdateDetail(ctx, &d); err != nil {
				return fmt.Errorf("update outbound detail picked qty: %w", err)
			}
		}
		header.OutboundStatus = outboundStatusForPicking(status)
		if err := uc.OutboundRepo.UpdateHeader(ctx, header); err != nil {
			return fmt.Errorf("update outbound status after picking: %w", err)
		}
		updatedHeaders[header.ID] = true
	}
	return nil
}

func (uc *BasePickingUseCase) syncWaveStatusFromPickings(ctx context.Context, tenantID, warehouseID uuid.UUID, waveID *uuid.UUID) error {
	if waveID == nil || uc.WaveRepo == nil || uc.PickingRepo == nil {
		return nil
	}
	wave, err := uc.WaveRepo.FindByID(ctx, *waveID)
	if err != nil {
		return nil
	}
	if wave.TenantID != tenantID || wave.WarehouseID != warehouseID || wave.WaveStatus == domain.WaveStatusCancelled {
		return nil
	}
	pickings, err := uc.PickingRepo.FindByWaveID(ctx, tenantID, warehouseID, *waveID)
	if err != nil || len(pickings) == 0 {
		return err
	}
	allDone := true
	anyStarted := false
	for _, p := range pickings {
		if p.StartedAt != nil || p.PickingStatus == domain.PickingStatusInProgress || p.PickingStatus == domain.PickingStatusPartiallyPicked || p.PickedQty > 0 || p.ShortQty > 0 {
			anyStarted = true
		}
		if p.PickingStatus != domain.PickingStatusCompleted && p.PickingStatus != domain.PickingStatusPartiallyPicked {
			allDone = false
		}
	}
	switch {
	case allDone:
		now := time.Now().UTC()
		wave.WaveStatus = domain.WaveStatusCompleted
		if wave.CompletedAt == nil {
			wave.CompletedAt = &now
		}
	case anyStarted:
		wave.WaveStatus = domain.WaveStatusPicking
	default:
		wave.WaveStatus = domain.WaveStatusReleased
	}
	return uc.WaveRepo.Update(ctx, wave)
}

type GeneratePickingUseCase struct {
	BasePickingUseCase
}

func NewGeneratePickingUseCase(base BasePickingUseCase) *GeneratePickingUseCase {
	return &GeneratePickingUseCase{BasePickingUseCase: base}
}

func (uc *GeneratePickingUseCase) Execute(ctx context.Context, input GeneratePickingInput) (*GeneratePickingOutput, error) {
	output := &GeneratePickingOutput{}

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
		if wave.WaveStatus != domain.WaveStatusReleased {
			return apperr.ErrConflict("wave must be in RELEASED status to generate picking tasks")
		}

		now := time.Now().UTC()
		docType := int16(9) // SourceDocOutbound
		strategy := normalizePickingStrategy(input.PickingStrategy)
		clusterSize := input.ClusterSize
		if clusterSize <= 0 {
			clusterSize = 6
		}

		candidates := make([]pickCandidate, 0)
		for _, wo := range wave.Orders {
			header, err := uc.OutboundRepo.FindHeaderByID(txCtx, wo.OutboundHeaderID)
			if err != nil {
				uc.Log.Warn("outbound header not found for wave order", zap.Error(err))
				continue
			}
			if header.TenantID != input.TenantID || header.WarehouseID != input.WarehouseID {
				return apperr.ErrForbidden("outbound is outside current warehouse scope")
			}

			existingPickings, _ := uc.PickingRepo.FindByOutboundHeaderID(txCtx, input.TenantID, header.ID)
			if len(existingPickings) > 0 {
				uc.Log.Info("picking already exists for outbound", zap.String("outbound_id", header.ID.String()))
				continue
			}

			for _, d := range header.Details {
				pickQty := pickableOutboundQty(d)
				if d.LineStatus == domain.OutboundLineCancelled || pickQty <= 0 {
					continue
				}

				var sourceBinID uuid.UUID
				if d.SourceBinID != nil {
					sourceBinID = *d.SourceBinID
				} else {
					balances, err := uc.StockRepo.FindAvailableByProductAndWarehouse(txCtx, input.TenantID, input.WarehouseID, d.ProductID)
					if err != nil || len(balances) == 0 {
						uc.Log.Warn("no available stock for picking", zap.String("product_id", d.ProductID.String()))
						continue
					}
					sourceBinID = balances[0].BinLocationID
				}

				candidates = append(candidates, pickCandidate{
					Header:       header,
					Detail:       d,
					SourceBinID:  sourceBinID,
					SourceZoneID: sourceZoneIDForBin(input.WarehouseID, sourceBinID),
				})
			}
		}

		if len(candidates) == 0 {
			return nil
		}

		createPicking := func(group []pickCandidate, metadata pickingMetadata) error {
			if len(group) == 0 {
				return nil
			}
			sort.SliceStable(group, func(i, j int) bool {
				if group[i].SourceZoneID != group[j].SourceZoneID {
					return group[i].SourceZoneID.String() < group[j].SourceZoneID.String()
				}
				if group[i].SourceBinID != group[j].SourceBinID {
					return group[i].SourceBinID.String() < group[j].SourceBinID.String()
				}
				return group[i].Detail.ProductID.String() < group[j].Detail.ProductID.String()
			})

			pickingID := uuid.New()
			pickingNo := fmt.Sprintf("PK-%s-%d", now.Format("20060102"), time.Now().UnixNano()%100000)
			headerIDs := make([]uuid.UUID, 0)
			headerSeen := make(map[uuid.UUID]bool)
			var totalLines int
			var totalQty float64
			maxPriority := group[0].Header.Priority
			details := make([]domain.PickingDetail, 0, len(group))

			for _, candidate := range group {
				if !headerSeen[candidate.Header.ID] {
					headerSeen[candidate.Header.ID] = true
					headerIDs = append(headerIDs, candidate.Header.ID)
				}
				if candidate.Header.Priority > maxPriority {
					maxPriority = candidate.Header.Priority
				}

				pd := domain.PickingDetail{
					ID:               uuid.New(),
					TenantID:         input.TenantID,
					PickingID:        pickingID,
					OutboundDetailID: candidate.Detail.ID,
					ProductID:        candidate.Detail.ProductID,
					SourceBinID:      candidate.SourceBinID,
					PickedQty:        pickableOutboundQty(candidate.Detail),
					ConfirmedQty:     0,
					ShortQty:         0,
					BatchNo:          candidate.Detail.BatchNo,
					SerialNo:         candidate.Detail.SerialNo,
					LineStatus:       domain.PickingLinePending,
				}
				details = append(details, pd)
				totalLines++
				totalQty += pd.PickedQty

				taskPayload, _ := json.Marshal(map[string]any{
					"picking_id":            pickingID.String(),
					"picking_detail_id":     pd.ID.String(),
					"product_id":            candidate.Detail.ProductID.String(),
					"ordered_qty":           pd.PickedQty,
					"picking_strategy":      metadata.PickingStrategy,
					"picking_strategy_code": metadata.PickingStrategyCode,
					"cluster_id":            metadata.ClusterID,
					"cart_id":               metadata.CartID,
					"wave_id":               input.WaveID.String(),
					"outbound_header_id":    candidate.Header.ID.String(),
					"source_zone_id":        candidate.SourceZoneID.String(),
				})
				task := &task_domain.Task{
					ID:                 uuid.New(),
					TenantID:           input.TenantID,
					WarehouseID:        input.WarehouseID,
					TaskType:           task_domain.TaskTypePicking,
					TaskStatus:         task_domain.TaskStatusPending,
					PriorityLevel:      maxPriority,
					SourceDocumentType: &docType,
					SourceDocumentID:   &candidate.Header.ID,
					SourceBinID:        &candidate.SourceBinID,
					SourceZoneID:       &candidate.SourceZoneID,
					ExtensionData:      taskPayload,
				}
				if err := uc.TaskRepo.Save(txCtx, task); err != nil {
					return fmt.Errorf("save picking task: %w", err)
				}
			}

			metadata.OutboundHeaderIDs = headerIDs
			picking := &domain.Picking{
				ID:               pickingID,
				TenantID:         input.TenantID,
				WarehouseID:      input.WarehouseID,
				PickingNo:        pickingNo,
				OutboundHeaderID: group[0].Header.ID,
				WaveID:           &input.WaveID,
				PickingStatus:    domain.PickingStatusPending,
				TotalLines:       totalLines,
				TotalQty:         totalQty,
				Details:          details,
				ExtensionData:    encodePickingMetadata(metadata),
				CreatedAt:        now,
			}
			picking.Details = details

			if err := uc.PickingRepo.Save(txCtx, picking); err != nil {
				return fmt.Errorf("save picking: %w", err)
			}

			for _, headerID := range headerIDs {
				header, err := uc.OutboundRepo.FindHeaderByID(txCtx, headerID)
				if err != nil {
					return fmt.Errorf("reload outbound for picking status: %w", err)
				}
				header.OutboundStatus = domain.OutboundStatusPicking
				if err := uc.OutboundRepo.UpdateHeader(txCtx, header); err != nil {
					return fmt.Errorf("update outbound status to picking: %w", err)
				}
			}

			zoneID := ""
			if metadata.ZoneID != nil {
				zoneID = metadata.ZoneID.String()
			}
			output.PickingTasks = append(output.PickingTasks, PickingTaskSummary{
				PickingID:        picking.ID,
				PickingNo:        pickingNo,
				OutboundHeaderID: group[0].Header.ID,
				TotalLines:       totalLines,
				TotalQty:         totalQty,
				PickingStrategy:  metadata.PickingStrategy,
				ClusterID:        metadata.ClusterID,
				CartID:           metadata.CartID,
				ZoneID:           zoneID,
			})

			_ = uc.emitOutboxEvent(txCtx, input.TenantID, picking.ID, "Picking", "PickingTaskCreated", map[string]any{
				"picking_id":          picking.ID.String(),
				"picking_no":          pickingNo,
				"outbound_header_ids": headerIDs,
				"wave_id":             input.WaveID.String(),
				"picking_strategy":    metadata.PickingStrategy,
				"cluster_id":          metadata.ClusterID,
				"cart_id":             metadata.CartID,
				"zone_id":             zoneID,
			})

			return nil
		}

		switch strategy {
		case PickingStrategyZone:
			grouped := make(map[uuid.UUID][]pickCandidate)
			for _, candidate := range candidates {
				grouped[candidate.SourceZoneID] = append(grouped[candidate.SourceZoneID], candidate)
			}
			zoneIDs := make([]uuid.UUID, 0, len(grouped))
			for zoneID := range grouped {
				zoneIDs = append(zoneIDs, zoneID)
			}
			sort.Slice(zoneIDs, func(i, j int) bool { return zoneIDs[i].String() < zoneIDs[j].String() })
			for _, zoneID := range zoneIDs {
				metadata := pickingMetadata{
					PickingStrategy:     pickingStrategyName(strategy),
					PickingStrategyCode: int16(strategy),
					WaveID:              input.WaveID.String(),
					ZoneID:              &zoneID,
				}
				if err := createPicking(grouped[zoneID], metadata); err != nil {
					return err
				}
			}
		case PickingStrategyCluster:
			headerOrder := make([]uuid.UUID, 0)
			headerSeen := make(map[uuid.UUID]bool)
			byHeader := make(map[uuid.UUID][]pickCandidate)
			for _, candidate := range candidates {
				if !headerSeen[candidate.Header.ID] {
					headerSeen[candidate.Header.ID] = true
					headerOrder = append(headerOrder, candidate.Header.ID)
				}
				byHeader[candidate.Header.ID] = append(byHeader[candidate.Header.ID], candidate)
			}
			for i := 0; i < len(headerOrder); i += clusterSize {
				end := i + clusterSize
				if end > len(headerOrder) {
					end = len(headerOrder)
				}
				clusterID := fmt.Sprintf("CL-%s-%03d", now.Format("20060102"), (i/clusterSize)+1)
				group := make([]pickCandidate, 0)
				for _, headerID := range headerOrder[i:end] {
					group = append(group, byHeader[headerID]...)
				}
				metadata := pickingMetadata{
					PickingStrategy:     pickingStrategyName(strategy),
					PickingStrategyCode: int16(strategy),
					WaveID:              input.WaveID.String(),
					ClusterID:           clusterID,
					CartID:              input.CartID,
				}
				if err := createPicking(group, metadata); err != nil {
					return err
				}
			}
		default:
			grouped := make(map[uuid.UUID][]pickCandidate)
			headerOrder := make([]uuid.UUID, 0)
			for _, candidate := range candidates {
				if _, ok := grouped[candidate.Header.ID]; !ok {
					headerOrder = append(headerOrder, candidate.Header.ID)
				}
				grouped[candidate.Header.ID] = append(grouped[candidate.Header.ID], candidate)
			}
			for _, headerID := range headerOrder {
				metadata := pickingMetadata{
					PickingStrategy:     pickingStrategyName(strategy),
					PickingStrategyCode: int16(strategy),
					WaveID:              input.WaveID.String(),
				}
				if err := createPicking(grouped[headerID], metadata); err != nil {
					return err
				}
			}
		}

		return nil
	})

	return output, err
}

// ---- Start Picking ------------------------------------------------------

type StartPickingInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	PickingID   uuid.UUID
	UserID      uuid.UUID
}

type StartPickingOutput struct {
	PickingID  uuid.UUID `json:"picking_id"`
	PickingNo  string    `json:"picking_no"`
	Status     string    `json:"status"`
	AssignedTo uuid.UUID `json:"assigned_to"`
}

type StartPickingUseCase struct {
	BasePickingUseCase
}

func NewStartPickingUseCase(base BasePickingUseCase) *StartPickingUseCase {
	return &StartPickingUseCase{BasePickingUseCase: base}
}

func (uc *StartPickingUseCase) Execute(ctx context.Context, input StartPickingInput) (*StartPickingOutput, error) {
	var output StartPickingOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		picking, err := uc.PickingRepo.FindByID(txCtx, input.PickingID)
		if err != nil {
			return apperr.ErrNotFound("picking not found")
		}
		if picking.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if picking.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if picking.PickingStatus != domain.PickingStatusPending {
			return apperr.ErrConflict("picking must be in PENDING status to start")
		}

		metadata := decodePickingMetadata(picking.ExtensionData)
		if metadata.PickingStrategy == pickingStrategyName(PickingStrategyZone) && metadata.ZoneID != nil {
			if uc.LaborRepo == nil {
				return apperr.ErrConflict("zone picking requires worker labor profile support")
			}
			profile, err := uc.LaborRepo.FindWorkerProfile(txCtx, input.UserID)
			if err != nil {
				if err == gorm.ErrRecordNotFound {
					return apperr.ErrForbidden("worker profile is required for zone picking")
				}
				return fmt.Errorf("find worker profile: %w", err)
			}
			if profile.TenantID != input.TenantID || profile.WarehouseID != input.WarehouseID {
				return apperr.ErrForbidden("worker profile is outside current warehouse scope")
			}
			if profile.ZoneID == nil || *profile.ZoneID != *metadata.ZoneID {
				return apperr.ErrForbidden("worker is not assigned to this picking zone")
			}
			if !profile.HasSkill(task_domain.TaskTypePicking) {
				return apperr.ErrForbidden("worker is not configured for picking tasks")
			}
			if !profile.CanAcceptTask() {
				return apperr.ErrConflict("worker has no available task capacity")
			}
		}

		now := time.Now().UTC()
		picking.PickingStatus = domain.PickingStatusInProgress
		picking.AssignedTo = &input.UserID
		picking.StartedAt = &now

		if err := uc.PickingRepo.Update(txCtx, picking); err != nil {
			return fmt.Errorf("update picking: %w", err)
		}
		if err := uc.syncWaveStatusFromPickings(txCtx, input.TenantID, input.WarehouseID, picking.WaveID); err != nil {
			return fmt.Errorf("update wave picking status: %w", err)
		}

		output = StartPickingOutput{
			PickingID:  picking.ID,
			PickingNo:  picking.PickingNo,
			Status:     domain.PickingStatusInProgress.String(),
			AssignedTo: input.UserID,
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, picking.ID, "Picking", "PickingStarted", map[string]any{
			"picking_id":  picking.ID.String(),
			"picking_no":  picking.PickingNo,
			"assigned_to": input.UserID.String(),
		})

		return nil
	})

	return &output, err
}

// ---- Confirm Pick Line ---------------------------------------------------

type ConfirmPickLineInput struct {
	TenantID     uuid.UUID
	WarehouseID  uuid.UUID
	PickingID    uuid.UUID
	DetailID     uuid.UUID
	ConfirmedQty float64
	BatchNo      string
	SerialNo     string
	UserID       uuid.UUID
}

type ConfirmPickLineOutput struct {
	PickingID    uuid.UUID `json:"picking_id"`
	DetailID     uuid.UUID `json:"detail_id"`
	ConfirmedQty float64   `json:"confirmed_qty"`
	LineStatus   string    `json:"line_status"`
}

type ConfirmPickLineUseCase struct {
	BasePickingUseCase
}

func NewConfirmPickLineUseCase(base BasePickingUseCase) *ConfirmPickLineUseCase {
	return &ConfirmPickLineUseCase{BasePickingUseCase: base}
}

func (uc *ConfirmPickLineUseCase) Execute(ctx context.Context, input ConfirmPickLineInput) (*ConfirmPickLineOutput, error) {
	var output ConfirmPickLineOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		picking, err := uc.PickingRepo.FindByID(txCtx, input.PickingID)
		if err != nil {
			return apperr.ErrNotFound("picking not found")
		}
		if picking.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if picking.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if picking.PickingStatus != domain.PickingStatusInProgress && picking.PickingStatus != domain.PickingStatusPartiallyPicked {
			return apperr.ErrConflict("picking must be IN_PROGRESS or PARTIALLY_PICKED before line confirmation")
		}

		var detail *domain.PickingDetail
		for i := range picking.Details {
			if picking.Details[i].ID == input.DetailID {
				detail = &picking.Details[i]
				break
			}
		}
		if detail == nil {
			return apperr.ErrNotFound("picking detail not found")
		}

		if isResolvedPickLine(detail.LineStatus) {
			return apperr.ErrConflict("pick line already confirmed or resolved")
		}
		if input.ConfirmedQty < 0 {
			return apperr.ErrBadRequest("confirmed quantity cannot be negative")
		}
		if input.ConfirmedQty > detail.PickedQty {
			return apperr.ErrConflict("confirmed quantity cannot exceed planned pick quantity")
		}

		now := time.Now().UTC()
		detail.ConfirmedQty = input.ConfirmedQty
		detail.PickedBy = &input.UserID
		detail.PickedAt = &now
		detail.ConfirmedAt = &now

		shortQty := detail.PickedQty - input.ConfirmedQty
		if shortQty < 0 {
			shortQty = 0
		}
		detail.ShortQty = shortQty

		if shortQty > 0 {
			detail.LineStatus = domain.PickingLineShortPick
		} else {
			detail.LineStatus = domain.PickingLinePicked
		}

		if input.BatchNo != "" {
			detail.BatchNo = input.BatchNo
		}
		if input.SerialNo != "" {
			detail.SerialNo = input.SerialNo
		}

		status, totalPicked, totalShort, allResolved := aggregatePickingStatus(picking)
		picking.PickingStatus = status
		picking.PickedQty = totalPicked
		picking.ShortQty = totalShort
		if allResolved {
			picking.PickedBy = &input.UserID
			picking.PickedAt = &now
			if picking.CompletedAt == nil {
				picking.CompletedAt = &now
			}
		}

		if err := uc.PickingRepo.Update(txCtx, picking); err != nil {
			return fmt.Errorf("update picking detail: %w", err)
		}
		if allResolved {
			if err := uc.syncOutboundFromResolvedPicking(txCtx, picking, status); err != nil {
				return err
			}
			if err := uc.syncWaveStatusFromPickings(txCtx, input.TenantID, input.WarehouseID, picking.WaveID); err != nil {
				return fmt.Errorf("update wave completion status: %w", err)
			}
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, detail.ID, "PickingDetail", "PickLineConfirmed", map[string]any{
			"picking_id":    picking.ID.String(),
			"detail_id":     detail.ID.String(),
			"confirmed_qty": input.ConfirmedQty,
			"short_qty":     shortQty,
		})
		if shortQty > 0 {
			_ = uc.emitOutboxEvent(txCtx, input.TenantID, detail.ID, "PickingDetail", "ShortPickRecorded", map[string]any{
				"picking_id":    picking.ID.String(),
				"detail_id":     detail.ID.String(),
				"confirmed_qty": input.ConfirmedQty,
				"short_qty":     shortQty,
			})
		}
		if allResolved {
			eventType := "PickingCompleted"
			if status == domain.PickingStatusPartiallyPicked {
				eventType = "PickingPartiallyCompleted"
			}
			_ = uc.emitOutboxEvent(txCtx, input.TenantID, picking.ID, "Picking", eventType, map[string]any{
				"picking_id":   picking.ID.String(),
				"picking_no":   picking.PickingNo,
				"total_picked": totalPicked,
				"total_short":  totalShort,
				"completed_by": input.UserID.String(),
			})
		}

		output = ConfirmPickLineOutput{
			PickingID:    picking.ID,
			DetailID:     detail.ID,
			ConfirmedQty: input.ConfirmedQty,
			LineStatus:   detail.LineStatus.String(),
		}

		return nil
	})

	return &output, err
}

// ---- Short Pick (record shortage on a line) -------------------------------

type ShortPickInput struct {
	TenantID     uuid.UUID
	WarehouseID  uuid.UUID
	PickingID    uuid.UUID
	DetailID     uuid.UUID
	ShortQty     float64
	DenialReason string
	UserID       uuid.UUID
}

type ShortPickOutput struct {
	PickingID uuid.UUID `json:"picking_id"`
	DetailID  uuid.UUID `json:"detail_id"`
	ShortQty  float64   `json:"short_qty"`
	Status    string    `json:"status"`
}

type ShortPickUseCase struct {
	BasePickingUseCase
}

func NewShortPickUseCase(base BasePickingUseCase) *ShortPickUseCase {
	return &ShortPickUseCase{BasePickingUseCase: base}
}

func (uc *ShortPickUseCase) Execute(ctx context.Context, input ShortPickInput) (*ShortPickOutput, error) {
	var output ShortPickOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		picking, err := uc.PickingRepo.FindByID(txCtx, input.PickingID)
		if err != nil {
			return apperr.ErrNotFound("picking not found")
		}
		if picking.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if picking.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if picking.PickingStatus != domain.PickingStatusInProgress && picking.PickingStatus != domain.PickingStatusPartiallyPicked {
			return apperr.ErrConflict("picking must be IN_PROGRESS or PARTIALLY_PICKED before denial")
		}

		var detail *domain.PickingDetail
		for i := range picking.Details {
			if picking.Details[i].ID == input.DetailID {
				detail = &picking.Details[i]
				break
			}
		}
		if detail == nil {
			return apperr.ErrNotFound("picking detail not found")
		}
		if isResolvedPickLine(detail.LineStatus) {
			return apperr.ErrConflict("pick line already resolved")
		}
		if input.ShortQty <= 0 {
			return apperr.ErrBadRequest("short quantity must be greater than zero")
		}
		if input.ShortQty > detail.PickedQty {
			return apperr.ErrConflict("short quantity cannot exceed planned pick quantity")
		}

		detail.ShortQty = input.ShortQty
		detail.ConfirmedQty = detail.PickedQty - input.ShortQty
		detail.LineStatus = domain.PickingLineShortPick
		detail.DenialReason = &input.DenialReason
		now := time.Now().UTC()
		detail.PickedBy = &input.UserID
		detail.PickedAt = &now
		detail.ConfirmedAt = &now

		status, totalPicked, totalShort, allResolved := aggregatePickingStatus(picking)
		picking.PickingStatus = status
		picking.PickedQty = totalPicked
		picking.ShortQty = totalShort
		if allResolved {
			picking.PickedBy = &input.UserID
			picking.PickedAt = &now
			if picking.CompletedAt == nil {
				picking.CompletedAt = &now
			}
		}
		if err := uc.PickingRepo.Update(txCtx, picking); err != nil {
			return fmt.Errorf("update picking: %w", err)
		}
		if allResolved {
			if err := uc.syncOutboundFromResolvedPicking(txCtx, picking, status); err != nil {
				return err
			}
			if err := uc.syncWaveStatusFromPickings(txCtx, input.TenantID, input.WarehouseID, picking.WaveID); err != nil {
				return fmt.Errorf("update wave completion status: %w", err)
			}
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, detail.ID, "PickingDetail", "ShortPickRecorded", map[string]any{
			"picking_id":    picking.ID.String(),
			"detail_id":     detail.ID.String(),
			"product_id":    detail.ProductID.String(),
			"short_qty":     input.ShortQty,
			"denial_reason": input.DenialReason,
		})
		if allResolved {
			eventType := "PickingCompleted"
			if status == domain.PickingStatusPartiallyPicked {
				eventType = "PickingPartiallyCompleted"
			}
			_ = uc.emitOutboxEvent(txCtx, input.TenantID, picking.ID, "Picking", eventType, map[string]any{
				"picking_id":   picking.ID.String(),
				"picking_no":   picking.PickingNo,
				"total_picked": totalPicked,
				"total_short":  totalShort,
				"completed_by": input.UserID.String(),
			})
		}

		output = ShortPickOutput{
			PickingID: picking.ID,
			DetailID:  detail.ID,
			ShortQty:  input.ShortQty,
			Status:    "short_pick",
		}

		return nil
	})

	return &output, err
}

// ---- Complete Picking ----------------------------------------------------

type CompletePickingInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	PickingID   uuid.UUID
	UserID      uuid.UUID
}

type CompletePickingOutput struct {
	PickingID   uuid.UUID `json:"picking_id"`
	PickingNo   string    `json:"picking_no"`
	Status      string    `json:"status"`
	TotalPicked float64   `json:"total_picked"`
	TotalShort  float64   `json:"total_short"`
}

type CompletePickingUseCase struct {
	BasePickingUseCase
}

func NewCompletePickingUseCase(base BasePickingUseCase) *CompletePickingUseCase {
	return &CompletePickingUseCase{BasePickingUseCase: base}
}

func (uc *CompletePickingUseCase) Execute(ctx context.Context, input CompletePickingInput) (*CompletePickingOutput, error) {
	var output CompletePickingOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		picking, err := uc.PickingRepo.FindByID(txCtx, input.PickingID)
		if err != nil {
			return apperr.ErrNotFound("picking not found")
		}
		if picking.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if picking.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if picking.PickingStatus != domain.PickingStatusInProgress && picking.PickingStatus != domain.PickingStatusPartiallyPicked {
			return apperr.ErrConflict("picking must be IN_PROGRESS or PARTIALLY_PICKED to complete")
		}

		now := time.Now().UTC()
		finalStatus, totalPicked, totalShort, allDone := aggregatePickingStatus(picking)

		if !allDone {
			unresolvedCount := 0
			for _, d := range picking.Details {
				if !isResolvedPickLine(d.LineStatus) {
					unresolvedCount++
				}
			}
			return apperr.ErrConflict(fmt.Sprintf("cannot complete picking: %d line(s) unresolved (confirm, short-pick, or cancel remaining lines)", unresolvedCount))
		}

		picking.PickingStatus = finalStatus
		picking.PickedBy = &input.UserID
		picking.PickedAt = &now
		if picking.CompletedAt == nil {
			picking.CompletedAt = &now
		}
		picking.PickedQty = totalPicked
		picking.ShortQty = totalShort

		if err := uc.PickingRepo.Update(txCtx, picking); err != nil {
			return fmt.Errorf("update picking: %w", err)
		}
		if err := uc.syncWaveStatusFromPickings(txCtx, input.TenantID, input.WarehouseID, picking.WaveID); err != nil {
			return fmt.Errorf("update wave completion status: %w", err)
		}

		confirmedByOutboundDetail := make(map[uuid.UUID]float64, len(picking.Details))
		shortByOutboundDetail := make(map[uuid.UUID]float64, len(picking.Details))
		for _, d := range picking.Details {
			confirmedByOutboundDetail[d.OutboundDetailID] = d.ConfirmedQty
			shortByOutboundDetail[d.OutboundDetailID] = d.ShortQty
		}
		updatedHeaders := make(map[uuid.UUID]bool)
		for outboundDetailID := range confirmedByOutboundDetail {
			header, err := uc.OutboundRepo.FindHeaderByDetailID(txCtx, input.TenantID, outboundDetailID)
			if err != nil {
				uc.Log.Warn("outbound header not found on picking completion", zap.Error(err), zap.String("outbound_detail_id", outboundDetailID.String()))
				continue
			}
			if updatedHeaders[header.ID] {
				continue
			}
			if header.TenantID != input.TenantID || header.WarehouseID != input.WarehouseID {
				return apperr.ErrForbidden("outbound is outside current warehouse scope")
			}
			for _, d := range header.Details {
				confirmedQty, ok := confirmedByOutboundDetail[d.ID]
				if !ok {
					continue
				}
				shortQty := shortByOutboundDetail[d.ID]
				d.PickedQty = confirmedQty
				if d.LineStatus == domain.OutboundLineCancelled {
					// Keep cancelled outbound lines cancelled while still allowing the task to complete.
				} else if shortQty > 0 {
					d.LineStatus = domain.OutboundLinePartial
				} else {
					d.LineStatus = domain.OutboundLinePicked
				}
				if err := uc.OutboundRepo.UpdateDetail(txCtx, &d); err != nil {
					return fmt.Errorf("update outbound detail picked qty: %w", err)
				}
			}
			header.OutboundStatus = outboundStatusForPicking(finalStatus)
			if err := uc.OutboundRepo.UpdateHeader(txCtx, header); err != nil {
				uc.Log.Warn("failed to update outbound header on picking complete", zap.Error(err))
			}
			updatedHeaders[header.ID] = true
		}

		output = CompletePickingOutput{
			PickingID:   picking.ID,
			PickingNo:   picking.PickingNo,
			Status:      finalStatus.String(),
			TotalPicked: totalPicked,
			TotalShort:  totalShort,
		}

		eventType := "PickingCompleted"
		if finalStatus == domain.PickingStatusPartiallyPicked {
			eventType = "PickingPartiallyCompleted"
		}
		_ = uc.emitOutboxEvent(txCtx, input.TenantID, picking.ID, "Picking", eventType, map[string]any{
			"picking_id":   picking.ID.String(),
			"picking_no":   picking.PickingNo,
			"total_picked": totalPicked,
			"total_short":  totalShort,
			"completed_by": input.UserID.String(),
		})

		return nil
	})

	return &output, err
}

// ---- Cancel Pick Line ---------------------------------------------------

type CancelPickLineInput struct {
	TenantID     uuid.UUID
	WarehouseID  uuid.UUID
	PickingID    uuid.UUID
	DetailID     uuid.UUID
	DenialReason string
	UserID       uuid.UUID
}

type CancelPickLineOutput struct {
	PickingID  uuid.UUID `json:"picking_id"`
	DetailID   uuid.UUID `json:"detail_id"`
	LineStatus string    `json:"line_status"`
}

type CancelPickLineUseCase struct {
	BasePickingUseCase
}

func NewCancelPickLineUseCase(base BasePickingUseCase) *CancelPickLineUseCase {
	return &CancelPickLineUseCase{BasePickingUseCase: base}
}

func (uc *CancelPickLineUseCase) Execute(ctx context.Context, input CancelPickLineInput) (*CancelPickLineOutput, error) {
	var output CancelPickLineOutput

	err := uc.Uow.Do(ctx, func(txCtx context.Context) error {
		picking, err := uc.PickingRepo.FindByID(txCtx, input.PickingID)
		if err != nil {
			return apperr.ErrNotFound("picking not found")
		}
		if picking.TenantID != input.TenantID {
			return apperr.ErrForbidden("tenant mismatch")
		}
		if picking.WarehouseID != input.WarehouseID {
			return apperr.ErrForbidden("warehouse mismatch")
		}
		if picking.PickingStatus != domain.PickingStatusInProgress && picking.PickingStatus != domain.PickingStatusPartiallyPicked {
			return apperr.ErrConflict("picking must be IN_PROGRESS or PARTIALLY_PICKED to cancel a line")
		}

		var detail *domain.PickingDetail
		for i := range picking.Details {
			if picking.Details[i].ID == input.DetailID {
				detail = &picking.Details[i]
				break
			}
		}
		if detail == nil {
			return apperr.ErrNotFound("picking detail not found")
		}
		if isResolvedPickLine(detail.LineStatus) {
			return apperr.ErrConflict("pick line already resolved")
		}

		now := time.Now().UTC()
		detail.ConfirmedQty = 0
		detail.ShortQty = detail.PickedQty
		detail.DenialReason = &input.DenialReason
		if detail.DenialReason == nil || *detail.DenialReason == "" {
			reason := "CANCELLED"
			detail.DenialReason = &reason
		}
		detail.PickedBy = &input.UserID
		detail.PickedAt = &now
		detail.ConfirmedAt = &now
		detail.LineStatus = domain.PickingLineCancelled

		status, totalPicked, totalShort, allResolved := aggregatePickingStatus(picking)
		picking.PickingStatus = status
		picking.PickedQty = totalPicked
		picking.ShortQty = totalShort
		if allResolved {
			picking.PickedBy = &input.UserID
			picking.PickedAt = &now
			if picking.CompletedAt == nil {
				picking.CompletedAt = &now
			}
		}

		if err := uc.PickingRepo.Update(txCtx, picking); err != nil {
			return fmt.Errorf("update picking on line cancel: %w", err)
		}
		if allResolved {
			if err := uc.syncOutboundFromResolvedPicking(txCtx, picking, status); err != nil {
				return err
			}
			if err := uc.syncWaveStatusFromPickings(txCtx, input.TenantID, input.WarehouseID, picking.WaveID); err != nil {
				return fmt.Errorf("update wave completion status: %w", err)
			}
		}

		_ = uc.emitOutboxEvent(txCtx, input.TenantID, detail.ID, "PickingDetail", "PickLineCancelled", map[string]any{
			"picking_id":    picking.ID.String(),
			"detail_id":     detail.ID.String(),
			"denial_reason": input.DenialReason,
			"cancelled_qty": detail.PickedQty,
		})
		if allResolved {
			eventType := "PickingCompleted"
			if status == domain.PickingStatusPartiallyPicked {
				eventType = "PickingPartiallyCompleted"
			}
			_ = uc.emitOutboxEvent(txCtx, input.TenantID, picking.ID, "Picking", eventType, map[string]any{
				"picking_id":   picking.ID.String(),
				"picking_no":   picking.PickingNo,
				"total_picked": totalPicked,
				"total_short":  totalShort,
				"completed_by": input.UserID.String(),
			})
		}

		output = CancelPickLineOutput{
			PickingID:  picking.ID,
			DetailID:   detail.ID,
			LineStatus: domain.PickingLineCancelled.String(),
		}

		return nil
	})

	return &output, err
}

// ---- List Pickings -------------------------------------------------------

type ListPickingsInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	Limit       int
	Offset      int
	Status      *domain.PickingStatus
}

type ListPickingsOutput struct {
	Pickings []*domain.Picking `json:"pickings"`
	Total    int64             `json:"total"`
}

type ListPickingsUseCase struct {
	BasePickingUseCase
}

func NewListPickingsUseCase(base BasePickingUseCase) *ListPickingsUseCase {
	return &ListPickingsUseCase{BasePickingUseCase: base}
}

func (uc *ListPickingsUseCase) Execute(ctx context.Context, input ListPickingsInput) (*ListPickingsOutput, error) {
	rows, total, err := uc.PickingRepo.List(ctx, input.TenantID, input.WarehouseID, input.Limit, input.Offset, input.Status)
	if err != nil {
		return nil, err
	}
	return &ListPickingsOutput{Pickings: rows, Total: total}, nil
}

// ---- Get Picking By ID ---------------------------------------------------

type GetPickingByIDInput struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	ID          uuid.UUID
}

type GetPickingByIDOutput struct {
	Picking *domain.Picking `json:"picking"`
}

type GetPickingByIDUseCase struct {
	BasePickingUseCase
}

func NewGetPickingByIDUseCase(base BasePickingUseCase) *GetPickingByIDUseCase {
	return &GetPickingByIDUseCase{BasePickingUseCase: base}
}

func (uc *GetPickingByIDUseCase) Execute(ctx context.Context, input GetPickingByIDInput) (*GetPickingByIDOutput, error) {
	picking, err := uc.PickingRepo.FindByID(ctx, input.ID)
	if err != nil {
		return nil, apperr.ErrNotFound("picking not found")
	}
	if picking.TenantID != input.TenantID {
		return nil, apperr.ErrForbidden("tenant mismatch")
	}
	if picking.WarehouseID != input.WarehouseID {
		return nil, apperr.ErrForbidden("warehouse mismatch")
	}
	return &GetPickingByIDOutput{Picking: picking}, nil
}
