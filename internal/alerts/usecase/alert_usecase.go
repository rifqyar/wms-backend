package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"
	alertRepo "github.com/rifqyar/wms-backend/internal/alerts/repository"
	projectionDomain "github.com/rifqyar/wms-backend/internal/projection/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"gorm.io/gorm"
)

type AlertUseCase struct {
	repo *alertRepo.AlertRepository
}

func NewAlertUseCase(repo *alertRepo.AlertRepository) *AlertUseCase {
	return &AlertUseCase{repo: repo}
}

func (u *AlertUseCase) List(ctx context.Context, filter alertRepo.AlertFilter) ([]projectionDomain.Alert, error) {
	return u.repo.List(ctx, filter)
}

func (u *AlertUseCase) Get(ctx context.Context, tenantID uuid.UUID, warehouseID *uuid.UUID, id uuid.UUID) (*projectionDomain.Alert, error) {
	alert, err := u.repo.Get(ctx, tenantID, warehouseID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("alert")
	}
	return alert, err
}

func (u *AlertUseCase) Acknowledge(ctx context.Context, tenantID uuid.UUID, warehouseID *uuid.UUID, id uuid.UUID) (*projectionDomain.Alert, error) {
	return u.changeStatus(ctx, tenantID, warehouseID, id, projectionDomain.AlertStatusAcknowledged)
}

func (u *AlertUseCase) Resolve(ctx context.Context, tenantID uuid.UUID, warehouseID *uuid.UUID, id uuid.UUID) (*projectionDomain.Alert, error) {
	return u.changeStatus(ctx, tenantID, warehouseID, id, projectionDomain.AlertStatusResolved)
}

func (u *AlertUseCase) Dismiss(ctx context.Context, tenantID uuid.UUID, warehouseID *uuid.UUID, id uuid.UUID) (*projectionDomain.Alert, error) {
	return u.changeStatus(ctx, tenantID, warehouseID, id, projectionDomain.AlertStatusDismissed)
}

func (u *AlertUseCase) changeStatus(ctx context.Context, tenantID uuid.UUID, warehouseID *uuid.UUID, id uuid.UUID, status projectionDomain.AlertStatus) (*projectionDomain.Alert, error) {
	alert, err := u.repo.ChangeStatus(ctx, tenantID, warehouseID, id, status)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("alert")
	}
	return alert, err
}
