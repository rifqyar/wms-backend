package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/wms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
)

// LPNService executes the enterprise handling-unit lifecycle on the existing HU aggregate.
type LPNService struct {
	BaseQCPalletUseCase
}

func NewLPNService(base BaseQCPalletUseCase) *LPNService {
	return &LPNService{BaseQCPalletUseCase: base}
}

type LPNCommandScope struct {
	TenantID    uuid.UUID
	WarehouseID uuid.UUID
	UserID      uuid.UUID
}

type LPNListInput struct {
	LPNCommandScope
	Search string
	Status *domain.HUStatus
	Limit  int
	Offset int
}

type LPNDetail struct {
	HU       *domain.HandlingUnit  `json:"lpn"`
	Children []domain.HandlingUnit `json:"children"`
	Events   []LPNEventResponse    `json:"events"`
}

type LPNEventResponse struct {
	ID              uuid.UUID        `json:"id"`
	EventType       string           `json:"event_type"`
	PreviousStatus  *domain.HUStatus `json:"previous_status,omitempty"`
	NewStatus       *domain.HUStatus `json:"new_status,omitempty"`
	RelatedHUID     *uuid.UUID       `json:"related_hu_id,omitempty"`
	PreviousLPNCode *string          `json:"previous_lpn_code,omitempty"`
	NewLPNCode      *string          `json:"new_lpn_code,omitempty"`
	Payload         json.RawMessage  `json:"payload"`
	PerformedBy     *uuid.UUID       `json:"performed_by,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
}

type LPNTreeNode struct {
	LPN            domain.HandlingUnit `json:"lpn"`
	Level          int                 `json:"level"`
	DirectQty      float64             `json:"direct_qty"`
	TotalQty       float64             `json:"total_qty"`
	MixedSKU       bool                `json:"mixed_sku"`
	RollupContents []LPNContentRollup  `json:"rollup_contents"`
	Children       []LPNTreeNode       `json:"children"`
}

type LPNContentRollup struct {
	ProductID uuid.UUID `json:"product_id"`
	LotNo     string    `json:"lot_no,omitempty"`
	Qty       float64   `json:"qty"`
}

type MergeLPNInput struct {
	LPNCommandScope
	TargetID  uuid.UUID
	SourceIDs []uuid.UUID `json:"source_lpn_ids"`
}

type SplitLPNInput struct {
	LPNCommandScope
	SourceID    uuid.UUID
	LPNCode     string           `json:"lpn_code"`
	HUType      *domain.HUType   `json:"hu_type"`
	TargetBinID *uuid.UUID       `json:"target_bin_id"`
	SplitItems  []HUContentInput `json:"split_items"`
}

type RelabelLPNInput struct {
	LPNCommandScope
	ID         uuid.UUID
	NewLPNCode string `json:"new_lpn_code"`
	Reason     string `json:"reason"`
}

type TransitionLPNInput struct {
	LPNCommandScope
	ID     uuid.UUID
	Status domain.HUStatus `json:"status"`
	Reason string          `json:"reason"`
}

type ReparentLPNInput struct {
	LPNCommandScope
	ParentID uuid.UUID
	ChildID  uuid.UUID `json:"child_id"`
}

func (s *LPNService) List(ctx context.Context, input LPNListInput) ([]domain.HandlingUnit, int64, error) {
	limit := input.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	return s.QCPalletRepo.ListHandlingUnits(ctx, input.TenantID, input.WarehouseID, input.Search, input.Status, limit, input.Offset)
}

func (s *LPNService) Get(ctx context.Context, scope LPNCommandScope, id uuid.UUID) (*LPNDetail, error) {
	hu, err := s.QCPalletRepo.FindScopedHandlingUnit(ctx, scope.TenantID, scope.WarehouseID, id)
	if err != nil {
		return nil, apperr.ErrNotFound("LPN")
	}
	children, err := s.QCPalletRepo.ListChildHandlingUnits(ctx, scope.TenantID, scope.WarehouseID, id)
	if err != nil {
		return nil, err
	}
	events, err := s.QCPalletRepo.ListHUEvents(ctx, scope.TenantID, scope.WarehouseID, id)
	if err != nil {
		return nil, err
	}
	out := &LPNDetail{HU: hu, Children: children, Events: make([]LPNEventResponse, 0, len(events))}
	for _, event := range events {
		out.Events = append(out.Events, LPNEventResponse{
			ID: event.ID, EventType: event.EventType, PreviousStatus: event.PreviousStatus,
			NewStatus: event.NewStatus, RelatedHUID: event.RelatedHUID,
			PreviousLPNCode: event.PreviousLPNCode, NewLPNCode: event.NewLPNCode,
			Payload: json.RawMessage(event.Payload), PerformedBy: event.PerformedBy, CreatedAt: event.CreatedAt,
		})
	}
	return out, nil
}

func (s *LPNService) Lookup(ctx context.Context, scope LPNCommandScope, lpn string) (*LPNDetail, error) {
	hu, err := s.QCPalletRepo.FindScopedHandlingUnitByLPN(ctx, scope.TenantID, scope.WarehouseID, lpn)
	if err != nil {
		return nil, apperr.ErrNotFound("LPN")
	}
	return s.Get(ctx, scope, hu.ID)
}

func (s *LPNService) Create(ctx context.Context, scope LPNCommandScope, input CreateHandlingUnitInput) (*domain.HandlingUnit, error) {
	var created *domain.HandlingUnit
	if !validHUType(input.HUType) {
		return nil, apperr.ErrValidation("hu_type must be pallet, carton, tote, or inner pack")
	}
	err := s.Uow.Do(ctx, func(txCtx context.Context) error {
		now := time.Now().UTC()
		lpn := strings.ToUpper(strings.TrimSpace(input.LPNCode))
		if lpn == "" {
			lpn = newLPNCode(input.HUType, now)
		}
		hu := &domain.HandlingUnit{
			ID: uuid.New(), TenantID: scope.TenantID, WarehouseID: scope.WarehouseID,
			HUNo: lpn, LPNCode: lpn, HUType: &input.HUType, Status: domain.HUStatusCreated,
			CurrentBinID: input.BinID, CreatedBy: &scope.UserID, UpdatedBy: &scope.UserID,
			CreatedAt: now, UpdatedAt: now,
		}
		if err := s.QCPalletRepo.SaveHandlingUnit(txCtx, hu); err != nil {
			return err
		}
		for _, item := range input.Contents {
			if item.Qty <= 0 {
				return apperr.ErrValidation("content quantity must be greater than zero")
			}
			if err := s.QCPalletRepo.SaveHUContent(txCtx, &domain.HUContent{
				ID: uuid.New(), TenantID: scope.TenantID, HUID: hu.ID, ProductID: item.ProductID,
				Qty: item.Qty, LotNo: item.LotNo, ExpiryDate: item.ExpiryDate, CreatedAt: now,
			}); err != nil {
				return err
			}
		}
		if err := s.record(txCtx, scope, hu.ID, "CREATED", nil, statusPtr(domain.HUStatusCreated), nil, nil, &lpn, map[string]any{"hu_type": input.HUType}); err != nil {
			return err
		}
		created = hu
		return nil
	})
	return created, err
}

func (s *LPNService) Split(ctx context.Context, input SplitLPNInput) (*domain.HandlingUnit, error) {
	if len(input.SplitItems) == 0 {
		return nil, apperr.ErrValidation("split_items is required")
	}
	var created *domain.HandlingUnit
	err := s.Uow.Do(ctx, func(txCtx context.Context) error {
		source, err := s.QCPalletRepo.FindScopedHandlingUnit(txCtx, input.TenantID, input.WarehouseID, input.SourceID)
		if err != nil {
			return apperr.ErrNotFound("source LPN")
		}
		if source.Status == domain.HUStatusClosed {
			return apperr.ErrConflict("closed LPN cannot be split")
		}
		now := time.Now().UTC()
		huType := source.HUType
		if input.HUType != nil {
			huType = input.HUType
		}
		if huType == nil || !validHUType(*huType) {
			return apperr.ErrValidation("hu_type must be pallet, carton, tote, or inner pack")
		}
		lpn := strings.ToUpper(strings.TrimSpace(input.LPNCode))
		if lpn == "" {
			lpn = newLPNCode(*huType, now)
		}
		targetBin := source.CurrentBinID
		if input.TargetBinID != nil {
			targetBin = input.TargetBinID
		}
		newHU := &domain.HandlingUnit{
			ID: uuid.New(), TenantID: input.TenantID, WarehouseID: input.WarehouseID,
			HUNo: lpn, LPNCode: lpn, HUType: huType, Status: source.Status,
			CurrentBinID: targetBin, CreatedBy: &input.UserID, UpdatedBy: &input.UserID,
			CreatedAt: now, UpdatedAt: now,
		}
		if err := s.QCPalletRepo.SaveHandlingUnit(txCtx, newHU); err != nil {
			return err
		}
		for _, requested := range input.SplitItems {
			if requested.Qty <= 0 {
				return apperr.ErrValidation("split quantity must be greater than zero")
			}
			content := findContent(source.Contents, requested)
			if content == nil || content.Qty < requested.Qty {
				return apperr.ErrConflict("split quantity exceeds source LPN content")
			}
			content.Qty -= requested.Qty
			if content.Qty == 0 {
				if err := s.QCPalletRepo.DeleteHUContent(txCtx, input.TenantID, content.ID); err != nil {
					return err
				}
			} else if err := s.QCPalletRepo.UpdateHUContent(txCtx, content); err != nil {
				return err
			}
			if err := s.QCPalletRepo.SaveHUContent(txCtx, &domain.HUContent{
				ID: uuid.New(), TenantID: input.TenantID, HUID: newHU.ID, ProductID: requested.ProductID,
				Qty: requested.Qty, LotNo: requested.LotNo, ExpiryDate: requested.ExpiryDate, CreatedAt: now,
			}); err != nil {
				return err
			}
		}
		source.UpdatedAt, source.UpdatedBy = now, &input.UserID
		if err := s.QCPalletRepo.UpdateHandlingUnit(txCtx, source); err != nil {
			return err
		}
		if err := s.record(txCtx, input.LPNCommandScope, source.ID, "SPLIT_SOURCE", &source.Status, &source.Status, &newHU.ID, nil, nil, map[string]any{"new_lpn_code": lpn}); err != nil {
			return err
		}
		if err := s.record(txCtx, input.LPNCommandScope, newHU.ID, "SPLIT_CREATED", nil, &newHU.Status, &source.ID, nil, &lpn, map[string]any{"source_lpn_code": source.LPNCode}); err != nil {
			return err
		}
		created = newHU
		return nil
	})
	return created, err
}

func (s *LPNService) Merge(ctx context.Context, input MergeLPNInput) (*domain.HandlingUnit, error) {
	if len(input.SourceIDs) == 0 {
		return nil, apperr.ErrValidation("source_lpn_ids is required")
	}
	var target *domain.HandlingUnit
	err := s.Uow.Do(ctx, func(txCtx context.Context) error {
		var err error
		target, err = s.QCPalletRepo.FindScopedHandlingUnit(txCtx, input.TenantID, input.WarehouseID, input.TargetID)
		if err != nil {
			return apperr.ErrNotFound("target LPN")
		}
		if target.Status == domain.HUStatusClosed {
			return apperr.ErrConflict("closed LPN cannot receive a merge")
		}
		now := time.Now().UTC()
		for _, sourceID := range input.SourceIDs {
			if sourceID == input.TargetID {
				return apperr.ErrValidation("target LPN cannot be a merge source")
			}
			source, err := s.QCPalletRepo.FindScopedHandlingUnit(txCtx, input.TenantID, input.WarehouseID, sourceID)
			if err != nil {
				return apperr.ErrNotFound("source LPN")
			}
			if source.Status == domain.HUStatusClosed {
				return apperr.ErrConflict("closed LPN cannot be merged")
			}
			children, err := s.QCPalletRepo.ListChildHandlingUnits(txCtx, input.TenantID, input.WarehouseID, source.ID)
			if err != nil {
				return err
			}
			if len(children) > 0 {
				return apperr.ErrConflict("source LPN contains nested units; detach or reparent children before merge")
			}
			for _, content := range source.Contents {
				content.ID = uuid.New()
				content.HUID = target.ID
				content.CreatedAt = now
				if err := s.QCPalletRepo.SaveHUContent(txCtx, &content); err != nil {
					return err
				}
			}
			before := source.Status
			source.Status, source.ClosedAt, source.UpdatedAt, source.UpdatedBy = domain.HUStatusClosed, &now, now, &input.UserID
			if err := s.QCPalletRepo.UpdateHandlingUnit(txCtx, source); err != nil {
				return err
			}
			if err := s.record(txCtx, input.LPNCommandScope, source.ID, "MERGED_OUT", &before, statusPtr(domain.HUStatusClosed), &target.ID, nil, nil, map[string]any{"target_lpn_code": target.LPNCode}); err != nil {
				return err
			}
		}
		target.UpdatedAt, target.UpdatedBy = now, &input.UserID
		if err := s.QCPalletRepo.UpdateHandlingUnit(txCtx, target); err != nil {
			return err
		}
		return s.record(txCtx, input.LPNCommandScope, target.ID, "MERGED_IN", &target.Status, &target.Status, nil, nil, nil, map[string]any{"source_count": len(input.SourceIDs)})
	})
	return target, err
}

func (s *LPNService) Relabel(ctx context.Context, input RelabelLPNInput) (*domain.HandlingUnit, error) {
	code := strings.ToUpper(strings.TrimSpace(input.NewLPNCode))
	if code == "" {
		return nil, apperr.ErrValidation("new_lpn_code is required")
	}
	var hu *domain.HandlingUnit
	err := s.Uow.Do(ctx, func(txCtx context.Context) error {
		var err error
		hu, err = s.QCPalletRepo.FindScopedHandlingUnit(txCtx, input.TenantID, input.WarehouseID, input.ID)
		if err != nil {
			return apperr.ErrNotFound("LPN")
		}
		if hu.Status == domain.HUStatusClosed {
			return apperr.ErrConflict("closed LPN cannot be relabeled")
		}
		old := hu.LPNCode
		hu.LPNCode, hu.HUNo, hu.UpdatedAt, hu.UpdatedBy = code, code, time.Now().UTC(), &input.UserID
		if err := s.QCPalletRepo.UpdateHandlingUnit(txCtx, hu); err != nil {
			return err
		}
		return s.record(txCtx, input.LPNCommandScope, hu.ID, "RELABELED", &hu.Status, &hu.Status, nil, &old, &code, map[string]any{"reason": input.Reason})
	})
	return hu, err
}

func (s *LPNService) Reprint(ctx context.Context, scope LPNCommandScope, id uuid.UUID) error {
	return s.Uow.Do(ctx, func(txCtx context.Context) error {
		hu, err := s.QCPalletRepo.FindScopedHandlingUnit(txCtx, scope.TenantID, scope.WarehouseID, id)
		if err != nil {
			return apperr.ErrNotFound("LPN")
		}
		return s.record(txCtx, scope, hu.ID, "LABEL_REPRINTED", &hu.Status, &hu.Status, nil, nil, &hu.LPNCode, map[string]any{
			"lpn_code": hu.LPNCode,
		})
	})
}

func (s *LPNService) Transition(ctx context.Context, input TransitionLPNInput) (*domain.HandlingUnit, error) {
	var hu *domain.HandlingUnit
	err := s.Uow.Do(ctx, func(txCtx context.Context) error {
		var err error
		hu, err = s.QCPalletRepo.FindScopedHandlingUnit(txCtx, input.TenantID, input.WarehouseID, input.ID)
		if err != nil {
			return apperr.ErrNotFound("LPN")
		}
		if !hu.Status.CanTransitionTo(input.Status) {
			return apperr.ErrConflict(fmt.Sprintf("LPN cannot transition from %s to %s", hu.Status, input.Status))
		}
		before := hu.Status
		now := time.Now().UTC()
		hu.Status, hu.UpdatedAt, hu.UpdatedBy = input.Status, now, &input.UserID
		if input.Status == domain.HUStatusClosed {
			hu.ClosedAt = &now
		}
		if err := s.QCPalletRepo.UpdateHandlingUnit(txCtx, hu); err != nil {
			return err
		}
		return s.record(txCtx, input.LPNCommandScope, hu.ID, "STATUS_CHANGED", &before, &input.Status, nil, nil, nil, map[string]any{"reason": input.Reason})
	})
	return hu, err
}

func (s *LPNService) Tree(ctx context.Context, scope LPNCommandScope, id uuid.UUID) (*LPNTreeNode, error) {
	hu, err := s.QCPalletRepo.FindScopedHandlingUnit(ctx, scope.TenantID, scope.WarehouseID, id)
	if err != nil {
		return nil, apperr.ErrNotFound("LPN")
	}
	return s.treeNode(ctx, scope, *hu, 0, map[uuid.UUID]bool{})
}

func (s *LPNService) AddChild(ctx context.Context, input ReparentLPNInput) error {
	if input.ParentID == input.ChildID {
		return apperr.ErrValidation("an LPN cannot contain itself")
	}
	return s.Uow.Do(ctx, func(txCtx context.Context) error {
		parent, err := s.QCPalletRepo.FindScopedHandlingUnit(txCtx, input.TenantID, input.WarehouseID, input.ParentID)
		if err != nil {
			return apperr.ErrNotFound("parent LPN")
		}
		child, err := s.QCPalletRepo.FindScopedHandlingUnit(txCtx, input.TenantID, input.WarehouseID, input.ChildID)
		if err != nil {
			return apperr.ErrNotFound("child LPN")
		}
		if parent.Status == domain.HUStatusClosed || child.Status == domain.HUStatusClosed {
			return apperr.ErrConflict("closed LPN cannot be reparented")
		}
		if err := validateParentChild(parent, child); err != nil {
			return err
		}
		if cycle, err := s.contains(txCtx, input.LPNCommandScope, child.ID, parent.ID, map[uuid.UUID]bool{}); err != nil || cycle {
			if err != nil {
				return err
			}
			return apperr.ErrConflict("containment would create a cycle")
		}
		previousParentID := child.ParentHUID
		if previousParentID != nil && *previousParentID == parent.ID {
			return apperr.ErrConflict("LPN is already contained by the selected parent")
		}
		child.ParentHUID, child.UpdatedAt, child.UpdatedBy = &parent.ID, time.Now().UTC(), &input.UserID
		if err := s.QCPalletRepo.UpdateHandlingUnit(txCtx, child); err != nil {
			return err
		}
		if previousParentID != nil {
			if err := s.record(txCtx, input.LPNCommandScope, *previousParentID, "CHILD_REMOVED", nil, nil, &child.ID, nil, nil, map[string]any{"child_lpn_code": child.LPNCode, "reparented_to": parent.ID}); err != nil {
				return err
			}
		}
		if err := s.record(txCtx, input.LPNCommandScope, child.ID, "PARENT_CHANGED", &child.Status, &child.Status, &parent.ID, nil, nil, map[string]any{"previous_parent_id": previousParentID, "new_parent_id": parent.ID}); err != nil {
			return err
		}
		return s.record(txCtx, input.LPNCommandScope, parent.ID, "CHILD_ADDED", &parent.Status, &parent.Status, &child.ID, nil, nil, map[string]any{"child_lpn_code": child.LPNCode, "previous_parent_id": previousParentID})
	})
}

func (s *LPNService) RemoveChild(ctx context.Context, input ReparentLPNInput) error {
	return s.Uow.Do(ctx, func(txCtx context.Context) error {
		child, err := s.QCPalletRepo.FindScopedHandlingUnit(txCtx, input.TenantID, input.WarehouseID, input.ChildID)
		if err != nil || child.ParentHUID == nil || *child.ParentHUID != input.ParentID {
			return apperr.ErrNotFound("child LPN on parent")
		}
		child.ParentHUID, child.UpdatedAt, child.UpdatedBy = nil, time.Now().UTC(), &input.UserID
		if err := s.QCPalletRepo.UpdateHandlingUnit(txCtx, child); err != nil {
			return err
		}
		if err := s.record(txCtx, input.LPNCommandScope, child.ID, "PARENT_REMOVED", &child.Status, &child.Status, &input.ParentID, nil, nil, map[string]any{"previous_parent_id": input.ParentID}); err != nil {
			return err
		}
		return s.record(txCtx, input.LPNCommandScope, input.ParentID, "CHILD_REMOVED", nil, nil, &child.ID, nil, nil, map[string]any{"child_lpn_code": child.LPNCode})
	})
}

func (s *LPNService) treeNode(ctx context.Context, scope LPNCommandScope, hu domain.HandlingUnit, level int, visited map[uuid.UUID]bool) (*LPNTreeNode, error) {
	if visited[hu.ID] {
		return nil, apperr.ErrConflict("containment cycle detected")
	}
	visited[hu.ID] = true
	node := &LPNTreeNode{LPN: hu, Level: level, Children: []LPNTreeNode{}}
	rollups := make(map[string]LPNContentRollup)
	for _, content := range hu.Contents {
		node.DirectQty += content.Qty
		addRollup(rollups, content.ProductID, stringValue(content.LotNo), content.Qty)
	}
	children, err := s.QCPalletRepo.ListChildHandlingUnits(ctx, scope.TenantID, scope.WarehouseID, hu.ID)
	if err != nil {
		return nil, err
	}
	for _, child := range children {
		subtree, err := s.treeNode(ctx, scope, child, level+1, visited)
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, *subtree)
		for _, content := range subtree.RollupContents {
			addRollup(rollups, content.ProductID, content.LotNo, content.Qty)
		}
	}
	for _, content := range rollups {
		node.TotalQty += content.Qty
		node.RollupContents = append(node.RollupContents, content)
	}
	sort.Slice(node.RollupContents, func(i, j int) bool {
		if node.RollupContents[i].ProductID == node.RollupContents[j].ProductID {
			return node.RollupContents[i].LotNo < node.RollupContents[j].LotNo
		}
		return node.RollupContents[i].ProductID.String() < node.RollupContents[j].ProductID.String()
	})
	node.MixedSKU = distinctProductCount(node.RollupContents) > 1
	delete(visited, hu.ID)
	return node, nil
}

func (s *LPNService) contains(ctx context.Context, scope LPNCommandScope, rootID, soughtID uuid.UUID, visited map[uuid.UUID]bool) (bool, error) {
	if visited[rootID] {
		return false, apperr.ErrConflict("existing containment cycle detected")
	}
	visited[rootID] = true
	children, err := s.QCPalletRepo.ListChildHandlingUnits(ctx, scope.TenantID, scope.WarehouseID, rootID)
	if err != nil {
		return false, err
	}
	for _, child := range children {
		if child.ID == soughtID {
			return true, nil
		}
		found, err := s.contains(ctx, scope, child.ID, soughtID, visited)
		if err != nil || found {
			return found, err
		}
	}
	delete(visited, rootID)
	return false, nil
}

func (s *LPNService) record(ctx context.Context, scope LPNCommandScope, huID uuid.UUID, eventType string, before, after *domain.HUStatus, related *uuid.UUID, oldLPN, newLPN *string, payload map[string]any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if err := s.QCPalletRepo.SaveHUEvent(ctx, &domain.HUEvent{
		ID: uuid.New(), TenantID: scope.TenantID, WarehouseID: scope.WarehouseID, HUID: huID,
		EventType: eventType, PreviousStatus: before, NewStatus: after, RelatedHUID: related,
		PreviousLPNCode: oldLPN, NewLPNCode: newLPN, Payload: raw, PerformedBy: &scope.UserID,
		CreatedAt: time.Now().UTC(),
	}); err != nil {
		return err
	}
	return s.emitOutboxEvent(ctx, scope.TenantID, huID, "HandlingUnit", "HandlingUnit"+eventType, map[string]any{
		"hu_id": huID, "warehouse_id": scope.WarehouseID, "event_type": eventType, "payload": payload,
	})
}

func newLPNCode(huType domain.HUType, now time.Time) string {
	prefix := map[domain.HUType]string{domain.HUTypePallet: "PAL", domain.HUTypeCarton: "CTN", domain.HUTypeTote: "TOT", domain.HUTypeInnerPack: "IPK"}[huType]
	return fmt.Sprintf("LPN-%s-%s-%06d", prefix, now.Format("060102"), now.UnixNano()%1000000)
}

func statusPtr(status domain.HUStatus) *domain.HUStatus { return &status }

func findContent(contents []domain.HUContent, item HUContentInput) *domain.HUContent {
	for idx := range contents {
		content := &contents[idx]
		if content.ProductID == item.ProductID && stringValue(content.LotNo) == stringValue(item.LotNo) {
			return content
		}
	}
	return nil
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func validHUType(value domain.HUType) bool {
	return value >= domain.HUTypePallet && value <= domain.HUTypeInnerPack
}

func validateParentChild(parent, child *domain.HandlingUnit) error {
	if parent.HUType == nil || child.HUType == nil || !validHUType(*parent.HUType) || !validHUType(*child.HUType) {
		return apperr.ErrValidation("parent and child must have supported handling-unit types")
	}
	allowed := false
	switch *parent.HUType {
	case domain.HUTypePallet:
		allowed = *child.HUType == domain.HUTypeCarton || *child.HUType == domain.HUTypeTote || *child.HUType == domain.HUTypeInnerPack
	case domain.HUTypeCarton, domain.HUTypeTote:
		allowed = *child.HUType == domain.HUTypeInnerPack
	}
	if !allowed {
		return apperr.ErrConflict(fmt.Sprintf("%s cannot contain %s", parent.HUType.String(), child.HUType.String()))
	}
	return nil
}

func addRollup(rollups map[string]LPNContentRollup, productID uuid.UUID, lotNo string, qty float64) {
	key := productID.String() + "|" + lotNo
	content := rollups[key]
	content.ProductID, content.LotNo, content.Qty = productID, lotNo, content.Qty+qty
	rollups[key] = content
}

func distinctProductCount(contents []LPNContentRollup) int {
	products := make(map[uuid.UUID]bool)
	for _, content := range contents {
		products[content.ProductID] = true
	}
	return len(products)
}
