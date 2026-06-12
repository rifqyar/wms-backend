-- ============================================================
-- IAM Module - Reporting AR/AP, Control Tower, Alert Center,
-- and Advanced Yard & Dock Management RBAC
-- Database: wms_iam
-- ============================================================

CREATE SCHEMA IF NOT EXISTS auth;

INSERT INTO auth.permissions (permission_code, permission_name, module_name)
VALUES
    ('reporting.financial.ar_aging.view', 'Lihat Laporan AR Aging', 'reporting'),
    ('reporting.financial.ap_aging.view', 'Lihat Laporan AP Aging', 'reporting'),
    ('reporting.operational.inventory_aging.view', 'Lihat Laporan Inventory Aging', 'reporting'),
    ('reporting.operational.worker_productivity.view', 'Lihat Laporan Produktivitas Pekerja', 'reporting'),
    ('reporting.export', 'Ekspor Laporan', 'reporting'),
    ('control_tower.view', 'Lihat Control Tower', 'control_tower'),
    ('alerts.view', 'Lihat Alert Center', 'alerts'),
    ('alerts.acknowledge', 'Acknowledge Alert', 'alerts'),
    ('alerts.resolve', 'Resolve Alert', 'alerts'),
    ('alerts.dismiss', 'Dismiss Alert', 'alerts'),
    ('yard.view', 'Lihat Yard', 'yard'),
    ('yard.manage', 'Kelola Yard', 'yard'),
    ('yard.checkin', 'Gate Check-In', 'yard'),
    ('yard.checkout', 'Gate Check-Out', 'yard'),
    ('dock.view', 'Lihat Dock', 'dock'),
    ('dock.assign', 'Assign Dock', 'dock'),
    ('dock.execute', 'Eksekusi Dock', 'dock'),
    ('carrier.manage', 'Kelola Carrier', 'carrier'),
    ('appointment.manage', 'Kelola Appointment', 'appointment')
ON CONFLICT (permission_code) DO UPDATE
SET permission_name = EXCLUDED.permission_name,
    module_name = EXCLUDED.module_name;

-- Finance personas.
INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'reporting.financial.ar_aging.view',
    'reporting.financial.ap_aging.view',
    'reporting.export',
    'alerts.view'
)
WHERE r.role_code = 'FINANCE_ADMIN'
ON CONFLICT DO NOTHING;

INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'reporting.financial.ar_aging.view',
    'reporting.export'
)
WHERE r.role_code = 'AR_STAFF'
ON CONFLICT DO NOTHING;

INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'reporting.financial.ap_aging.view',
    'reporting.export'
)
WHERE r.role_code = 'AP_STAFF'
ON CONFLICT DO NOTHING;

-- Control Tower and Alert Center operators.
INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'control_tower.view',
    'alerts.view',
    'alerts.acknowledge',
    'alerts.resolve',
    'alerts.dismiss'
)
WHERE r.role_code IN ('ADMIN_TENANT', 'MANAGER_TENANT', 'ADMIN_WAREHOUSE', 'WAREHOUSE_MANAGER', 'MANAGER_WAREHOUSE')
ON CONFLICT DO NOTHING;

INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'control_tower.view',
    'alerts.view'
)
WHERE r.role_code IN ('VIEWER', 'OPERATIONAL_WAREHOUSE')
ON CONFLICT DO NOTHING;

-- Yard & Dock advanced operations.
INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'yard.view',
    'yard.manage',
    'yard.checkin',
    'yard.checkout',
    'dock.view',
    'dock.assign',
    'dock.execute',
    'carrier.manage',
    'appointment.manage'
)
WHERE r.role_code IN ('ADMIN_TENANT', 'MANAGER_TENANT', 'ADMIN_WAREHOUSE', 'WAREHOUSE_MANAGER', 'MANAGER_WAREHOUSE')
ON CONFLICT DO NOTHING;

INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'yard.view',
    'yard.checkin',
    'yard.checkout',
    'dock.view',
    'dock.assign',
    'dock.execute'
)
WHERE r.role_code = 'OPERATIONAL_WAREHOUSE'
ON CONFLICT DO NOTHING;

INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'yard.view',
    'dock.view'
)
WHERE r.role_code = 'VIEWER'
ON CONFLICT DO NOTHING;
