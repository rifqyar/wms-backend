-- ============================================================
-- IAM Module - Dynamic Forms permission grant hardening
-- ============================================================

CREATE SCHEMA IF NOT EXISTS auth;

INSERT INTO auth.permissions (permission_code, permission_name, module_name)
VALUES
    ('forms.view', 'View Dynamic Forms', 'forms'),
    ('forms.submit', 'Submit Dynamic Forms', 'forms'),
    ('forms.create', 'Create Dynamic Forms', 'forms'),
    ('forms.update', 'Update Dynamic Forms', 'forms'),
    ('forms.delete', 'Delete Dynamic Forms', 'forms'),
    ('forms.version.manage', 'Manage Dynamic Form Versions', 'forms'),
    ('forms.activate', 'Activate Dynamic Form Versions', 'forms')
ON CONFLICT (permission_code) DO UPDATE
SET permission_name = EXCLUDED.permission_name,
    module_name = EXCLUDED.module_name;

-- Runtime execution screens resolve and submit dynamic forms, so every
-- application role must be able to view and submit process form data.
INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'forms.view',
    'forms.submit'
)
ON CONFLICT DO NOTHING;

-- Form definition management belongs to tenant/admin configuration roles.
INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'forms.create',
    'forms.update',
    'forms.delete',
    'forms.version.manage',
    'forms.activate'
)
WHERE r.role_code IN (
    'SUPER_ADMIN',
    'SUPERADMIN',
    'ADMIN',
    'TENANT_ADMIN',
    'ADMIN_TENANT',
    'MANAGER_TENANT',
    'CONFIG_ADMIN',
    'WAREHOUSE_ADMIN',
    'ADMIN_WAREHOUSE',
    'WAREHOUSE_MANAGER',
    'MANAGER_WAREHOUSE'
)
ON CONFLICT DO NOTHING;
