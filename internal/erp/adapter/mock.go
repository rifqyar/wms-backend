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
	updated1 := now.Add(-2 * time.Minute)
	updated2 := now.Add(-1 * time.Minute)
	updated3 := now.Add(-45 * time.Second)
	updated4 := now.Add(-30 * time.Second)
	updated5 := now.Add(-15 * time.Second)
	return []PurchaseOrder{
		{
			DocEntry: "900001", DocNo: "PO-MOCK-20260630-001", SupplierCode: "SUP-AVX-001", ExpectedDate: now.AddDate(0, 0, 3),
			Lines:             []DocumentLine{{LineNo: 1, ExternalLineNo: 0, ItemCode: "FG-BOLT-10MM", WarehouseCode: "WH-JKT-01", Quantity: 120, UOM: "PCS"}, {LineNo: 2, ExternalLineNo: 1, ItemCode: "RM-CARTON-L", WarehouseCode: "WH-JKT-01", Quantity: 75, UOM: "BOX"}},
			ExternalUpdatedAt: &updated1, ExternalStatus: "released",
			Raw: map[string]any{"source": "mock", "scenario": "P2P_FULL_PO_RECEIPT", "status": "released", "updated_at": updated1.Format(time.RFC3339)},
		},
		{
			DocEntry: "900002", DocNo: "PO-MOCK-20260630-002", SupplierCode: "SUP-AVX-002", WarehouseCode: "WH-BDG-01", ExpectedDate: now.AddDate(0, 0, 5),
			Lines:             []DocumentLine{{LineNo: 1, ExternalLineNo: 0, ItemCode: "FG-NUT-10MM", WarehouseCode: "WH-BDG-01", Quantity: 240, UOM: "PCS", BatchNumbers: []string{"BATCH-PO-PARTIAL-01"}}},
			ExternalUpdatedAt: &updated2, ExternalStatus: "released",
			Raw: map[string]any{"source": "mock", "scenario": "P2P_PARTIAL_RECEIPT_MULTI_GR_BATCH", "status": "released", "expected_receipts": []float64{100, 140}, "updated_at": updated2.Format(time.RFC3339)},
		},
		{
			DocEntry: "900003", DocNo: "PO-MOCK-20260630-003", SupplierCode: "SUP-AVX-001", WarehouseCode: "WH-JKT-01", ExpectedDate: now.AddDate(0, 0, 7),
			Lines:             []DocumentLine{{LineNo: 1, ExternalLineNo: 0, ItemCode: "FG-BOLT-10MM", WarehouseCode: "WH-JKT-01", Quantity: 3, UOM: "PCS", SerialNumbers: []string{"SER-PO-001", "SER-PO-002", "SER-PO-003"}}},
			ExternalUpdatedAt: &updated3, ExternalStatus: "changed",
			Raw: map[string]any{"source": "mock", "scenario": "P2P_SERIAL_ITEM_PO_CHANGED_BEFORE_RECEIVING", "status": "changed", "previous_quantity": 2, "updated_at": updated3.Format(time.RFC3339)},
		},
		{
			DocEntry: "900004", DocNo: "PO-MOCK-20260630-004", SupplierCode: "SUP-AVX-001", WarehouseCode: "WH-JKT-01", ExpectedDate: now.AddDate(0, 0, 8),
			Lines:             []DocumentLine{{LineNo: 1, ExternalLineNo: 0, ItemCode: "FG-BOLT-10MM", WarehouseCode: "WH-JKT-01", Quantity: 10, UOM: "PCS"}},
			ExternalUpdatedAt: &updated4, ExternalStatus: "cancelled",
			Raw: map[string]any{"source": "mock", "scenario": "P2P_PO_CANCELLED_BEFORE_RECEIVING", "status": "cancelled", "updated_at": updated4.Format(time.RFC3339)},
		},
		{
			DocEntry: "900005", DocNo: "PO-MOCK-20260630-005", SupplierCode: "SUP-MISSING-MAPPING", WarehouseCode: "WH-JKT-01", ExpectedDate: now.AddDate(0, 0, 9),
			Lines:             []DocumentLine{{LineNo: 1, ExternalLineNo: 0, ItemCode: "SKU-MISSING-MAPPING", WarehouseCode: "WH-JKT-01", Quantity: 5, UOM: "PCS"}},
			ExternalUpdatedAt: &updated5, ExternalStatus: "released",
			Raw: map[string]any{"source": "mock", "scenario": "P2P_MAPPING_FAILURE_AND_RETRY", "status": "released", "expected_error": "MAPPING_MISSING", "updated_at": updated5.Format(time.RFC3339)},
		},
	}, nil
}

