package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/rifqyar/wms-backend/internal/document/domain"
	"github.com/rifqyar/wms-backend/internal/document/usecase"
	"github.com/rifqyar/wms-backend/internal/shared"
	apperr "github.com/rifqyar/wms-backend/pkg/errors"
	"github.com/rifqyar/wms-backend/pkg/middleware"
	"github.com/rifqyar/wms-backend/pkg/pagination"
	"github.com/rifqyar/wms-backend/pkg/rbac"
	"github.com/rifqyar/wms-backend/pkg/response"
)

type Handler struct {
	documentService *usecase.DocumentService
}

func NewHandler(documentService *usecase.DocumentService) *Handler {
	return &Handler{documentService: documentService}
}

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, jwtMw gin.HandlerFunc) {
	group := rg.Group("/documents")
	group.Use(jwtMw, middleware.TenantScope(), middleware.WarehouseScope(""))
	{
		group.POST("/delivery-orders/:id/generate",
			middleware.RequirePermission(rbac.PermissionDocumentGenerate),
			h.GenerateDeliveryOrder,
		)
		group.POST("/purchase-notes/:id/generate",
			middleware.RequirePermission(rbac.PermissionDocumentGenerate),
			h.GeneratePurchaseNote,
		)
		group.POST("/invoices/:id/generate",
			middleware.RequirePermission(rbac.PermissionDocumentGenerate),
			h.GenerateInvoice,
		)
		group.POST("/packing-lists/:id/generate",
			middleware.RequirePermission(rbac.PermissionDocumentGenerate),
			h.GeneratePackingList,
		)
		group.GET("/:id/download",
			middleware.RequirePermission(rbac.PermissionDocumentDownload),
			h.Download,
		)
		group.GET("",
			middleware.RequirePermission(rbac.PermissionDocumentDownload),
			h.List,
		)
	}
}

func (h *Handler) GenerateDeliveryOrder(c *gin.Context) {
	h.generate(c, domain.TypeDeliveryOrder, "SHIPMENT")
}

func (h *Handler) GeneratePurchaseNote(c *gin.Context) {
	h.generate(c, domain.TypePurchaseNote, "PURCHASE_ORDER")
}

func (h *Handler) GenerateInvoice(c *gin.Context) {
	h.generate(c, domain.TypeSalesInvoice, "AR_INVOICE")
}

func (h *Handler) GeneratePackingList(c *gin.Context) {
	h.generate(c, domain.TypePackingList, "PACKING")
}

func (h *Handler) List(c *gin.Context) {
	ctx := shared.ContextFromGin(c)
	page := pagination.FromGin(c)
	query := domain.DocumentListQuery{
		TenantID:      uuid.UUID(shared.MustTenantID(ctx)),
		DocumentType:  c.Query("document_type"),
		Status:        c.Query("status"),
		ReferenceType: c.Query("reference_type"),
	}
	if wid := uuid.UUID(shared.WarehouseIDFrom(ctx)); wid != uuid.Nil {
		query.WarehouseID = &wid
	}

	rows, total, err := h.documentService.List(ctx, query, page)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "documents retrieved", rows, pagination.NewMeta(page, total))
}

func (h *Handler) Download(c *gin.Context) {
	documentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid document id"))
		return
	}
	ctx := shared.ContextFromGin(c)
	file, err := h.documentService.Download(ctx, uuid.UUID(shared.MustTenantID(ctx)), documentID, uuid.UUID(shared.UserIDFrom(ctx)))
	if err != nil {
		response.Error(c, err)
		return
	}
	c.Header("Content-Type", file.MimeType)
	c.FileAttachment(file.FilePath, file.FileName)
}

func (h *Handler) generate(c *gin.Context, documentType, referenceType string) {
	referenceID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, apperr.ErrBadRequest("invalid reference id"))
		return
	}
	ctx := shared.ContextFromGin(c)
	var warehouseID *uuid.UUID
	if wid := uuid.UUID(shared.WarehouseIDFrom(ctx)); wid != uuid.Nil {
		warehouseID = &wid
	}
	result, err := h.documentService.Generate(ctx, domain.GenerateDocumentRequest{
		TenantID:      uuid.UUID(shared.MustTenantID(ctx)),
		WarehouseID:   warehouseID,
		ReferenceID:   referenceID,
		ReferenceType: referenceType,
		DocumentType:  documentType,
		GeneratedBy:   uuid.UUID(shared.UserIDFrom(ctx)),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	c.JSON(http.StatusAccepted, response.Envelope{
		Success: true,
		Message: "document generation queued",
		Data:    result,
	})
}
