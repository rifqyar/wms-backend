package repository

import (
	"context"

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
