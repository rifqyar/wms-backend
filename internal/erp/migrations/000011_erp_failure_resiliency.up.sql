CREATE INDEX IF NOT EXISTS idx_erp_imported_documents_unknown_result
ON integration.erp_imported_documents(tenant_id, adapter_type, external_object_type, updated_at DESC)
WHERE status = 'UNKNOWN_RESULT';

CREATE INDEX IF NOT EXISTS idx_erp_error_logs_unknown_result
ON integration.erp_error_logs(tenant_id, erp_type, created_at DESC)
WHERE error_type = 'ERP_UNKNOWN_RESULT';
