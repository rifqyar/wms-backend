-- ============================================================
-- IAM Module - External Customer/Supplier Portal IAM + RBAC
-- ============================================================

CREATE SCHEMA IF NOT EXISTS identity;
CREATE SCHEMA IF NOT EXISTS auth;

CREATE TABLE IF NOT EXISTS identity.portal_account_bindings (
    user_id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    portal_type VARCHAR(20) NOT NULL,
    customer_id UUID,
    supplier_id UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    CONSTRAINT chk_portal_account_type CHECK (portal_type IN ('CUSTOMER', 'SUPPLIER')),
    CONSTRAINT chk_customer_portal_binding CHECK (
        (portal_type = 'CUSTOMER' AND customer_id IS NOT NULL AND supplier_id IS NULL)
        OR
        (portal_type = 'SUPPLIER' AND supplier_id IS NOT NULL AND customer_id IS NULL)
    )
);

CREATE INDEX IF NOT EXISTS idx_portal_bindings_tenant_type
ON identity.portal_account_bindings(tenant_id, portal_type);

CREATE UNIQUE INDEX IF NOT EXISTS idx_portal_bindings_customer_user
ON identity.portal_account_bindings(tenant_id, customer_id, user_id)
WHERE portal_type = 'CUSTOMER';

CREATE UNIQUE INDEX IF NOT EXISTS idx_portal_bindings_supplier_user
ON identity.portal_account_bindings(tenant_id, supplier_id, user_id)
WHERE portal_type = 'SUPPLIER';

INSERT INTO auth.permissions (permission_code, permission_name, module_name)
VALUES
    ('customer_portal.access', 'Access Customer Portal', 'customer_portal'),
    ('customer_portal.admin', 'Administer Customer Portal Users', 'customer_portal'),
    ('customer.dashboard.view', 'View Customer Portal Dashboard', 'customer_portal'),
    ('customer.order.view', 'View Own Sales Orders', 'customer_portal'),
    ('customer.shipment.view', 'View Own Shipments', 'customer_portal'),
    ('customer.inventory.view', 'View Own Inventory', 'customer_portal'),
    ('customer.invoice.view', 'View Own Invoices', 'customer_portal'),
    ('customer.rma.view', 'View Own RMAs', 'customer_portal'),
    ('customer.rma.create', 'Create Own RMAs', 'customer_portal'),
    ('customer.document.download', 'Download Own Customer Documents', 'customer_portal'),
    ('customer.alert.view', 'View Own Customer Alerts', 'customer_portal'),
    ('customer.analytics.view', 'View Own Customer Analytics', 'customer_portal'),
    ('supplier_portal.access', 'Access Supplier Portal', 'supplier_portal'),
    ('supplier_portal.admin', 'Administer Supplier Portal Users', 'supplier_portal'),
    ('supplier.dashboard.view', 'View Supplier Portal Dashboard', 'supplier_portal'),
    ('supplier.purchase_order.view', 'View Assigned Purchase Orders', 'supplier_portal'),
    ('supplier.asn.view', 'View Own ASNs', 'supplier_portal'),
    ('supplier.asn.create', 'Create Own ASNs', 'supplier_portal'),
    ('supplier.asn.update', 'Update Own ASNs', 'supplier_portal'),
    ('supplier.asn.submit', 'Submit Own ASNs', 'supplier_portal'),
    ('supplier.receiving.view', 'View Own Receiving Status', 'supplier_portal'),
    ('supplier.return.view', 'View Own Supplier Returns', 'supplier_portal'),
    ('supplier.document.download', 'Download Own Supplier Documents', 'supplier_portal'),
    ('supplier.performance.view', 'View Own Supplier Performance', 'supplier_portal'),
    ('supplier.alert.view', 'View Own Supplier Alerts', 'supplier_portal')
ON CONFLICT (permission_code) DO UPDATE
SET permission_name = EXCLUDED.permission_name,
    module_name = EXCLUDED.module_name;

INSERT INTO auth.roles (tenant_id, role_code, role_name, is_system_role)
SELECT t.id, role_def.role_code, role_def.role_name, TRUE
FROM organization.tenants t
CROSS JOIN (
    VALUES
        ('CUSTOMER_ADMIN', 'Customer Portal Admin'),
        ('CUSTOMER_USER', 'Customer Portal User'),
        ('SUPPLIER_ADMIN', 'Supplier Portal Admin'),
        ('SUPPLIER_USER', 'Supplier Portal User')
) AS role_def(role_code, role_name)
WHERE t.tenant_code <> 'PLATFORM'
ON CONFLICT (tenant_id, role_code) DO UPDATE
SET role_name = EXCLUDED.role_name,
    is_system_role = TRUE;

INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'customer_portal.access',
    'customer_portal.admin',
    'customer.dashboard.view',
    'customer.order.view',
    'customer.shipment.view',
    'customer.inventory.view',
    'customer.invoice.view',
    'customer.rma.view',
    'customer.rma.create',
    'customer.document.download',
    'customer.alert.view',
    'customer.analytics.view'
)
WHERE r.role_code = 'CUSTOMER_ADMIN'
ON CONFLICT DO NOTHING;

INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'customer_portal.access',
    'customer.dashboard.view',
    'customer.order.view',
    'customer.shipment.view',
    'customer.inventory.view',
    'customer.invoice.view',
    'customer.rma.view',
    'customer.rma.create',
    'customer.document.download',
    'customer.alert.view',
    'customer.analytics.view'
)
WHERE r.role_code = 'CUSTOMER_USER'
ON CONFLICT DO NOTHING;

INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'supplier_portal.access',
    'supplier_portal.admin',
    'supplier.dashboard.view',
    'supplier.purchase_order.view',
    'supplier.asn.view',
    'supplier.asn.create',
    'supplier.asn.update',
    'supplier.asn.submit',
    'supplier.receiving.view',
    'supplier.return.view',
    'supplier.document.download',
    'supplier.performance.view',
    'supplier.alert.view'
)
WHERE r.role_code = 'SUPPLIER_ADMIN'
ON CONFLICT DO NOTHING;

INSERT INTO auth.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM auth.roles r
JOIN auth.permissions p ON p.permission_code IN (
    'supplier_portal.access',
    'supplier.dashboard.view',
    'supplier.purchase_order.view',
    'supplier.asn.view',
    'supplier.asn.create',
    'supplier.asn.update',
    'supplier.asn.submit',
    'supplier.receiving.view',
    'supplier.return.view',
    'supplier.document.download',
    'supplier.performance.view',
    'supplier.alert.view'
)
WHERE r.role_code = 'SUPPLIER_USER'
ON CONFLICT DO NOTHING;
