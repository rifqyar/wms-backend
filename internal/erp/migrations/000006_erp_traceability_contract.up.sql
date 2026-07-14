ALTER TABLE integration.erp_imported_documents
    ADD COLUMN IF NOT EXISTS warehouse_id UUID,
    ADD COLUMN IF NOT EXISTS source_document_no VARCHAR(120),
    ADD COLUMN IF NOT EXISTS target_document_no VARCHAR(120),
    ADD COLUMN IF NOT EXISTS correlation_id VARCHAR(120);

UPDATE integration.erp_imported_documents
SET source_document_no = COALESCE(NULLIF(source_document_no, ''), NULLIF(external_doc_num, ''), external_doc_no),
    target_document_no = COALESCE(NULLIF(target_document_no, ''), NULLIF(payload->>'target_document_no', ''), NULLIF(payload->>'inbound_no', ''), NULLIF(payload->>'outbound_no', ''), NULLIF(payload->>'receipt_no', ''), NULLIF(payload->>'pod_no', '')),
    correlation_id = COALESCE(NULLIF(correlation_id, ''), idempotency_key)
WHERE source_document_no IS NULL
   OR target_document_no IS NULL
   OR correlation_id IS NULL;

ALTER TABLE integration.erp_sync_logs
    ADD COLUMN IF NOT EXISTS warehouse_id UUID,
    ADD COLUMN IF NOT EXISTS external_doc_no VARCHAR(120),
    ADD COLUMN IF NOT EXISTS local_doc_no VARCHAR(120),
    ADD COLUMN IF NOT EXISTS correlation_id VARCHAR(120),
    ADD COLUMN IF NOT EXISTS idempotency_key VARCHAR(255);

ALTER TABLE integration.erp_payload_logs
    ADD COLUMN IF NOT EXISTS warehouse_id UUID,
    ADD COLUMN IF NOT EXISTS object_type VARCHAR(80),
    ADD COLUMN IF NOT EXISTS external_doc_no VARCHAR(120),
    ADD COLUMN IF NOT EXISTS local_doc_no VARCHAR(120),
    ADD COLUMN IF NOT EXISTS correlation_id VARCHAR(120),
    ADD COLUMN IF NOT EXISTS idempotency_key VARCHAR(255);

ALTER TABLE integration.erp_error_logs
    ADD COLUMN IF NOT EXISTS warehouse_id UUID,
    ADD COLUMN IF NOT EXISTS object_type VARCHAR(80),
    ADD COLUMN IF NOT EXISTS direction VARCHAR(30),
    ADD COLUMN IF NOT EXISTS external_doc_no VARCHAR(120),
    ADD COLUMN IF NOT EXISTS local_doc_no VARCHAR(120),
    ADD COLUMN IF NOT EXISTS correlation_id VARCHAR(120);

CREATE INDEX IF NOT EXISTS idx_erp_imported_documents_trace
ON integration.erp_imported_documents(tenant_id, warehouse_id, external_object_type, source_document_no, target_document_no);

CREATE INDEX IF NOT EXISTS idx_erp_sync_logs_trace
ON integration.erp_sync_logs(tenant_id, warehouse_id, object_type, external_doc_no, local_doc_no, started_at DESC);

CREATE INDEX IF NOT EXISTS idx_erp_payload_logs_trace
ON integration.erp_payload_logs(tenant_id, warehouse_id, object_type, external_doc_no, local_doc_no, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_erp_error_logs_trace
ON integration.erp_error_logs(tenant_id, warehouse_id, object_type, external_doc_no, local_doc_no, created_at DESC);
