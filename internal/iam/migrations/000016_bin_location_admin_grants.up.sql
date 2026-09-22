-- Grant warehouse master-data maintenance to warehouse admins.
INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code = 'iam:warehouse.manage'
WHERE r.role_code IN ('ADMIN_WAREHOUSE', 'WAREHOUSE_MANAGER', 'MANAGER_WAREHOUSE')
ON CONFLICT DO NOTHING;
