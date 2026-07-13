ALTER TABLE wms.wms_shipments
    ADD COLUMN IF NOT EXISTS pod_proof_url TEXT,
    ADD COLUMN IF NOT EXISTS pod_driver_name VARCHAR(150),
    ADD COLUMN IF NOT EXISTS pod_confirmed_via VARCHAR(30) DEFAULT '',
    ADD COLUMN IF NOT EXISTS pod_confirmed_ip VARCHAR(80);

