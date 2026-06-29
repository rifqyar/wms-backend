-- ============================================================
-- IAM Module - ERP Integration RBAC permissions
-- ============================================================

CREATE SCHEMA IF NOT EXISTS auth;

INSERT INTO auth.permissions (permission_code, permission_name, module_name)
VALUES
    ('erp.view', 'View ERP Integration', 'erp'),
    ('erp.configure', 'Configure ERP Integration', 'erp'),
    ('erp.mapping', 'Manage ERP Object Mapping', 'erp'),
    ('erp.scheduler', 'Manage ERP Scheduler', 'erp'),
    ('erp.retry', 'Retry ERP Jobs', 'erp'),
    ('erp.logs', 'View ERP Logs', 'erp'),
    ('erp.health', 'View ERP Health', 'erp')
ON CONFLICT (permission_code) DO UPDATE
SET permission_name = EXCLUDED.permission_name,
    module_name = EXCLUDED.module_name;

INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'erp.view',
    'erp.configure',
    'erp.mapping',
    'erp.scheduler',
    'erp.retry',
    'erp.logs',
    'erp.health'
)
WHERE r.role_code IN ('SUPER_ADMIN', 'ADMIN_TENANT', 'TENANT_ADMIN', 'ADMIN', 'CONFIG_ADMIN')
ON CONFLICT DO NOTHING;

INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN ('erp.view', 'erp.logs', 'erp.health')
WHERE r.role_code IN ('MANAGER_TENANT', 'ADMIN_WAREHOUSE', 'MANAGER_WAREHOUSE')
ON CONFLICT DO NOTHING;
