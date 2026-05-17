-- ============================================================
-- IAM Module - Rollback Outbound WMS permissions
-- internal/iam/migrations/000005_outbound_permissions.down.sql
-- Database: wms_iam
-- ============================================================

DELETE FROM auth.permissions
WHERE permission_code IN (
    'outbound.view',
    'outbound.create',
    'outbound.allocate',
    'outbound.wave.generate',
    'outbound.wave.release',
    'outbound.pick',
    'outbound.pack',
    'outbound.dispatch',
    'outbound.vas',
    'outbound.approve'
);

DELETE FROM auth.role_permissions
WHERE permission_id IN (
    SELECT id FROM auth.permissions
    WHERE permission_code IN (
        'outbound.view',
        'outbound.create',
        'outbound.allocate',
        'outbound.wave.generate',
        'outbound.wave.release',
        'outbound.pick',
        'outbound.pack',
        'outbound.dispatch',
        'outbound.vas',
        'outbound.approve'
    )
);