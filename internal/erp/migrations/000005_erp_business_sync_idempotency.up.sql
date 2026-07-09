ALTER TABLE integration.erp_imported_documents
    ADD COLUMN IF NOT EXISTS external_doc_num VARCHAR(120),
    ADD COLUMN IF NOT EXISTS external_line_num INT,
    ADD COLUMN IF NOT EXISTS avolex_entity_type VARCHAR(120),
    ADD COLUMN IF NOT EXISTS avolex_entity_id UUID,
    ADD COLUMN IF NOT EXISTS idempotency_key VARCHAR(255),
    ADD COLUMN IF NOT EXISTS failed_field VARCHAR(120),
    ADD COLUMN IF NOT EXISTS error_code VARCHAR(80);

UPDATE integration.erp_imported_documents
SET external_doc_num = COALESCE(NULLIF(external_doc_num, ''), external_doc_no),
    avolex_entity_type = COALESCE(NULLIF(avolex_entity_type, ''), local_object_type),
    avolex_entity_id = COALESCE(avolex_entity_id, local_object_id)
WHERE external_doc_num IS NULL
   OR avolex_entity_type IS NULL
   OR avolex_entity_id IS NULL;

UPDATE integration.erp_imported_documents
SET idempotency_key = CONCAT_WS(
    '|',
    tenant_id::text,
    adapter_type,
    external_object_type,
    COALESCE(NULLIF(external_doc_entry, ''), '-'),
    COALESCE(NULLIF(external_doc_num, ''), NULLIF(external_doc_no, ''), '-'),
    COALESCE(external_line_num::text, 'HEADER'),
    COALESCE(NULLIF(local_object_type, ''), NULLIF(avolex_entity_type, ''), '-'),
    COALESCE(local_object_id::text, avolex_entity_id::text, '-'),
    direction
)
WHERE idempotency_key IS NULL OR idempotency_key = '';

CREATE UNIQUE INDEX IF NOT EXISTS ux_erp_imported_documents_idempotency_key
ON integration.erp_imported_documents(tenant_id, idempotency_key);

CREATE INDEX IF NOT EXISTS idx_erp_imported_documents_mapping_status
ON integration.erp_imported_documents(tenant_id, adapter_type, external_object_type, status, created_at DESC);
