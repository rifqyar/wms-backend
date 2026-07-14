-- ============================================================
-- IAM Module - ERP Integration Batch 7 fine-grained security permissions
-- ============================================================

CREATE SCHEMA IF NOT EXISTS auth;

INSERT INTO auth.permissions (permission_code, permission_name, module_name)
VALUES
    ('integration.erp.view', 'View ERP Integration', 'erp'),
    ('integration.erp.configure', 'Configure ERP Integration', 'erp'),
    ('integration.erp.sync', 'Run ERP Synchronization', 'erp'),
    ('integration.erp.retry', 'Retry ERP Jobs', 'erp'),
    ('integration.erp.replay', 'Replay ERP Dead Letter Jobs', 'erp'),
    ('integration.erp.reconcile', 'Run and Resolve ERP Reconciliation', 'erp'),
    ('integration.erp.conflict.resolve', 'Resolve ERP Conflicts', 'erp'),
    ('integration.erp.payload.view', 'View ERP Payload Logs', 'erp'),
    ('integration.erp.health.view', 'View ERP Health', 'erp')
ON CONFLICT (permission_code) DO UPDATE
SET permission_name = EXCLUDED.permission_name,
    module_name = EXCLUDED.module_name;

INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'integration.erp.view',
    'integration.erp.configure',
    'integration.erp.sync',
    'integration.erp.retry',
    'integration.erp.replay',
    'integration.erp.reconcile',
    'integration.erp.conflict.resolve',
    'integration.erp.payload.view',
    'integration.erp.health.view'
)
WHERE r.role_code IN ('SUPER_ADMIN', 'ADMIN_TENANT', 'TENANT_ADMIN', 'ADMIN', 'CONFIG_ADMIN')
ON CONFLICT DO NOTHING;

INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'integration.erp.view',
    'integration.erp.health.view'
)
WHERE r.role_code IN ('MANAGER_TENANT', 'ADMIN_WAREHOUSE', 'MANAGER_WAREHOUSE')
ON CONFLICT DO NOTHING;

-- Backward-compatible legacy grants for existing deployments that still check erp.*.
INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN ('erp.view', 'erp.logs', 'erp.health')
WHERE r.role_code IN ('MANAGER_TENANT', 'ADMIN_WAREHOUSE', 'MANAGER_WAREHOUSE')
ON CONFLICT DO NOTHING;
