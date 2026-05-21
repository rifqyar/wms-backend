CREATE SCHEMA IF NOT EXISTS auth;

INSERT INTO auth.permissions (permission_code, permission_name, module_name)
VALUES
    ('billing.ar_invoice.view', 'Lihat AR Invoice', 'billing'),
    ('billing.ar_invoice.generate', 'Generate AR Invoice', 'billing'),
    ('billing.ar_invoice.approve', 'Setujui AR Invoice', 'billing'),
    ('billing.ar_invoice.cancel', 'Batalkan AR Invoice', 'billing'),
    ('billing.ar_invoice.mark_paid', 'Tandai AR Invoice Lunas', 'billing'),
    ('billing.ap_bill.view', 'Lihat AP Vendor Bill', 'billing'),
    ('billing.ap_bill.create', 'Buat AP Vendor Bill', 'billing'),
    ('billing.ap_bill.match', 'Proses 3-Way Matching', 'billing'),
    ('billing.ap_bill.approve', 'Setujui AP Vendor Bill', 'billing'),
    ('billing.ap_bill.reject', 'Tolak AP Vendor Bill', 'billing'),
    ('billing.ap_bill.mark_paid', 'Tandai AP Vendor Bill Lunas', 'billing'),
    ('billing.tax_rule.manage', 'Kelola Tax Rule', 'billing'),
    ('billing.discount_rule.manage', 'Kelola Discount Rule', 'billing')
ON CONFLICT (permission_code) DO UPDATE
SET permission_name = EXCLUDED.permission_name,
    module_name = EXCLUDED.module_name;
