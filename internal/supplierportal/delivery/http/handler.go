package http

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/shared"
	"github.com/rifqyar/wms-backend/internal/supplierportal/domain"
	"github.com/rifqyar/wms-backend/internal/supplierportal/usecase"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type Handler struct {
	uc *usecase.SupplierPortalUseCase
}

func NewHandler(uc *usecase.SupplierPortalUseCase) *Handler {
	return &Handler{uc: uc}
}

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	supplier := rg.Group("/supplier")
	supplier.Use(jwtMw, middleware.TenantScope(), middleware.RequireSupplierPortal())
	{
		supplier.GET("/dashboard", middleware.RequirePermission(rbac.PermissionSupplierDashboardView), h.GetDashboard)
		supplier.GET("/purchase-orders", middleware.RequirePermission(rbac.PermissionSupplierPurchaseOrderView), h.ListPurchaseOrders)
		supplier.GET("/purchase-orders/:id", middleware.RequirePermission(rbac.PermissionSupplierPurchaseOrderView), h.GetPurchaseOrder)
		supplier.GET("/asn", middleware.RequirePermission(rbac.PermissionSupplierASNView), h.ListASNs)
		supplier.POST("/asn", middleware.RequirePermission(rbac.PermissionSupplierASNCreate), h.CreateASN)
		supplier.GET("/receiving", middleware.RequirePermission(rbac.PermissionSupplierReceivingView), h.ListReceiving)
		supplier.GET("/returns", middleware.RequirePermission(rbac.PermissionSupplierReturnView), h.ListReturns)
		supplier.GET("/performance", middleware.RequirePermission(rbac.PermissionSupplierPerformanceView), h.GetPerformance)
		supplier.GET("/documents", middleware.RequirePermission(rbac.PermissionSupplierDocumentDownload), h.ListDocuments)
		supplier.GET("/documents/:id/download", middleware.RequirePermission(rbac.PermissionSupplierDocumentDownload), h.DownloadDocument)
		supplier.GET("/alerts", middleware.RequirePermission(rbac.PermissionSupplierAlertView), h.ListAlerts)
		supplier.GET("/notifications", middleware.RequirePermission(rbac.PermissionSupplierPortalAccess), h.ListNotifications)
	}
}

func (h *Handler) GetDashboard(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	data, err := h.uc.GetDashboard(ctx, uuid.UUID(shared.MustTenantID(ctx)), middleware.SupplierIDFromPrincipal(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "supplier dashboard retrieved", data)
}

func (h *Handler) ListPurchaseOrders(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	rows, total, err := h.uc.ListPurchaseOrders(ctx, uuid.UUID(shared.MustTenantID(ctx)), middleware.SupplierIDFromPrincipal(c), page.Limit, page.Offset(), c.Query("status"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "supplier purchase orders retrieved", rows, pagination.NewMeta(page, total))
}

func (h *Handler) GetPurchaseOrder(c *gin.Context) {
	poID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid purchase order id"))
		return
	}
	ctx := shared.ContextFromGin(c)
	data, err := h.uc.GetPurchaseOrder(ctx, uuid.UUID(shared.MustTenantID(ctx)), middleware.SupplierIDFromPrincipal(c), poID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "supplier purchase order retrieved", data)
}

func (h *Handler) ListASNs(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	rows, total, err := h.uc.ListASNs(ctx, uuid.UUID(shared.MustTenantID(ctx)), middleware.SupplierIDFromPrincipal(c), page.Limit, page.Offset(), c.Query("status"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "supplier ASNs retrieved", rows, pagination.NewMeta(page, total))
}

func (h *Handler) CreateASN(c *gin.Context) {
	var req domain.CreateASNInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid ASN payload").WithCause(err))
		return
	}
	ctx := shared.ContextFromGin(c)
	data, err := h.uc.CreateASN(ctx, uuid.UUID(shared.MustTenantID(ctx)), middleware.SupplierIDFromPrincipal(c), uuid.UUID(shared.UserIDFrom(ctx)), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "supplier ASN submitted", data)
}

func (h *Handler) ListReceiving(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	rows, total, err := h.uc.ListReceiving(ctx, uuid.UUID(shared.MustTenantID(ctx)), middleware.SupplierIDFromPrincipal(c), page.Limit, page.Offset())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "supplier receiving retrieved", rows, pagination.NewMeta(page, total))
}

func (h *Handler) ListReturns(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	rows, total, err := h.uc.ListReturns(ctx, uuid.UUID(shared.MustTenantID(ctx)), middleware.SupplierIDFromPrincipal(c), page.Limit, page.Offset(), c.Query("status"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "supplier returns retrieved", rows, pagination.NewMeta(page, total))
}

func (h *Handler) GetPerformance(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	data, err := h.uc.GetPerformance(ctx, uuid.UUID(shared.MustTenantID(ctx)), middleware.SupplierIDFromPrincipal(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "supplier performance retrieved", data)
}

func (h *Handler) ListDocuments(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	rows, total, err := h.uc.ListDocuments(ctx, uuid.UUID(shared.MustTenantID(ctx)), middleware.SupplierIDFromPrincipal(c), page.Limit, page.Offset(), c.Query("document_type"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "supplier documents retrieved", rows, pagination.NewMeta(page, total))
}

func (h *Handler) DownloadDocument(c *gin.Context) {
	documentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid document id"))
		return
	}
	ctx := shared.ContextFromGin(c)
	file, err := h.uc.DownloadDocument(ctx, uuid.UUID(shared.MustTenantID(ctx)), middleware.SupplierIDFromPrincipal(c), documentID, uuid.UUID(shared.UserIDFrom(ctx)))
	if err != nil {
		response.Error(c, err)
		return
	}
	c.Header("Content-Type", file.MimeType)
	c.FileAttachment(file.FilePath, file.FileName)
}

func (h *Handler) ListAlerts(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	rows, total, err := h.uc.ListAlerts(ctx, uuid.UUID(shared.MustTenantID(ctx)), middleware.SupplierIDFromPrincipal(c), page.Limit, page.Offset(), c.Query("status"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "supplier alerts retrieved", rows, pagination.NewMeta(page, total))
}

func (h *Handler) ListNotifications(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	rows, total, err := h.uc.ListNotifications(ctx, uuid.UUID(shared.MustTenantID(ctx)), uuid.UUID(shared.UserIDFrom(ctx)), page.Limit, page.Offset(), c.Query("unread") == "true")
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "supplier portal notifications retrieved", rows, pagination.NewMeta(page, total))
}
