package main

import (
	"fmt"

	"github.com/rifqyar/wms-backend/internal/infrastructure/security"
)

func SeedERPUATData(data *seededData) error {
	if data == nil || data.Tenants["FROZEN"] == nil {
		return nil
	}
	db := dbManager.Core()
	tenantID := data.Tenants["FROZEN"].ID

	secret, err := security.EncryptSecret("mock-erp-uat-secret")
	if err != nil {
		return fmt.Errorf("encrypt mock ERP UAT secret: %w", err)
	}

	if err := db.Exec(`
INSERT INTO integration.erp_feature_flags (
	tenant_id,
	enabled,
	erp_type,
	sync_mode,
	enabled_at,
	created_at,
	updated_at
) VALUES (?, TRUE, 'MOCK_ERP', 'manual', NOW(), NOW(), NOW())
ON CONFLICT (tenant_id) DO UPDATE SET
	enabled = TRUE,
	erp_type = 'MOCK_ERP',
	sync_mode = 'manual',
	updated_at = NOW()
`, tenantID).Error; err != nil {
		return fmt.Errorf("seed ERP feature flag: %w", err)
	}

	if err := db.Exec(`
INSERT INTO integration.erp_connections (
	tenant_id,
	erp_type,
	connection_name,
	base_url,
	company_database,
	username,
	password_secret,
	authentication_mode,
	ssl_enabled,
	timeout_seconds,
	retry_policy,
	mock_mode,
	endpoint_mapping,
	field_mapping,
	payload_template,
	object_mapping,
	last_test_result,
	enabled,
	connection_status,
	created_at,
	updated_at
) VALUES (
	?,
	'MOCK_ERP',
	'Mock ERP UAT',
	'mock://erp-uat',
	'MOCK_UAT',
	'mock_uat',
	?,
	'none',
	TRUE,
	30,
	'{"max_retries":3,"backoff":"exponential","retry_after_seconds":60}'::jsonb,
	TRUE,
	'{}'::jsonb,
	'{}'::jsonb,
	'{"goods_receipts":{"external_doc_no":"{external_doc_no}","receipt_no":"{receipt_no}","lines":"{lines}"},"proof_of_delivery":{"external_doc_no":"{external_doc_no}","pod_no":"{pod_no}","status":"{status}"}}'::jsonb,
	'{}'::jsonb,
	'{"status":"CONNECTED","sandbox":true}'::jsonb,
	TRUE,
	'CONNECTED',
	NOW(),
	NOW()
)
ON CONFLICT (tenant_id, erp_type) DO UPDATE SET
	connection_name = EXCLUDED.connection_name,
	base_url = EXCLUDED.base_url,
	password_secret = EXCLUDED.password_secret,
	mock_mode = TRUE,
	enabled = TRUE,
	connection_status = 'CONNECTED',
	updated_at = NOW()
`, tenantID, secret).Error; err != nil {
		return fmt.Errorf("seed ERP connection: %w", err)
	}

	for _, row := range []struct {
		objectType string
		local      string
		erp        string
	}{
		{"Customer", "customer", "BusinessPartners"},
		{"Supplier", "supplier", "BusinessPartners"},
		{"Item", "item", "Items"},
		{"Warehouse", "warehouse", "Warehouses"},
		{"UOM", "uom", "UnitOfMeasurements"},
		{"Purchase Order", "purchase_order", "PurchaseOrders"},
		{"Delivery Order", "delivery_order", "DeliveryNotes"},
		{"Goods Receipt", "goods_receipt", "PurchaseDeliveryNotes"},
		{"Proof Of Delivery", "proof_of_delivery", "DeliveryNotes"},
	} {
		if err := db.Exec(`
INSERT INTO integration.erp_object_mapping (
	tenant_id,
	erp_type,
	object_type,
	local_object_type,
	erp_object_type,
	field_mapping,
	transform_rules,
	enabled,
	created_at,
	updated_at
) VALUES (?, 'MOCK_ERP', ?, ?, ?, '{}'::jsonb, '{}'::jsonb, TRUE, NOW(), NOW())
ON CONFLICT (tenant_id, erp_type, object_type) DO UPDATE SET
	local_object_type = EXCLUDED.local_object_type,
	erp_object_type = EXCLUDED.erp_object_type,
	enabled = TRUE,
	updated_at = NOW()
`, tenantID, row.objectType, row.local, row.erp).Error; err != nil {
			return fmt.Errorf("seed ERP object mapping %s: %w", row.objectType, err)
		}
	}

	for _, objectType := range []string{"purchase_order", "delivery_order", "goods_receipt", "proof_of_delivery"} {
		if err := db.Exec(`
INSERT INTO integration.erp_sync_settings (
	tenant_id,
	adapter_type,
	object_type,
	sync_batch_size,
	sync_overlap_minutes,
	sync_timeout_seconds,
	sync_max_pages,
	sync_object_enabled,
	cancellation_sync_policy,
	manual_full_resync_allowed,
	created_at,
	updated_at
) VALUES (?, 'MOCK_ERP', ?, 100, 10, 60, 10, TRUE, 'MARK_CANCELLED', TRUE, NOW(), NOW())
ON CONFLICT (tenant_id, COALESCE(warehouse_id, '00000000-0000-0000-0000-000000000000'::uuid), adapter_type, object_type)
DO UPDATE SET
	sync_batch_size = EXCLUDED.sync_batch_size,
	sync_overlap_minutes = EXCLUDED.sync_overlap_minutes,
	sync_timeout_seconds = EXCLUDED.sync_timeout_seconds,
	sync_max_pages = EXCLUDED.sync_max_pages,
	sync_object_enabled = TRUE,
	cancellation_sync_policy = EXCLUDED.cancellation_sync_policy,
	manual_full_resync_allowed = TRUE,
	updated_at = NOW()
`, tenantID, objectType).Error; err != nil {
			return fmt.Errorf("seed ERP sync setting %s: %w", objectType, err)
		}
	}

	return nil
}
