package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/supplierportal/domain"
	"github.com/rifqyar/wms-backend/internal/supplierportal/repository"
)

type SupplierPortalUseCase struct {
	repo repository.Repository
}

func NewSupplierPortalUseCase(repo repository.Repository) *SupplierPortalUseCase {
	return &SupplierPortalUseCase{repo: repo}
}

func (uc *SupplierPortalUseCase) GetDashboard(ctx context.Context, tenantID, supplierID uuid.UUID) (*domain.Dashboard, error) {
	return uc.repo.GetDashboard(ctx, tenantID, supplierID)
}

func (uc *SupplierPortalUseCase) ListPurchaseOrders(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int, status string) ([]domain.PurchaseOrder, int64, error) {
	return uc.repo.ListPurchaseOrders(ctx, tenantID, supplierID, limit, offset, status)
}

func (uc *SupplierPortalUseCase) GetPurchaseOrder(ctx context.Context, tenantID, supplierID, poID uuid.UUID) (*domain.PurchaseOrder, error) {
	return uc.repo.GetPurchaseOrder(ctx, tenantID, supplierID, poID)
}

func (uc *SupplierPortalUseCase) ListASNs(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int, status string) ([]domain.ASN, int64, error) {
	return uc.repo.ListASNs(ctx, tenantID, supplierID, limit, offset, status)
}

func (uc *SupplierPortalUseCase) CreateASN(ctx context.Context, tenantID, supplierID, userID uuid.UUID, input domain.CreateASNInput) (*domain.ASN, error) {
	return uc.repo.CreateASN(ctx, tenantID, supplierID, userID, input)
}

func (uc *SupplierPortalUseCase) ListReceiving(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int) ([]domain.Receiving, int64, error) {
	return uc.repo.ListReceiving(ctx, tenantID, supplierID, limit, offset)
}

func (uc *SupplierPortalUseCase) ListReturns(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int, status string) ([]domain.SupplierReturn, int64, error) {
	return uc.repo.ListReturns(ctx, tenantID, supplierID, limit, offset, status)
}

func (uc *SupplierPortalUseCase) GetPerformance(ctx context.Context, tenantID, supplierID uuid.UUID) (*domain.Performance, error) {
	return uc.repo.GetPerformance(ctx, tenantID, supplierID)
}

func (uc *SupplierPortalUseCase) ListDocuments(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int, documentType string) ([]domain.Document, int64, error) {
	return uc.repo.ListDocuments(ctx, tenantID, supplierID, limit, offset, documentType)
}

func (uc *SupplierPortalUseCase) DownloadDocument(ctx context.Context, tenantID, supplierID, documentID, userID uuid.UUID) (*domain.DocumentDownload, error) {
	file, err := uc.repo.GetDocumentDownload(ctx, tenantID, supplierID, documentID)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.MarkDocumentDownloaded(ctx, tenantID, documentID, userID); err != nil {
		return nil, err
	}
	return file, nil
}

func (uc *SupplierPortalUseCase) ListAlerts(ctx context.Context, tenantID, supplierID uuid.UUID, limit, offset int, status string) ([]domain.PortalAlert, int64, error) {
	return uc.repo.ListAlerts(ctx, tenantID, supplierID, limit, offset, status)
}

func (uc *SupplierPortalUseCase) ListNotifications(ctx context.Context, tenantID, userID uuid.UUID, limit, offset int, unreadOnly bool) ([]domain.PortalNotification, int64, error) {
	return uc.repo.ListNotifications(ctx, tenantID, userID, limit, offset, unreadOnly)
}
