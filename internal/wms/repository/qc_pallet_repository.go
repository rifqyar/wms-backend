package repository

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
)

type QCPalletRepository interface {
	// QC Rules
	FindBestQCRule(ctx context.Context, tenantID, warehouseID uuid.UUID, supplierID, productID *uuid.UUID) (*domain.QCRule, error)
	SaveQCRule(ctx context.Context, rule *domain.QCRule) error

	// QC Samples
	SaveQCSample(ctx context.Context, sample *domain.QCSample) error
	FindQCSample(ctx context.Context, id uuid.UUID) (*domain.QCSample, error)
	UpdateQCSample(ctx context.Context, sample *domain.QCSample) error

	// Handling Units
	SaveHandlingUnit(ctx context.Context, hu *domain.HandlingUnit) error
	FindHandlingUnit(ctx context.Context, id uuid.UUID) (*domain.HandlingUnit, error)
	FindHandlingUnitByLPN(ctx context.Context, tenantID uuid.UUID, lpn string) (*domain.HandlingUnit, error)
	UpdateHandlingUnit(ctx context.Context, hu *domain.HandlingUnit) error
	SaveHUContent(ctx context.Context, content *domain.HUContent) error
	DeleteHUContents(ctx context.Context, huID uuid.UUID) error

	// Enterprise LPN lifecycle
	ListHandlingUnits(ctx context.Context, tenantID, warehouseID uuid.UUID, search string, status *domain.HUStatus, limit, offset int) ([]domain.HandlingUnit, int64, error)
	FindScopedHandlingUnit(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*domain.HandlingUnit, error)
	FindScopedHandlingUnitByLPN(ctx context.Context, tenantID, warehouseID uuid.UUID, lpn string) (*domain.HandlingUnit, error)
	ListChildHandlingUnits(ctx context.Context, tenantID, warehouseID, parentID uuid.UUID) ([]domain.HandlingUnit, error)
	ListHUEvents(ctx context.Context, tenantID, warehouseID, huID uuid.UUID) ([]domain.HUEvent, error)
	SaveHUEvent(ctx context.Context, event *domain.HUEvent) error
	UpdateHUContent(ctx context.Context, content *domain.HUContent) error
	DeleteHUContent(ctx context.Context, tenantID, id uuid.UUID) error
}

type qcPalletRepository struct {
	defaultDB *gorm.DB
}

func NewQCPalletRepository(db *gorm.DB) QCPalletRepository {
	return &qcPalletRepository{defaultDB: db}
}

