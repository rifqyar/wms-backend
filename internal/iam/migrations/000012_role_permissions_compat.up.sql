-- ============================================================
-- IAM Module - Role permissions compatibility
-- internal/iam/migrations/000012_role_permissions_compat.up.sql
-- Database: wms_iam
-- ============================================================

CREATE SCHEMA IF NOT EXISTS auth;

CREATE TABLE IF NOT EXISTS auth.role_permissions (
    role_id UUID NOT NULL,
    permission_id UUID NOT NULL,
    PRIMARY KEY(role_id, permission_id)
);

CREATE INDEX IF NOT EXISTS idx_role_permissions_permission
ON auth.role_permissions(permission_id);
