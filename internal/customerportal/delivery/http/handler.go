package http

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	cpdomain "github.com/rifqyar/wms-backend/internal/customerportal/domain"
	"github.com/rifqyar/wms-backend/internal/customerportal/usecase"
	omsdomain "github.com/rifqyar/wms-backend/internal/oms/domain"
	"github.com/rifqyar/wms-backend/internal/shared"
	wmsdomain "github.com/rifqyar/wms-backend/internal/wms/domain"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type Handler struct {
	uc *usecase.CustomerPortalUseCase
}

func NewHandler(uc *usecase.CustomerPortalUseCase) *Handler {
	return &Handler{uc: uc}
}

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	customer := rg.Group("/customer")
	customer.Use(jwtMw, middleware.TenantScope(), middleware.RequireCustomerPortal())
	{
		customer.GET("/dashboard",
			middleware.RequirePermission(rbac.PermissionCustomerDashboardView),
			h.GetDashboard,
		)
		customer.GET("/orders",
			middleware.RequirePermission(rbac.PermissionCustomerOrderView),
			h.ListOrders,
		)
		customer.GET("/orders/:id",
			middleware.RequirePermission(rbac.PermissionCustomerOrderView),
			h.GetOrder,
		)
		customer.GET("/shipments",
			middleware.RequirePermission(rbac.PermissionCustomerShipmentView),
			h.ListShipments,
		)
		customer.GET("/inventory",
			middleware.RequirePermission(rbac.PermissionCustomerInventoryView),
			h.GetInventory,
		)
		customer.GET("/inventory/skus",
			middleware.RequirePermission(rbac.PermissionCustomerInventoryView),
			h.ListInventoryBySKU,
		)
		customer.GET("/invoices",
			middleware.RequirePermission(rbac.PermissionCustomerInvoiceView),
			h.ListInvoices,
		)
		customer.GET("/documents",
			middleware.RequirePermission(rbac.PermissionCustomerDocumentDownload),
			h.ListDocuments,
		)
		customer.GET("/documents/:id/download",
			middleware.RequirePermission(rbac.PermissionCustomerDocumentDownload),
			h.DownloadDocument,
		)
		customer.GET("/rma",
			middleware.RequirePermission(rbac.PermissionCustomerRMAView),
			h.ListRMAs,
		)
		customer.GET("/rma/:id",
			middleware.RequirePermission(rbac.PermissionCustomerRMAView),
			h.GetRMA,
		)
		customer.POST("/rma",
			middleware.RequirePermission(rbac.PermissionCustomerRMACreate),
			h.CreateRMA,
		)
		customer.GET("/alerts",
			middleware.RequirePermission(rbac.PermissionCustomerAlertView),
			h.ListAlerts,
		)
		customer.GET("/notifications",
			middleware.RequirePermission(rbac.PermissionCustomerPortalAccess),
			h.ListNotifications,
		)
	}
}

func (h *Handler) GetDashboard(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	customerID := middleware.CustomerIDFromPrincipal(c)

	data, err := h.uc.GetDashboard(ctx, tenantID, customerID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "customer dashboard retrieved", data)
}

func (h *Handler) ListOrders(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	customerID := middleware.CustomerIDFromPrincipal(c)
	page := pagination.FromGin(c)

	status, err := parseOrderStatus(c.Query("status"))
	if err != nil {
		response.Error(c, err)
		return
	}

	rows, total, err := h.uc.ListOrders(ctx, tenantID, customerID, page.Limit, page.Offset(), status)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "customer orders retrieved", rows, pagination.NewMeta(page, total))
}

func (h *Handler) GetOrder(c *gin.Context) {
	orderID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid order id"))
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	customerID := middleware.CustomerIDFromPrincipal(c)

	order, err := h.uc.GetOrder(ctx, tenantID, customerID, orderID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "customer order retrieved", order)
}

func (h *Handler) ListShipments(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	customerID := middleware.CustomerIDFromPrincipal(c)
	page := pagination.FromGin(c)

	status, err := parseShipmentStatus(c.Query("status"))
	if err != nil {
		response.Error(c, err)
		return
	}

	rows, total, err := h.uc.ListShipments(ctx, tenantID, customerID, page.Limit, page.Offset(), status)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "customer shipments retrieved", rows, pagination.NewMeta(page, total))
}

