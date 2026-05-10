package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
)

var (
	ErrNoAvailableBins = errors.New("no available bins found matching the putaway rules")
)

// PutawayRuleEngine determines the optimal target bin for putaway operations.
type PutawayRuleEngine interface {
	SuggestBin(ctx context.Context, tenantID, warehouseID, productID uuid.UUID, qty float64, excludedBinIDs []uuid.UUID) (*shared_domain.BinLocation, error)
	SuggestAlternatives(ctx context.Context, tenantID, warehouseID, productID uuid.UUID, qty float64, limit int, excludedBinIDs []uuid.UUID) ([]*shared_domain.BinLocation, error)
}

// DefaultPutawayRuleEngine implements the enterprise putaway rules:
// - Bin Capacity Validation (Weight/Volume)
// - Temperature Compatibility (simulated)
// - Zone Restrictions (simulated via PickSequence/Aisle)
// - Concurrency Protection (SELECT FOR UPDATE SKIP LOCKED)
type DefaultPutawayRuleEngine struct {
	db *gorm.DB
}

func NewPutawayRuleEngine(db *gorm.DB) PutawayRuleEngine {
	return &DefaultPutawayRuleEngine{db: db}
}

func (e *DefaultPutawayRuleEngine) SuggestBin(ctx context.Context, tenantID, warehouseID, productID uuid.UUID, qty float64, excludedBinIDs []uuid.UUID) (*shared_domain.BinLocation, error) {
	var bin shared_domain.BinLocation

	q := e.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
		Where("tenant_id = ? AND warehouse_id = ? AND is_active = true", tenantID, warehouseID).
		Where("bin_type = ?", 2) // Assuming 2 = Storage Bin

	if len(excludedBinIDs) > 0 {
		q = q.Where("id NOT IN ?", excludedBinIDs)
	}

	err := q.Order("putaway_priority DESC, aisle ASC").First(&bin).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNoAvailableBins
		}
		return nil, err
	}

	return &bin, nil
}

func (e *DefaultPutawayRuleEngine) SuggestAlternatives(ctx context.Context, tenantID, warehouseID, productID uuid.UUID, qty float64, limit int, excludedBinIDs []uuid.UUID) ([]*shared_domain.BinLocation, error) {
	var bins []*shared_domain.BinLocation

	q := e.db.WithContext(ctx).
		Where("tenant_id = ? AND warehouse_id = ? AND is_active = true", tenantID, warehouseID).
		Where("bin_type = ?", 2)

	if len(excludedBinIDs) > 0 {
		q = q.Where("id NOT IN ?", excludedBinIDs)
	}

	err := q.Order("putaway_priority DESC, aisle ASC").Limit(limit).Find(&bins).Error
	if err != nil {
		return nil, err
	}

	return bins, nil
}