func (a *MockERP) PullPurchaseOrdersDelta(ctx context.Context, opts PullOptions) (*PullResult[PurchaseOrder], error) {
	rows, err := a.PullPurchaseOrders(ctx)
	if err != nil {
		return nil, err
	}
	rows = filterMockPOByUpdatedAt(rows, opts.Since)
	if opts.BatchSize > 0 && len(rows) > opts.BatchSize {
		rows = rows[:opts.BatchSize]
	}
	return &PullResult[PurchaseOrder]{Documents: rows, HighWaterMark: mockPOHighWater(rows), HasMore: false}, nil
}

func (a *MockERP) PullDeliveryOrders(ctx context.Context) ([]DeliveryOrder, error) {
	now := time.Now().UTC()
	updated1 := now.Add(-2 * time.Minute)
	updated2 := now.Add(-1 * time.Minute)
	updated3 := now.Add(-45 * time.Second)
	updated4 := now.Add(-30 * time.Second)
	updated5 := now.Add(-15 * time.Second)
	return []DeliveryOrder{
		{
			DocEntry: "800001", DocNo: "DO-MOCK-20260630-001", CustomerCode: "CUST-AVX-001", DeliveryDate: now.AddDate(0, 0, 1),
			Lines:             []DocumentLine{{LineNo: 1, ExternalLineNo: 0, ItemCode: "FG-BOLT-10MM", WarehouseCode: "WH-JKT-01", Quantity: 32, UOM: "PCS"}},
			ExternalUpdatedAt: &updated1, ExternalStatus: "released",
			Raw: map[string]any{"source": "mock", "scenario": "O2C_FULL_DELIVERY", "route": "JKT-CBD", "updated_at": updated1.Format(time.RFC3339)},
		},
		{
			DocEntry: "800002", DocNo: "DO-MOCK-20260630-002", CustomerCode: "CUST-AVX-002", DeliveryDate: now.AddDate(0, 0, 2),
			Lines:             []DocumentLine{{LineNo: 1, ExternalLineNo: 0, ItemCode: "RM-CARTON-L", WarehouseCode: "WH-JKT-01", Quantity: 10, UOM: "BOX", BatchNumbers: []string{"BATCH-DO-PARTIAL-01"}}},
			ExternalUpdatedAt: &updated2, ExternalStatus: "released",
			Raw: map[string]any{"source": "mock", "scenario": "O2C_PARTIAL_DELIVERY_MULTIPLE_SHIPMENTS", "route": "JKT-WEST", "expected_shipments": []float64{4, 6}, "updated_at": updated2.Format(time.RFC3339)},
		},
		{
			DocEntry: "800003", DocNo: "DO-MOCK-20260630-003", CustomerCode: "CUST-AVX-001", WarehouseCode: "WH-JKT-01", DeliveryDate: now.AddDate(0, 0, 3),
			Lines:             []DocumentLine{{LineNo: 1, ExternalLineNo: 0, ItemCode: "FG-BOLT-10MM", WarehouseCode: "WH-JKT-01", Quantity: 6, UOM: "PCS", SerialNumbers: []string{"SER-DO-001", "SER-DO-002"}}},
			ExternalUpdatedAt: &updated3, ExternalStatus: "changed",
			Raw: map[string]any{"source": "mock", "scenario": "O2C_DO_CHANGED_BEFORE_ALLOCATION", "status": "changed", "previous_quantity": 4, "updated_at": updated3.Format(time.RFC3339)},
		},
		{
			DocEntry: "800004", DocNo: "DO-MOCK-20260630-004", CustomerCode: "CUST-AVX-001", WarehouseCode: "WH-JKT-01", DeliveryDate: now.AddDate(0, 0, 4),
			Lines:             []DocumentLine{{LineNo: 1, ExternalLineNo: 0, ItemCode: "FG-BOLT-10MM", WarehouseCode: "WH-JKT-01", Quantity: 5, UOM: "PCS"}},
			ExternalUpdatedAt: &updated4, ExternalStatus: "cancelled",
			Raw: map[string]any{"source": "mock", "scenario": "O2C_DO_CANCELLED_BEFORE_PICKING", "status": "cancelled", "updated_at": updated4.Format(time.RFC3339)},
		},
		{
			DocEntry: "800005", DocNo: "DO-MOCK-20260630-005", CustomerCode: "CUST-MISSING-MAPPING", WarehouseCode: "WH-JKT-01", DeliveryDate: now.AddDate(0, 0, 5),
			Lines:             []DocumentLine{{LineNo: 1, ExternalLineNo: 0, ItemCode: "SKU-MISSING-MAPPING", WarehouseCode: "WH-JKT-01", Quantity: 2, UOM: "PCS"}},
			ExternalUpdatedAt: &updated5, ExternalStatus: "released",
			Raw: map[string]any{"source": "mock", "scenario": "O2C_FAILED_DELIVERY_MAPPING_FAILURE", "expected_error": "MAPPING_MISSING", "updated_at": updated5.Format(time.RFC3339)},
		},
	}, nil
}

