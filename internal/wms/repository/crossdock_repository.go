package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
)

type CrossDockRepository interface {
	Save(ctx context.Context, exec *domain.CrossDockExecution) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.CrossDockExecution, error)
	FindByInboundDetail(ctx context.Context, tenantID, inboundDetailID uuid.UUID) ([]*domain.CrossDockExecution, error)
	Update(ctx context.Context, exec *domain.CrossDockExecution) error
}

type crossDockRepository struct {
	defaultDB *gorm.DB
}

func NewCrossDockRepository(db *gorm.DB) CrossDockRepository {
	return &crossDockRepository{defaultDB: db}
}

func (r *crossDockRepository) db(ctx context.Context) *gorm.DB {
	return transaction.GetTx(ctx, r.defaultDB)
}

func (r *crossDockRepository) Save(ctx context.Context, exec *domain.CrossDockExecution) error {
	return r.db(ctx).WithContext(ctx).Create(exec).Error
}

func (r *crossDockRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.CrossDockExecution, error) {
	var exec domain.CrossDockExecution
	err := r.db(ctx).WithContext(ctx).First(&exec, "id = ?", id).Error
	return &exec, err
}

func (r *crossDockRepository) FindByInboundDetail(ctx context.Context, tenantID, inboundDetailID uuid.UUID) ([]*domain.CrossDockExecution, error) {
	var execs []*domain.CrossDockExecution
	err := r.db(ctx).WithContext(ctx).
		Where("tenant_id = ? AND inbound_detail_id = ?", tenantID, inboundDetailID).
		Find(&execs).Error
	return execs, err
}

func (r *crossDockRepository) Update(ctx context.Context, exec *domain.CrossDockExecution) error {
	return r.db(ctx).WithContext(ctx).Save(exec).Error
}
