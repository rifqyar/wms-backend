-- ============================================================
-- IAM Module - Enterprise Outbound WMS permission catalog
-- internal/iam/migrations/000005_outbound_permissions.up.sql
-- Database: wms_iam
--
-- Adds document-scoped permissions required for enterprise
-- outbound WMS operations: allocation, wave, pick, pack, dispatch,
-- VAS, and approval.
-- ============================================================

CREATE SCHEMA IF NOT EXISTS auth;

INSERT INTO auth.permissions (permission_code, permission_name, module_name)
VALUES
    ('outbound.view', 'Lihat Outbound', 'outbound'),
    ('outbound.create', 'Buat Outbound', 'outbound'),
    ('outbound.allocate', 'Alokasi Outbound', 'outbound'),
    ('outbound.wave.generate', 'Buat Wave', 'outbound'),
    ('outbound.wave.optimize', 'Optimasi Wave', 'outbound'),
    ('outbound.wave.plan', 'Plan Wave', 'outbound'),
    ('outbound.wave.release', 'Release Wave', 'outbound'),
    ('outbound.wave.cancel', 'Cancel Wave', 'outbound'),
    ('outbound.wave.supervisor_cancel', 'Supervisor Cancel Wave', 'outbound'),
    ('outbound.short_pick', 'Record Short Pick', 'outbound'),
    ('outbound.replenishment.generate', 'Generate Replenishment', 'outbound'),
    ('outbound.pick', 'Proses Picking', 'outbound'),
    ('outbound.pack', 'Proses Packing', 'outbound'),
    ('outbound.dispatch', 'Proses Dispatch', 'outbound'),
    ('outbound.vas', 'Proses VAS', 'outbound'),
    ('outbound.vas.waive', 'Waive VAS', 'outbound'),
    ('outbound.approve', 'Setujui Outbound', 'outbound')
ON CONFLICT (permission_code) DO UPDATE
SET permission_name = EXCLUDED.permission_name,
    module_name = EXCLUDED.module_name;
