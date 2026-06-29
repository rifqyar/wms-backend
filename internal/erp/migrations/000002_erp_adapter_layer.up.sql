-- ERP Adapter Layer compatibility migration for databases that already applied
-- the Phase 1 foundation before multi-adapter support existed.

ALTER TABLE integration.erp_types
    ADD COLUMN IF NOT EXISTS erp_code VARCHAR(50),
    ADD COLUMN IF NOT EXISTS erp_name VARCHAR(120),
    ADD COLUMN IF NOT EXISTS adapter_key VARCHAR(80),
    ADD COLUMN IF NOT EXISTS auth_modes JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'integration' AND table_name = 'erp_types' AND column_name = 'type_code'
    ) THEN
        EXECUTE 'UPDATE integration.erp_types SET erp_code = COALESCE(erp_code, type_code) WHERE erp_code IS NULL';
    END IF;

    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'integration' AND table_name = 'erp_types' AND column_name = 'type_name'
    ) THEN
        EXECUTE 'UPDATE integration.erp_types SET erp_name = COALESCE(erp_name, type_name) WHERE erp_name IS NULL';
    END IF;
END $$;

UPDATE integration.erp_types
SET adapter_key = COALESCE(adapter_key, LOWER(erp_code)),
    auth_modes = COALESCE(auth_modes, '[]'::jsonb),
    erp_name = COALESCE(erp_name, erp_code)
WHERE erp_code IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS ux_erp_types_erp_code
ON integration.erp_types(erp_code)
WHERE erp_code IS NOT NULL;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'integration' AND table_name = 'erp_types' AND column_name = 'type_code'
    ) THEN
        WITH rows(type_code, type_name, erp_code, erp_name, adapter_key, auth_modes) AS (
            VALUES
                ('SAP_B1', 'SAP Business One', 'SAP_B1', 'SAP Business One', 'sap_b1_service_layer', '["service_layer"]'::jsonb),
                ('GENERIC_REST', 'Generic REST ERP', 'GENERIC_REST', 'Generic REST ERP', 'generic_rest', '["api_key","bearer","basic","none"]'::jsonb),
                ('MOCK_ERP', 'Mock ERP', 'MOCK_ERP', 'Mock ERP', 'mock_erp', '["none"]'::jsonb)
        )
        UPDATE integration.erp_types t
        SET type_name = rows.type_name,
            erp_code = rows.erp_code,
            erp_name = rows.erp_name,
            adapter_key = rows.adapter_key,
            auth_modes = rows.auth_modes,
            is_active = TRUE
        FROM rows
        WHERE t.type_code = rows.type_code;

        WITH rows(type_code, type_name, erp_code, erp_name, adapter_key, auth_modes) AS (
            VALUES
                ('SAP_B1', 'SAP Business One', 'SAP_B1', 'SAP Business One', 'sap_b1_service_layer', '["service_layer"]'::jsonb),
                ('GENERIC_REST', 'Generic REST ERP', 'GENERIC_REST', 'Generic REST ERP', 'generic_rest', '["api_key","bearer","basic","none"]'::jsonb),
                ('MOCK_ERP', 'Mock ERP', 'MOCK_ERP', 'Mock ERP', 'mock_erp', '["none"]'::jsonb)
        )
        INSERT INTO integration.erp_types (type_code, type_name, erp_code, erp_name, adapter_key, auth_modes, is_active)
        SELECT rows.type_code, rows.type_name, rows.erp_code, rows.erp_name, rows.adapter_key, rows.auth_modes, TRUE
        FROM rows
        WHERE NOT EXISTS (
            SELECT 1 FROM integration.erp_types t WHERE t.type_code = rows.type_code
        );
    ELSE
        WITH rows(erp_code, erp_name, adapter_key, auth_modes) AS (
            VALUES
                ('SAP_B1', 'SAP Business One', 'sap_b1_service_layer', '["service_layer"]'::jsonb),
                ('GENERIC_REST', 'Generic REST ERP', 'generic_rest', '["api_key","bearer","basic","none"]'::jsonb),
                ('MOCK_ERP', 'Mock ERP', 'mock_erp', '["none"]'::jsonb)
        )
        UPDATE integration.erp_types t
        SET erp_name = rows.erp_name,
            adapter_key = rows.adapter_key,
            auth_modes = rows.auth_modes,
            is_active = TRUE
        FROM rows
        WHERE t.erp_code = rows.erp_code;

        WITH rows(erp_code, erp_name, adapter_key, auth_modes) AS (
            VALUES
                ('SAP_B1', 'SAP Business One', 'sap_b1_service_layer', '["service_layer"]'::jsonb),
                ('GENERIC_REST', 'Generic REST ERP', 'generic_rest', '["api_key","bearer","basic","none"]'::jsonb),
                ('MOCK_ERP', 'Mock ERP', 'mock_erp', '["none"]'::jsonb)
        )
        INSERT INTO integration.erp_types (erp_code, erp_name, adapter_key, auth_modes, is_active)
        SELECT rows.erp_code, rows.erp_name, rows.adapter_key, rows.auth_modes, TRUE
        FROM rows
        WHERE NOT EXISTS (
            SELECT 1 FROM integration.erp_types t WHERE t.erp_code = rows.erp_code
        );
    END IF;
