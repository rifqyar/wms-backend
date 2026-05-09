// Package repository contains WMS persistence implementations.
package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/wms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/pagination"
)

// InboundRepository defines the WMS inbound persistence contract.
type InboundRepository interface {
	Save(ctx context.Context, inbound *domain.Inbound) error
	FindByID(ctx context.Context, id string) (*domain.Inbound, error)
	List(ctx context.Context, page pagination.Request, status domain.InboundStatus) ([]*domain.Inbound, int64, error)
	Update(ctx context.Context, inbound *domain.Inbound) error
}

// GORMInboundRepository implements InboundRepository using GORM.
type GORMInboundRepository struct {
	shared.BaseRepository
}

func NewGORMInboundRepository(db *gorm.DB) *GORMInboundRepository {
	return &GORMInboundRepository{BaseRepository: shared.NewBaseRepository(db)}
}

func (r *GORMInboundRepository) Save(ctx context.Context, inbound *domain.Inbound) error {
	return r.DB(ctx).Create(inbound).Error
}

func (r *GORMInboundRepository) FindByID(ctx context.Context, id string) (*domain.Inbound, error) {
	var inbound domain.Inbound
	err := r.DB(ctx).Preload("Lines").Where("id = ?", id).First(&inbound).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.ErrNotFound("inbound")
	}
	return &inbound, err
}

func (r *GORMInboundRepository) List(
	ctx context.Context,
	page pagination.Request,
	status domain.InboundStatus,
) ([]*domain.Inbound, int64, error) {
	var (
		inbounds []*domain.Inbound
		total    int64
	)
	q := r.DB(ctx)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Model(&domain.Inbound{}).Count(&total)
	err := q.Preload("Lines").
		Order("created_at DESC").
		Limit(page.Limit).
		Offset(page.Offset()).
		Find(&inbounds).Error
	return inbounds, total, err
}

func (r *GORMInboundRepository) Update(ctx context.Context, inbound *domain.Inbound) error {
	return r.DB(ctx).Save(inbound).Error
}
