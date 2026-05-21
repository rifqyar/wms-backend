// Package repository defines all inventory persistence interfaces.
package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rifqyar/wms-backend/internal/inventory/domain"
	projection_domain "github.com/rifqyar/wms-backend/internal/projection/domain"
)

// StockRepository defines the persistence contract for InventoryBalance aggregates.
// All write operations MUST be called within a transaction.
type StockRepository interface {
	// FindBalance retrieves a specific stock line by its full composite key.
	FindBalance(ctx context.Context, tenantID, warehouseID, productID, binLocationID uuid.UUID, status domain.InventoryStatus, batchNo, serialNo string) (*domain.InventoryBalance, error)

	// FindBalanceByProductAndBatch retrieves a stock line by tenant, warehouse, product, batch, serial (regardless of status).
	FindBalanceByProductAndBatch(ctx context.Context, tenantID, warehouseID, productID uuid.UUID, batchNo, serialNo string) (*domain.InventoryBalance, error)

	// FindForUpdate acquires a pessimistic row lock (SELECT FOR UPDATE).
	FindForUpdate(ctx context.Context, tenantID, warehouseID, productID, binLocationID uuid.UUID, status domain.InventoryStatus, batchNo, serialNo string) (*domain.InventoryBalance, error)

	// FindAvailableByProduct returns available stock records for a product, ordered by strategy.
	// Uses SKIP LOCKED to avoid blocking concurrent transactions.
	FindAvailableByProduct(ctx context.Context, tenantID, warehouseID, productID uuid.UUID, strategy domain.InventoryStrategy) ([]*domain.InventoryBalance, error)

	// FindAvailableByProductAndWarehouse returns available stock records for a product in a warehouse
	// without requiring a specific strategy (defaults to FIFO).
	FindAvailableByProductAndWarehouse(ctx context.Context, tenantID, warehouseID, productID uuid.UUID) ([]*domain.InventoryBalance, error)

	// Save persists a new stock record.
	Save(ctx context.Context, balance *domain.InventoryBalance) error

	// Update persists changes to a stock record.
	Update(ctx context.Context, balance *domain.InventoryBalance) error

	// UpdateBalance updates a balance by composite key.
	UpdateBalance(ctx context.Context, balance *domain.InventoryBalance) error

	// Upsert menambah stok jika belum ada, atau update qty jika PK sudah ada. (Dibutuhkan untuk Putaway)
	Upsert(ctx context.Context, balance *domain.InventoryBalance) error

	// GetSummary returns the CQRS aggregated balance for a product in a warehouse.
	GetSummary(ctx context.Context, tenantID, warehouseID, productID uuid.UUID) (*projection_domain.StockSummary, error)

	// ListProductBinBalances returns bin-level stock quantities for a product.
	ListProductBinBalances(ctx context.Context, tenantID, warehouseID, productID uuid.UUID) ([]ProductBinBalance, error)
}

type ProductBinBalance struct {
	TenantID            uuid.UUID
	WarehouseID         uuid.UUID
	ProductID           uuid.UUID
	BinLocationID       uuid.UUID
	BinCode             string
	ZoneCode            string
	Aisle               string
	Rack                string
	LevelNo             string
	PositionNo          string
	InventoryStatus     int16
	InventoryStatusName string
	BatchNo             string
	SerialNo            string
	QtyOnHand           float64
	QtyAllocated        float64
	QtyAvailable        float64
}

// MovementRepository defines the persistence contract for the immutable movement ledger.
type MovementRepository interface {
	// Append inserts a new movement record. Never updates or deletes.
	Append(ctx context.Context, movement *domain.InventoryMovement) error

	// AppendBatch inserts multiple movement records atomically.
	AppendBatch(ctx context.Context, movements []*domain.InventoryMovement) error

	// FindByProduct retrieves movement history for a product.
	FindByProduct(ctx context.Context, tenantID, warehouseID, productID uuid.UUID, limit, offset int) ([]*domain.InventoryMovement, int64, error)

	// FindByReference retrieves movements linked to a specific document.
	FindByReference(ctx context.Context, tenantID, warehouseID uuid.UUID, referenceType domain.ReferenceType, referenceID uuid.UUID) ([]*domain.InventoryMovement, error)

	// List retrieves movement ledger rows with filtering, sorting, and pagination.
	List(ctx context.Context, query MovementListQuery) ([]*domain.InventoryMovement, int64, error)
}

type MovementListQuery struct {
	TenantID      uuid.UUID
	WarehouseID   uuid.UUID
	ProductID     *uuid.UUID
	MovementType  *domain.MovementType
	ReferenceType *domain.ReferenceType
	FromDate      *time.Time
	ToDate        *time.Time
	Search        string
	SortBy        string
	SortOrder     string
	Limit         int
	Offset        int
}

// ReservationRepository defines the persistence contract for Reservations.
type ReservationRepository interface {
	Save(ctx context.Context, reservation *domain.InventoryReservation) error

	FindByID(ctx context.Context, id uuid.UUID) (*domain.InventoryReservation, error)

	FindByReference(ctx context.Context, tenantID, warehouseID uuid.UUID, docType domain.SourceDocumentType, docID uuid.UUID) ([]*domain.InventoryReservation, error)

	FindBySourceDocument(ctx context.Context, tenantID, warehouseID, sourceDocumentID uuid.UUID) ([]*domain.InventoryReservation, error)

	ReleaseBySourceDocument(ctx context.Context, tenantID, warehouseID, sourceDocumentID uuid.UUID) error

	Delete(ctx context.Context, id uuid.UUID) error

	FetchExpired(ctx context.Context, limit int) ([]*domain.InventoryReservation, error)
}
