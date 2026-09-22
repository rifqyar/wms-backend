package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
)

type LoadPlanRepository interface {
	Save(ctx context.Context, plan *domain.LoadPlan) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.LoadPlan, error)
	List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.LoadPlanStatus) ([]*domain.LoadPlan, int64, error)
	Update(ctx context.Context, plan *domain.LoadPlan) error
}

type loadPlanRepository struct {
	defaultDB *gorm.DB
}

func NewLoadPlanRepository(db *gorm.DB) LoadPlanRepository {
	return &loadPlanRepository{defaultDB: db}
}

func (r *loadPlanRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *loadPlanRepository) Save(ctx context.Context, plan *domain.LoadPlan) error {
	return r.db(ctx).WithContext(ctx).Create(plan).Error
}

func (r *loadPlanRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.LoadPlan, error) {
	var plan domain.LoadPlan
	err := r.db(ctx).WithContext(ctx).
		Preload("Details").
		Where("id = ?", id).
		First(&plan).Error
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

func (r *loadPlanRepository) List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.LoadPlanStatus) ([]*domain.LoadPlan, int64, error) {
	var (
		rows  []*domain.LoadPlan
		total int64
	)
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if status != nil {
		q = q.Where("load_status = ?", *status)
	}
	q.Model(&domain.LoadPlan{}).Count(&total)
	err := q.Preload("Details").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	return rows, total, err
}

func (r *loadPlanRepository) Update(ctx context.Context, plan *domain.LoadPlan) error {
	return r.db(ctx).WithContext(ctx).Save(plan).Error
}

// ---- OutboundApproval Repository ------------------------------------------

type OutboundApprovalRepository interface {
	Save(ctx context.Context, approval *domain.OutboundApproval) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.OutboundApproval, error)
	FindByOutboundHeaderID(ctx context.Context, tenantID, outboundHeaderID uuid.UUID) ([]*domain.OutboundApproval, error)
	List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.OutboundApprovalStatus) ([]*domain.OutboundApproval, int64, error)
	Update(ctx context.Context, approval *domain.OutboundApproval) error
}

type outboundApprovalRepository struct {
	defaultDB *gorm.DB
}

func NewOutboundApprovalRepository(db *gorm.DB) OutboundApprovalRepository {
	return &outboundApprovalRepository{defaultDB: db}
}

func (r *outboundApprovalRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *outboundApprovalRepository) Save(ctx context.Context, approval *domain.OutboundApproval) error {
	return r.db(ctx).WithContext(ctx).Create(approval).Error
}

func (r *outboundApprovalRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.OutboundApproval, error) {
	var approval domain.OutboundApproval
	err := r.db(ctx).WithContext(ctx).Where("id = ?", id).First(&approval).Error
	if err != nil {
		return nil, err
	}
	return &approval, nil
}

func (r *outboundApprovalRepository) FindByOutboundHeaderID(ctx context.Context, tenantID, outboundHeaderID uuid.UUID) ([]*domain.OutboundApproval, error) {
	var approvals []*domain.OutboundApproval
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND outbound_header_id = ?", tenantID, outboundHeaderID).
		Order("created_at DESC").
		Find(&approvals).Error
	return approvals, err
}

func (r *outboundApprovalRepository) List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.OutboundApprovalStatus) ([]*domain.OutboundApproval, int64, error) {
	var (
		approvals []*domain.OutboundApproval
		total     int64
	)
	q := r.db(ctx).WithContext(ctx).
		Model(&domain.OutboundApproval{}).
		Joins("JOIN wms.wms_outbound_headers oh ON oh.id = wms.wms_outbound_approvals.outbound_header_id").
		Where("wms.wms_outbound_approvals.tenant_id = ? AND oh.warehouse_id = ?", tenantID, warehouseID)
	if status != nil {
		q = q.Where("wms.wms_outbound_approvals.approval_status = ?", *status)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := q.
		Order("wms.wms_outbound_approvals.requested_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&approvals).Error
	return approvals, total, err
}

func (r *outboundApprovalRepository) Update(ctx context.Context, approval *domain.OutboundApproval) error {
	return r.db(ctx).WithContext(ctx).Save(approval).Error
}

// ---- OutboundException Repository -------------------------------------------

type OutboundExceptionRepository interface {
	Save(ctx context.Context, exception *domain.OutboundException) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.OutboundException, error)
	FindOpenBySource(ctx context.Context, tenantID uuid.UUID, sourceType domain.OutboundExceptionSourceType, sourceID uuid.UUID) (*domain.OutboundException, error)
	List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.OutboundExceptionStatus) ([]*domain.OutboundException, int64, error)
	Update(ctx context.Context, exception *domain.OutboundException) error
}

