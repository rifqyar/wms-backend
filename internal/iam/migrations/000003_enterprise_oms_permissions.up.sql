-- ============================================================
-- IAM Module - Enterprise OMS permission catalog
-- internal/iam/migrations/000003_enterprise_oms_permissions.up.sql
-- Database: wms_iam
--
-- Adds document-scoped permissions required for enterprise Sales Order,
-- Purchase Order, Returns, Allocation, and Approval separation.
-- ============================================================

CREATE SCHEMA IF NOT EXISTS auth;

INSERT INTO auth.permissions (permission_code, permission_name, module_name)
VALUES
    ('sales_order.view', 'Lihat Sales Order', 'sales_order'),
    ('sales_order.create', 'Buat Sales Order', 'sales_order'),
    ('sales_order.update', 'Ubah Sales Order', 'sales_order'),
    ('sales_order.approve', 'Setujui Sales Order', 'sales_order'),
    ('sales_order.allocate', 'Alokasi Sales Order', 'sales_order'),
    ('sales_order.cancel', 'Batalkan Sales Order', 'sales_order'),
    ('purchase_order.view', 'Lihat Purchase Order', 'purchase_order'),
    ('purchase_order.create', 'Buat Purchase Order', 'purchase_order'),
    ('purchase_order.update', 'Ubah Purchase Order', 'purchase_order'),
    ('purchase_order.approve', 'Setujui Purchase Order', 'purchase_order'),
    ('purchase_order.cancel', 'Batalkan Purchase Order', 'purchase_order'),
    ('return.view', 'Lihat Return', 'return'),
    ('return.create', 'Buat Return', 'return'),
    ('return.update', 'Ubah Return', 'return'),
    ('return.approve', 'Setujui Return', 'return'),
    ('allocation.view', 'Lihat Alokasi', 'allocation'),
    ('allocation.execute', 'Proses Alokasi', 'allocation'),
    ('approval.view', 'Lihat Approval', 'approval'),
    ('approval.execute', 'Proses Approval', 'approval')
ON CONFLICT (permission_code) DO UPDATE
SET permission_name = EXCLUDED.permission_name,
    module_name = EXCLUDED.module_name;