END $$;

ALTER TABLE integration.erp_connections
    ADD COLUMN IF NOT EXISTS mock_mode BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS endpoint_mapping JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS field_mapping JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS payload_template JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS object_mapping JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS last_test_result JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE integration.erp_feature_flags DROP CONSTRAINT IF EXISTS ck_erp_feature_flags_erp_type;
ALTER TABLE integration.erp_feature_flags
	ADD CONSTRAINT ck_erp_feature_flags_erp_type
	CHECK (erp_type IS NULL OR erp_type IN (
        'SAP_B1',
        'SAP_BUSINESS_ONE',
        'GENERIC_REST',
        'GENERIC_REST_ERP',
        'MOCK_ERP',
        'SAP_S4HANA',
        'SAP_S4',
        'ORACLE_ERP',
        'MICROSOFT_DYNAMICS',
        'ODOO',
        'ACCURATE',
        'CUSTOM_ERP'
    ));

ALTER TABLE integration.erp_connections DROP CONSTRAINT IF EXISTS ck_erp_connections_erp_type;
ALTER TABLE integration.erp_connections
	ADD CONSTRAINT ck_erp_connections_erp_type
	CHECK (erp_type IN (
        'SAP_B1',
        'SAP_BUSINESS_ONE',
        'GENERIC_REST',
        'GENERIC_REST_ERP',
        'MOCK_ERP',
        'SAP_S4HANA',
        'SAP_S4',
        'ORACLE_ERP',
        'MICROSOFT_DYNAMICS',
        'ODOO',
        'ACCURATE',
        'CUSTOM_ERP'
    ));

ALTER TABLE integration.erp_connections DROP CONSTRAINT IF EXISTS ck_erp_connections_auth_mode;
ALTER TABLE integration.erp_connections
	ADD CONSTRAINT ck_erp_connections_auth_mode
	CHECK (authentication_mode IN (
        'service_layer',
        'oauth2',
        'api_key',
        'bearer',
        'basic',
        'none',
        'SERVICE_LAYER',
        'OAUTH2',
        'API_KEY',
        'BEARER',
        'BASIC',
        'NONE'
    ));

CREATE TABLE IF NOT EXISTS integration.erp_imported_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    adapter_type VARCHAR(50) NOT NULL,
    external_object_type VARCHAR(80) NOT NULL,
    external_doc_entry VARCHAR(120),
    external_doc_no VARCHAR(120) NOT NULL,
    direction VARCHAR(30) NOT NULL,
    status VARCHAR(40) NOT NULL DEFAULT 'IMPORTED',
    local_object_type VARCHAR(120),
    local_object_id UUID,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, adapter_type, external_object_type, external_doc_no, direction)
);

CREATE INDEX IF NOT EXISTS idx_erp_imported_documents_tenant_time
ON integration.erp_imported_documents(tenant_id, created_at DESC);
