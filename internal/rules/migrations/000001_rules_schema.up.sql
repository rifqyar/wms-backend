-- ============================================================
-- Rules Module — Dynamic Business Rule Engine Migration
-- internal/rules/migrations/000001_rules_schema.up.sql
-- Database: wms_core
-- ============================================================
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE SCHEMA IF NOT EXISTS rules;

CREATE TABLE IF NOT EXISTS rules_definitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    rule_code VARCHAR(50) NOT NULL,
    rule_name VARCHAR(100) NOT NULL,
    module_code VARCHAR(50),
    rule_type SMALLINT NOT NULL,
    rule_expression JSONB NOT NULL,
    priority_order INT DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS rules.rules_executions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rule_id UUID NOT NULL,
    reference_type SMALLINT,
    reference_id UUID,
    execution_result JSONB,
    executed_at TIMESTAMPTZ DEFAULT NOW()
);
