-- ============================================================
-- IAM Module - Sales order hold permissions
-- internal/iam/migrations/000004_sales_order_hold_permissions.up.sql
-- Database: wms_iam
-- ============================================================

CREATE SCHEMA IF NOT EXISTS auth;

INSERT INTO auth.permissions (permission_code, permission_name, module_name)
VALUES
    ('sales_order.hold', 'Tahan Sales Order', 'sales_order'),
    ('sales_order.release_hold', 'Lepas Hold Sales Order', 'sales_order')
ON CONFLICT (permission_code) DO UPDATE
SET permission_name = EXCLUDED.permission_name,
    module_name = EXCLUDED.module_name;