type outboundExceptionRepository struct {
	defaultDB *gorm.DB
}

func NewOutboundExceptionRepository(db *gorm.DB) OutboundExceptionRepository {
	return &outboundExceptionRepository{defaultDB: db}
}

func (r *outboundExceptionRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *outboundExceptionRepository) Save(ctx context.Context, exception *domain.OutboundException) error {
	return r.db(ctx).WithContext(ctx).Create(exception).Error
}

func (r *outboundExceptionRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.OutboundException, error) {
	var exception domain.OutboundException
	err := r.db(ctx).WithContext(ctx).Where("id = ?", id).First(&exception).Error
	if err != nil {
		return nil, err
	}
	return &exception, nil
}

func (r *outboundExceptionRepository) FindOpenBySource(ctx context.Context, tenantID uuid.UUID, sourceType domain.OutboundExceptionSourceType, sourceID uuid.UUID) (*domain.OutboundException, error) {
	var exception domain.OutboundException
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND source_type = ? AND source_id = ? AND exception_status = ?", tenantID, sourceType, sourceID, domain.OutboundExceptionOpen).
		Order("created_at DESC").
		First(&exception).Error
	if err != nil {
		return nil, err
	}
	return &exception, nil
}

func (r *outboundExceptionRepository) List(ctx context.Context, tenantID, warehouseID uuid.UUID, limit, offset int, status *domain.OutboundExceptionStatus) ([]*domain.OutboundException, int64, error) {
	var (
		rows  []*domain.OutboundException
		total int64
	)
	q := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ?", tenantID, warehouseID)
	if status != nil {
		q = q.Where("exception_status = ?", *status)
	}
	q.Model(&domain.OutboundException{}).Count(&total)
	err := q.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	return rows, total, err
}

func (r *outboundExceptionRepository) Update(ctx context.Context, exception *domain.OutboundException) error {
	return r.db(ctx).WithContext(ctx).Save(exception).Error
}

// ---- ShippingLabel Repository -----------------------------------------------

type ShippingLabelRepository interface {
	Save(ctx context.Context, label *domain.ShippingLabel) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.ShippingLabel, error)
	FindByLabelNo(ctx context.Context, tenantID uuid.UUID, labelNo string) (*domain.ShippingLabel, error)
	FindByPODToken(ctx context.Context, token string) (*domain.ShippingLabel, error)
	FindByShipmentID(ctx context.Context, tenantID, shipmentID uuid.UUID) ([]*domain.ShippingLabel, error)
}

type shippingLabelRepository struct {
	defaultDB *gorm.DB
}

func NewShippingLabelRepository(db *gorm.DB) ShippingLabelRepository {
	return &shippingLabelRepository{defaultDB: db}
}

func (r *shippingLabelRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *shippingLabelRepository) Save(ctx context.Context, label *domain.ShippingLabel) error {
	return r.db(ctx).WithContext(ctx).Create(label).Error
}

func (r *shippingLabelRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.ShippingLabel, error) {
	var label domain.ShippingLabel
	err := r.db(ctx).WithContext(ctx).Where("id = ?", id).First(&label).Error
	if err != nil {
		return nil, err
	}
	return &label, nil
}

func (r *shippingLabelRepository) FindByLabelNo(ctx context.Context, tenantID uuid.UUID, labelNo string) (*domain.ShippingLabel, error) {
	var label domain.ShippingLabel
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND label_no = ?", tenantID, labelNo).
		First(&label).Error
	if err != nil {
		return nil, err
	}
	return &label, nil
}

func (r *shippingLabelRepository) FindByPODToken(ctx context.Context, token string) (*domain.ShippingLabel, error) {
	var label domain.ShippingLabel
	err := r.db(ctx).WithContext(ctx).
		Where("label_data ->> 'pod_token' = ?", token).
		First(&label).Error
	if err != nil {
		return nil, err
	}
	return &label, nil
}

func (r *shippingLabelRepository) FindByShipmentID(ctx context.Context, tenantID, shipmentID uuid.UUID) ([]*domain.ShippingLabel, error) {
	var labels []*domain.ShippingLabel
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND shipment_id = ?", tenantID, shipmentID).
		Order("generated_at DESC").
		Find(&labels).Error
	return labels, err
}