func (h *Handler) GetInventory(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	customerID := middleware.CustomerIDFromPrincipal(c)

	data, err := h.uc.GetInventory(ctx, tenantID, customerID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "customer inventory retrieved", data)
}

func (h *Handler) ListInventoryBySKU(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	customerID := middleware.CustomerIDFromPrincipal(c)
	page := pagination.FromGin(c)

	rows, total, err := h.uc.ListInventoryBySKU(ctx, tenantID, customerID, page.Limit, page.Offset())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "customer inventory by sku retrieved", rows, pagination.NewMeta(page, total))
}

func (h *Handler) ListInvoices(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	customerID := middleware.CustomerIDFromPrincipal(c)
	page := pagination.FromGin(c)

	rows, total, err := h.uc.ListInvoices(ctx, tenantID, customerID, page.Limit, page.Offset(), c.Query("status"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "customer invoices retrieved", rows, pagination.NewMeta(page, total))
}

func (h *Handler) ListDocuments(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	customerID := middleware.CustomerIDFromPrincipal(c)
	page := pagination.FromGin(c)

	rows, total, err := h.uc.ListDocuments(ctx, tenantID, customerID, page.Limit, page.Offset(), c.Query("document_type"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "customer documents retrieved", rows, pagination.NewMeta(page, total))
}

func (h *Handler) DownloadDocument(c *gin.Context) {
	documentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid document id"))
		return
	}

	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	customerID := middleware.CustomerIDFromPrincipal(c)
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	file, err := h.uc.DownloadDocument(ctx, tenantID, customerID, documentID, userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	c.Header("Content-Type", file.MimeType)
	c.FileAttachment(file.FilePath, file.FileName)
}

func (h *Handler) ListRMAs(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	customerID := middleware.CustomerIDFromPrincipal(c)
	page := pagination.FromGin(c)

	rows, total, err := h.uc.ListRMAs(ctx, tenantID, customerID, page.Limit, page.Offset(), c.Query("status"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "customer RMAs retrieved", rows, pagination.NewMeta(page, total))
}

func (h *Handler) GetRMA(c *gin.Context) {
	rmaID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid RMA id"))
		return
	}
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	customerID := middleware.CustomerIDFromPrincipal(c)

	data, err := h.uc.GetRMA(ctx, tenantID, customerID, rmaID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "customer RMA retrieved", data)
}

func (h *Handler) CreateRMA(c *gin.Context) {
	var req cpdomain.CreateRMAInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid RMA payload").WithCause(err))
		return
	}
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	customerID := middleware.CustomerIDFromPrincipal(c)
	userID := uuid.UUID(shared.UserIDFrom(ctx))

	data, err := h.uc.CreateRMA(ctx, tenantID, customerID, userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "customer RMA created", data)
}

func (h *Handler) ListAlerts(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	customerID := middleware.CustomerIDFromPrincipal(c)
	page := pagination.FromGin(c)

	rows, total, err := h.uc.ListAlerts(ctx, tenantID, customerID, page.Limit, page.Offset(), c.Query("status"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "customer alerts retrieved", rows, pagination.NewMeta(page, total))
}

func (h *Handler) ListNotifications(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	tenantID := uuid.UUID(shared.MustTenantID(ctx))
	userID := uuid.UUID(shared.UserIDFrom(ctx))
	page := pagination.FromGin(c)

	rows, total, err := h.uc.ListNotifications(ctx, tenantID, userID, page.Limit, page.Offset(), c.Query("unread") == "true")
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "customer portal notifications retrieved", rows, pagination.NewMeta(page, total))
}

func parseOrderStatus(raw string) (*omsdomain.OrderStatus, error) {
	if raw == "" {
		return nil, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return nil, apperr.ErrBadRequest("invalid order status")
	}
	status := omsdomain.OrderStatus(n)
	return &status, nil
}

func parseShipmentStatus(raw string) (*wmsdomain.WmsShipmentStatus, error) {
	if raw == "" {
		return nil, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return nil, apperr.ErrBadRequest("invalid shipment status")
	}
	status := wmsdomain.WmsShipmentStatus(n)
	return &status, nil
}
