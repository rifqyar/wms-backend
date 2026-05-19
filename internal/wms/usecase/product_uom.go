package usecase

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	master_domain "github.com/rifqyar/wms-backend/internal/master/domain"
)

type ProductLookup interface {
	FindProductByID(ctx context.Context, tenantID, productID uuid.UUID) (*master_domain.Product, error)
}

func resolveProductUOM(ctx context.Context, lookup ProductLookup, log *zap.Logger, tenantID, productID uuid.UUID) string {
	const fallbackUOM = "PCS"
	if lookup == nil {
		return fallbackUOM
	}
	product, err := lookup.FindProductByID(ctx, tenantID, productID)
	if err != nil {
		if log != nil {
			log.Warn("failed to resolve product UOM", zap.Error(err), zap.String("product_id", productID.String()))
		}
		return fallbackUOM
	}
	if strings.TrimSpace(product.UOM) == "" {
		return fallbackUOM
	}
	return product.UOM
}
