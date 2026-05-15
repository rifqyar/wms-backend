-- ============================================================
-- IAM Module - Warehouse access tenant scoping
-- internal/iam/migrations/000002_iam_warehouse_access_tenant.up.sql
-- Database: wms_iam
-- ============================================================

ALTER TABLE organization.warehouse_access
ADD COLUMN IF NOT EXISTS tenant_id UUID;

DROP INDEX IF EXISTS organization.ux_warehouse_access_user_tenant;

CREATE UNIQUE INDEX ux_warehouse_access_user_tenant
ON organization.warehouse_access(user_id, tenant_id);

CREATE INDEX IF NOT EXISTS idx_warehouse_access_tenant
ON organization.warehouse_access(tenant_id);
