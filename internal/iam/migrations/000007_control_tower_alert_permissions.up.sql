-- ============================================================
-- IAM Module - Control Tower and Alert Center permissions
-- internal/iam/migrations/000007_control_tower_alert_permissions.up.sql
-- Database: wms_iam
-- ============================================================

CREATE SCHEMA IF NOT EXISTS auth;

INSERT INTO auth.permissions (permission_code, permission_name, module_name)
VALUES
    ('control_tower.view', 'Lihat Control Tower', 'control_tower'),
    ('alerts.view', 'Lihat Alert Center', 'alerts'),
    ('alerts.acknowledge', 'Acknowledge Alert', 'alerts'),
    ('alerts.resolve', 'Resolve Alert', 'alerts'),
    ('alerts.dismiss', 'Dismiss Alert', 'alerts')
ON CONFLICT (permission_code) DO UPDATE
SET permission_name = EXCLUDED.permission_name,
    module_name = EXCLUDED.module_name;
