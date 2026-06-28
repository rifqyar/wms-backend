-- ============================================================
-- IAM Module - Admin permissions for tenant/user/role/warehouse management
-- internal/iam/migrations/000013_iam_admin_permissions.up.sql
-- Database: wms_iam
-- ============================================================

-- 1. Insert new IAM admin permissions
INSERT INTO auth.permissions (permission_code, permission_name, module_name)
VALUES
    ('iam:tenant.manage',       'Manage Tenants',          'iam'),
    ('iam:subscription.manage', 'Manage Subscriptions',    'iam'),
    ('iam:user.manage',         'Manage Users',            'iam'),
    ('iam:role.manage',         'Manage Roles & Permissions', 'iam'),
    ('iam:warehouse.manage',    'Manage Warehouses',       'iam')
ON CONFLICT (permission_code) DO UPDATE
SET permission_name = EXCLUDED.permission_name,
    module_name = EXCLUDED.module_name;

-- 2. Grant all IAM admin permissions to SUPER_ADMIN roles (all tenants)
INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'iam:tenant.manage',
    'iam:subscription.manage',
    'iam:user.manage',
    'iam:role.manage',
    'iam:warehouse.manage'
)
WHERE r.role_code = 'SUPER_ADMIN'
ON CONFLICT DO NOTHING;

-- 3. Grant tenant-scoped IAM admin permissions to ADMIN_TENANT roles
--    (user, role, warehouse management — NOT tenant/subscription which are superadmin-only)
INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'iam:user.manage',
    'iam:role.manage',
    'iam:warehouse.manage'
)
WHERE r.role_code = 'ADMIN_TENANT'
ON CONFLICT DO NOTHING;

-- 4. Grant tenant-scoped IAM admin permissions to MANAGER_TENANT roles
INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'iam:user.manage',
    'iam:warehouse.manage'
)
WHERE r.role_code = 'MANAGER_TENANT'
ON CONFLICT DO NOTHING;

-- 5. Grant user management to ADMIN_WAREHOUSE roles (warehouse-scope user management)
INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code = 'iam:user.manage'
WHERE r.role_code = 'ADMIN_WAREHOUSE'
ON CONFLICT DO NOTHING;