func (a *MockERP) PullDeliveryOrdersDelta(ctx context.Context, opts PullOptions) (*PullResult[DeliveryOrder], error) {
	rows, err := a.PullDeliveryOrders(ctx)
	if err != nil {
		return nil, err
	}
	rows = filterMockDOByUpdatedAt(rows, opts.Since)
	if opts.BatchSize > 0 && len(rows) > opts.BatchSize {
		rows = rows[:opts.BatchSize]
	}
	return &PullResult[DeliveryOrder]{Documents: rows, HighWaterMark: mockDOHighWater(rows), HasMore: false}, nil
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

func filterMockPOByUpdatedAt(rows []PurchaseOrder, since *time.Time) []PurchaseOrder {
	if since == nil {
		return rows
	}
	out := make([]PurchaseOrder, 0, len(rows))
	for _, row := range rows {
		if row.ExternalUpdatedAt == nil || !row.ExternalUpdatedAt.Before(*since) {
			out = append(out, row)
		}
	}
	return out
}

func filterMockDOByUpdatedAt(rows []DeliveryOrder, since *time.Time) []DeliveryOrder {
	if since == nil {
		return rows
	}
	out := make([]DeliveryOrder, 0, len(rows))
	for _, row := range rows {
		if row.ExternalUpdatedAt == nil || !row.ExternalUpdatedAt.Before(*since) {
			out = append(out, row)
		}
	}
	return out
}

func mockPOHighWater(rows []PurchaseOrder) *time.Time {
	var max *time.Time
	for _, row := range rows {
		if row.ExternalUpdatedAt != nil && (max == nil || row.ExternalUpdatedAt.After(*max)) {
			value := *row.ExternalUpdatedAt
			max = &value
		}
	}
	return max
}

func mockDOHighWater(rows []DeliveryOrder) *time.Time {
	var max *time.Time
	for _, row := range rows {
		if row.ExternalUpdatedAt != nil && (max == nil || row.ExternalUpdatedAt.After(*max)) {
			value := *row.ExternalUpdatedAt
			max = &value
		}
	}
	return max
}
