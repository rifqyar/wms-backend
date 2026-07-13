ALTER TABLE wms.wms_shipments
    DROP COLUMN IF EXISTS pod_confirmed_ip,
    DROP COLUMN IF EXISTS pod_confirmed_via,
    DROP COLUMN IF EXISTS pod_driver_name,
    DROP COLUMN IF EXISTS pod_proof_url;

