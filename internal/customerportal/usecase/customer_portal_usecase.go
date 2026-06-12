package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/customerportal/domain"
	"github.com/rifqyar/wms-backend/internal/customerportal/repository"
	omsdomain "github.com/rifqyar/wms-backend/internal/oms/domain"
	wmsdomain "github.com/rifqyar/wms-backend/internal/wms/domain"
)

type CustomerPortalUseCase struct {
	repo repository.Repository
}

func NewCustomerPortalUseCase(repo repository.Repository) *CustomerPortalUseCase {
	return &CustomerPortalUseCase{repo: repo}
}

func (uc *CustomerPortalUseCase) GetDashboard(ctx context.Context, tenantID, customerID uuid.UUID) (*domain.Dashboard, error) {
	return uc.repo.GetDashboard(ctx, tenantID, customerID)
}

func (uc *CustomerPortalUseCase) ListOrders(ctx context.Context, tenantID, customerID uuid.UUID, limit, offset int, status *omsdomain.OrderStatus) ([]domain.OrderSummary, int64, error) {
	return uc.repo.ListOrders(ctx, tenantID, customerID, limit, offset, status)
}

func (uc *CustomerPortalUseCase) GetOrder(ctx context.Context, tenantID, customerID, orderID uuid.UUID) (*domain.OrderDetail, error) {
	return uc.repo.GetOrder(ctx, tenantID, customerID, orderID)
}

func (uc *CustomerPortalUseCase) ListShipments(ctx context.Context, tenantID, customerID uuid.UUID, limit, offset int, status *wmsdomain.WmsShipmentStatus) ([]domain.Shipment, int64, error) {
	return uc.repo.ListShipments(ctx, tenantID, customerID, limit, offset, status)
}

func (uc *CustomerPortalUseCase) GetInventory(ctx context.Context, tenantID, customerID uuid.UUID) (*domain.InventorySummary, error) {
	return uc.repo.GetInventory(ctx, tenantID, customerID)
}

func (uc *CustomerPortalUseCase) ListInventoryBySKU(ctx context.Context, tenantID, customerID uuid.UUID, limit, offset int) ([]domain.InventorySKU, int64, error) {
	return uc.repo.ListInventoryBySKU(ctx, tenantID, customerID, limit, offset)
}

func (uc *CustomerPortalUseCase) ListInvoices(ctx context.Context, tenantID, customerID uuid.UUID, limit, offset int, status string) ([]domain.CustomerInvoice, int64, error) {
	return uc.repo.ListInvoices(ctx, tenantID, customerID, limit, offset, status)
}

func (uc *CustomerPortalUseCase) ListDocuments(ctx context.Context, tenantID, customerID uuid.UUID, limit, offset int, documentType string) ([]domain.CustomerDocument, int64, error) {
	return uc.repo.ListDocuments(ctx, tenantID, customerID, limit, offset, documentType)
}

func (uc *CustomerPortalUseCase) DownloadDocument(ctx context.Context, tenantID, customerID, documentID, userID uuid.UUID) (*domain.CustomerDocumentDownload, error) {
	file, err := uc.repo.GetDocumentDownload(ctx, tenantID, customerID, documentID)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.MarkDocumentDownloaded(ctx, tenantID, documentID, userID); err != nil {
		return nil, err
	}
	return file, nil
}
