package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/rifqyar/wms-backend/internal/erp/domain"
)

type MockERP struct {
	cfg ConnectionConfig
}

func NewMockERP(cfg ConnectionConfig) *MockERP {
	return &MockERP{cfg: cfg}
}

func (a *MockERP) TestConnection(ctx context.Context) (*ConnectionResult, error) {
	start := time.Now()
	if strings.Contains(strings.ToLower(a.cfg.BaseURL), "fail") {
		return &ConnectionResult{Status: "FAILED", Message: "mock ERP connection failure requested by base URL", ERPType: domain.ERPTypeMock, Permissions: "mock-denied", LatencyMS: time.Since(start).Milliseconds(), Sandbox: true}, errors.New("mock connection failed")
	}
	return &ConnectionResult{Status: "CONNECTED", Message: "mock ERP sandbox is available", ERPType: domain.ERPTypeMock, Endpoint: "mock://erp", Permissions: "purchase_orders:read delivery_orders:read goods_receipts:write pod:write", LatencyMS: time.Since(start).Milliseconds(), Sandbox: true}, nil
}

func (a *MockERP) PullPurchaseOrders(ctx context.Context) ([]PurchaseOrder, error) {
	now := time.Now().UTC()
	return []PurchaseOrder{
		{
			DocEntry: "900001", DocNo: "PO-MOCK-20260630-001", SupplierCode: "SUP-AVX-001", ExpectedDate: now.AddDate(0, 0, 3),
			Lines: []DocumentLine{{LineNo: 1, ItemCode: "FG-BOLT-10MM", WarehouseCode: "WH-JKT-01", Quantity: 120, UOM: "PCS"}, {LineNo: 2, ItemCode: "RM-CARTON-L", WarehouseCode: "WH-JKT-01", Quantity: 75, UOM: "BOX"}},
			Raw:   map[string]any{"source": "mock", "status": "released"},
		},
		{
			DocEntry: "900002", DocNo: "PO-MOCK-20260630-002", SupplierCode: "SUP-AVX-002", ExpectedDate: now.AddDate(0, 0, 5),
			Lines: []DocumentLine{{LineNo: 1, ItemCode: "FG-NUT-10MM", WarehouseCode: "WH-BDG-01", Quantity: 240, UOM: "PCS"}},
			Raw:   map[string]any{"source": "mock", "status": "released"},
		},
	}, nil
}

func (a *MockERP) PullDeliveryOrders(ctx context.Context) ([]DeliveryOrder, error) {
	now := time.Now().UTC()
	return []DeliveryOrder{
		{
			DocEntry: "800001", DocNo: "DO-MOCK-20260630-001", CustomerCode: "CUST-AVX-001", DeliveryDate: now.AddDate(0, 0, 1),
			Lines: []DocumentLine{{LineNo: 1, ItemCode: "FG-BOLT-10MM", WarehouseCode: "WH-JKT-01", Quantity: 32, UOM: "PCS"}},
			Raw:   map[string]any{"source": "mock", "route": "JKT-CBD"},
		},
		{
			DocEntry: "800002", DocNo: "DO-MOCK-20260630-002", CustomerCode: "CUST-AVX-002", DeliveryDate: now.AddDate(0, 0, 2),
			Lines: []DocumentLine{{LineNo: 1, ItemCode: "RM-CARTON-L", WarehouseCode: "WH-JKT-01", Quantity: 10, UOM: "BOX"}},
			Raw:   map[string]any{"source": "mock", "route": "JKT-WEST"},
		},
	}, nil
}

func (a *MockERP) PushGoodsReceipt(ctx context.Context, receipt GoodsReceipt) (*PushResult, error) {
	return &PushResult{ExternalDocNo: receipt.ExternalDocNo, Accepted: true, Message: "mock goods receipt accepted", ERPReference: "MGR-" + receipt.ReceiptNo, ERPType: domain.ERPTypeMock}, nil
}

func (a *MockERP) PushProofOfDelivery(ctx context.Context, pod ProofOfDelivery) (*PushResult, error) {
	return &PushResult{ExternalDocNo: pod.ExternalDocNo, Accepted: true, Message: "mock proof of delivery accepted", ERPReference: "MPOD-" + pod.PODNo, ERPType: domain.ERPTypeMock}, nil
}

func (a *MockERP) PullMasterData(ctx context.Context) (*MasterData, error) {
	return &MasterData{
		Items:      []map[string]any{{"item_code": "FG-BOLT-10MM", "item_name": "Bolt 10mm"}, {"item_code": "RM-CARTON-L", "item_name": "Large Carton"}},
		Customers:  []map[string]any{{"customer_code": "CUST-AVX-001", "customer_name": "Avolex Demo Customer"}},
		Suppliers:  []map[string]any{{"supplier_code": "SUP-AVX-001", "supplier_name": "Avolex Demo Supplier"}},
		Warehouses: []map[string]any{{"warehouse_code": "WH-JKT-01", "warehouse_name": "Jakarta Main Warehouse"}},
	}, nil
}

func (a *MockERP) MapExternalDocument(ctx context.Context, objectType string, payload json.RawMessage) (*MappedDocument, error) {
	if !json.Valid(payload) {
		return nil, errors.New("invalid JSON payload")
	}
	return &MappedDocument{ObjectType: objectType, Payload: payload}, nil
}