func (r *qcPalletRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

// ---- QC Rules ----

func (r *qcPalletRepository) FindBestQCRule(ctx context.Context, tenantID, warehouseID uuid.UUID, supplierID, productID *uuid.UUID) (*domain.QCRule, error) {
	var rule domain.QCRule

	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND is_active = true", tenantID, warehouseID)

	// Priority: product+supplier > supplier > product > warehouse-default
	// We order by priority DESC and pick the first match
	if supplierID != nil {
		q = q.Where("(supplier_id = ? OR supplier_id IS NULL)", *supplierID)
	}
	if productID != nil {
		q = q.Where("(product_id = ? OR product_id IS NULL)", *productID)
	}

	err := q.Order("priority DESC").First(&rule).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *qcPalletRepository) SaveQCRule(ctx context.Context, rule *domain.QCRule) error {
	return r.db(ctx).WithContext(ctx).Create(rule).Error
}

// ---- QC Samples ----

func (r *qcPalletRepository) SaveQCSample(ctx context.Context, sample *domain.QCSample) error {
	return r.db(ctx).WithContext(ctx).Create(sample).Error
}

func (r *qcPalletRepository) FindQCSample(ctx context.Context, id uuid.UUID) (*domain.QCSample, error) {
	var s domain.QCSample
	err := r.db(ctx).WithContext(ctx).Where("id = ?", id).First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *qcPalletRepository) UpdateQCSample(ctx context.Context, sample *domain.QCSample) error {
	return r.db(ctx).WithContext(ctx).Save(sample).Error
}

// ---- Handling Units ----

func (r *qcPalletRepository) SaveHandlingUnit(ctx context.Context, hu *domain.HandlingUnit) error {
	return r.db(ctx).WithContext(ctx).Create(hu).Error
}

func (r *qcPalletRepository) FindHandlingUnit(ctx context.Context, id uuid.UUID) (*domain.HandlingUnit, error) {
	var hu domain.HandlingUnit
	err := r.db(ctx).WithContext(ctx).
		Preload("Contents").
		Where("id = ?", id).
		First(&hu).Error
	if err != nil {
		return nil, err
	}
	return &hu, nil
}

func (r *qcPalletRepository) FindHandlingUnitByLPN(ctx context.Context, tenantID uuid.UUID, lpn string) (*domain.HandlingUnit, error) {
	var hu domain.HandlingUnit
	err := r.db(ctx).WithContext(ctx).
		Preload("Contents").
		Where("tenant_id = ? AND lpn_code = ?", tenantID, lpn).
		First(&hu).Error
	if err != nil {
		return nil, err
	}
	return &hu, nil
}

func (r *qcPalletRepository) UpdateHandlingUnit(ctx context.Context, hu *domain.HandlingUnit) error {
	return r.db(ctx).WithContext(ctx).Save(hu).Error
}

func (r *qcPalletRepository) SaveHUContent(ctx context.Context, content *domain.HUContent) error {
	return r.db(ctx).WithContext(ctx).Create(content).Error
}

func (r *qcPalletRepository) DeleteHUContents(ctx context.Context, huID uuid.UUID) error {
	return r.db(ctx).WithContext(ctx).Where("hu_id = ?", huID).Delete(&domain.HUContent{}).Error
}

func (r *qcPalletRepository) ListHandlingUnits(ctx context.Context, tenantID, warehouseID uuid.UUID, search string, status *domain.HUStatus, limit, offset int) ([]domain.HandlingUnit, int64, error) {
	var rows []domain.HandlingUnit
	var total int64
	q := r.db(ctx).WithContext(ctx).Model(&domain.HandlingUnit{}).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if value := strings.TrimSpace(search); value != "" {
		q = q.Where("LOWER(lpn_code) LIKE ?", "%"+strings.ToLower(value)+"%")
	}
	if status != nil {
		q = q.Where("status = ?", *status)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Order("updated_at DESC, lpn_code ASC").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (r *qcPalletRepository) FindScopedHandlingUnit(ctx context.Context, tenantID, warehouseID, id uuid.UUID) (*domain.HandlingUnit, error) {
	var hu domain.HandlingUnit
	err := r.db(ctx).WithContext(ctx).Preload("Contents").
		Where("tenant_id = ? AND warehouse_id = ? AND id = ?", tenantID, warehouseID, id).
		First(&hu).Error
	return &hu, err
}

func (r *qcPalletRepository) FindScopedHandlingUnitByLPN(ctx context.Context, tenantID, warehouseID uuid.UUID, lpn string) (*domain.HandlingUnit, error) {
	var hu domain.HandlingUnit
	err := r.db(ctx).WithContext(ctx).Preload("Contents").
		Where("tenant_id = ? AND warehouse_id = ? AND UPPER(lpn_code) = UPPER(?)", tenantID, warehouseID, strings.TrimSpace(lpn)).
		First(&hu).Error
	return &hu, err
}

func (r *qcPalletRepository) ListChildHandlingUnits(ctx context.Context, tenantID, warehouseID, parentID uuid.UUID) ([]domain.HandlingUnit, error) {
	var children []domain.HandlingUnit
	err := r.db(ctx).WithContext(ctx).Preload("Contents").
		Where("tenant_id = ? AND warehouse_id = ? AND parent_hu_id = ?", tenantID, warehouseID, parentID).
		Order("lpn_code ASC").Find(&children).Error
	return children, err
}

func (r *qcPalletRepository) ListHUEvents(ctx context.Context, tenantID, warehouseID, huID uuid.UUID) ([]domain.HUEvent, error) {
	var events []domain.HUEvent
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND hu_id = ?", tenantID, warehouseID, huID).
		Order("created_at DESC").Find(&events).Error
	return events, err
}

func (r *qcPalletRepository) SaveHUEvent(ctx context.Context, event *domain.HUEvent) error {
	return r.db(ctx).WithContext(ctx).Create(event).Error
}

func (r *qcPalletRepository) UpdateHUContent(ctx context.Context, content *domain.HUContent) error {
	return r.db(ctx).WithContext(ctx).Save(content).Error
}

func (r *qcPalletRepository) DeleteHUContent(ctx context.Context, tenantID, id uuid.UUID) error {
	return r.db(ctx).WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Delete(&domain.HUContent{}).Error
}
