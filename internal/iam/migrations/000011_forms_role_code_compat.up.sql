-- ============================================================
-- IAM Module - Forms RBAC grants for seeded enterprise role codes
-- ============================================================

CREATE SCHEMA IF NOT EXISTS auth;

INSERT INTO auth.permissions (permission_code, permission_name, module_name)
VALUES
    ('forms.view', 'View Dynamic Forms', 'forms'),
    ('forms.create', 'Create Dynamic Forms', 'forms'),
    ('forms.update', 'Update Dynamic Forms', 'forms'),
    ('forms.version.manage', 'Manage Dynamic Form Versions', 'forms'),
    ('forms.activate', 'Activate Dynamic Form Versions', 'forms'),
    ('forms.submit', 'Submit Dynamic Forms', 'forms')
ON CONFLICT (permission_code) DO UPDATE
SET permission_name = EXCLUDED.permission_name,
    module_name = EXCLUDED.module_name;

INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'forms.view',
    'forms.create',
    'forms.update',
    'forms.version.manage',
    'forms.activate',
    'forms.submit'
)
WHERE r.role_code IN (
    'SUPER_ADMIN',
    'ADMIN_TENANT',
    'MANAGER_TENANT',
    'ADMIN_WAREHOUSE',
    'WAREHOUSE_MANAGER',
    'MANAGER_WAREHOUSE'
)
ON CONFLICT DO NOTHING;

INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'forms.view',
    'forms.submit'
)
WHERE r.role_code IN (
    'OPERATIONAL_WAREHOUSE',
    'WAREHOUSE_OPERATOR',
    'OPERATOR'
)
ON CONFLICT DO NOTHING;
