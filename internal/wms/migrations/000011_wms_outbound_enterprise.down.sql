-- ============================================================
-- WMS Module — Rollback Enterprise Outbound Schema
-- internal/wms/migrations/000011_wms_outbound_enterprise.down.sql
-- Database: wms_core
-- ============================================================

DROP TABLE IF EXISTS wms.wms_shipping_labels;
DROP TABLE IF EXISTS wms.wms_outbound_exceptions;
DROP TABLE IF EXISTS wms.wms_outbound_approvals;
DROP TABLE IF EXISTS wms.wms_load_plan_details;
DROP TABLE IF EXISTS wms.wms_load_plans;
DROP TABLE IF EXISTS wms.wms_allocation_preferences;

ALTER TABLE wms.wms_outbound_headers
    DROP COLUMN IF EXISTS outbound_type,
    DROP COLUMN IF EXISTS priority,
    DROP COLUMN IF EXISTS approval_status,
    DROP COLUMN IF EXISTS confirmed_at,
    DROP COLUMN IF EXISTS confirmed_by,
    DROP COLUMN IF EXISTS approved_at,
    DROP COLUMN IF EXISTS approved_by,
    DROP COLUMN IF EXISTS cancelled_at,
    DROP COLUMN IF EXISTS cancelled_by,
    DROP COLUMN IF EXISTS cancel_reason,
    DROP COLUMN IF EXISTS wave_id,
    DROP COLUMN IF EXISTS carrier_id,
    DROP COLUMN IF EXISTS dock_door_id,
    DROP COLUMN IF EXISTS staging_area,
    DROP COLUMN IF EXISTS reference_no,
    DROP COLUMN IF EXISTS notes,
    DROP COLUMN IF EXISTS updated_at;

ALTER TABLE wms.wms_outbound_details
    DROP COLUMN IF EXISTS batch_no,
    DROP COLUMN IF EXISTS serial_no,
    DROP COLUMN IF EXISTS expiry_date,
    DROP COLUMN IF EXISTS source_bin_id,
    DROP COLUMN IF EXISTS line_status,
    DROP COLUMN IF EXISTS allocation_strategy,
    DROP COLUMN IF EXISTS allocation_id;

ALTER TABLE wms.wms_waves
    DROP COLUMN IF EXISTS grouping_criteria,
    DROP COLUMN IF EXISTS priority,
    DROP COLUMN IF EXISTS planned_ship_date,
    DROP COLUMN IF EXISTS carrier_route,
    DROP COLUMN IF EXISTS temperature_class,
    DROP COLUMN IF EXISTS total_orders,
    DROP COLUMN IF EXISTS total_lines,
    DROP COLUMN IF EXISTS total_qty,
    DROP COLUMN IF EXISTS created_by,
    DROP COLUMN IF EXISTS completed_at;

ALTER TABLE wms.wms_picking
    DROP COLUMN IF EXISTS wave_id,
    DROP COLUMN IF EXISTS assigned_to,
    DROP COLUMN IF EXISTS started_at,
    DROP COLUMN IF EXISTS completed_at,
    DROP COLUMN IF EXISTS total_lines,
    DROP COLUMN IF EXISTS total_qty,
    DROP COLUMN IF EXISTS picked_qty,
    DROP COLUMN IF EXISTS short_qty;

ALTER TABLE wms.wms_picking_details
    DROP COLUMN IF EXISTS target_bin_id,
    DROP COLUMN IF EXISTS confirmed_qty,
    DROP COLUMN IF EXISTS short_qty,
    DROP COLUMN IF EXISTS denial_reason,
    DROP COLUMN IF EXISTS confirmed_at;

ALTER TABLE wms.wms_replenishments
    DROP COLUMN IF EXISTS outbound_header_id,
    DROP COLUMN IF EXISTS picking_id,
    DROP COLUMN IF EXISTS assigned_to,
    DROP COLUMN IF EXISTS started_at,
    DROP COLUMN IF EXISTS completed_at,
    DROP COLUMN IF EXISTS reference_no,
    DROP COLUMN IF EXISTS notes;

ALTER TABLE wms.wms_packing
    DROP COLUMN IF EXISTS carton_count,
    DROP COLUMN IF EXISTS pallet_count,
    DROP COLUMN IF EXISTS total_weight,
    DROP COLUMN IF EXISTS total_volume,
    DROP COLUMN IF EXISTS weight_uom,
    DROP COLUMN IF EXISTS volume_uom,
    DROP COLUMN IF EXISTS started_at,
    DROP COLUMN IF EXISTS completed_at;

ALTER TABLE wms.wms_packing_details
    DROP COLUMN IF EXISTS weight,
    DROP COLUMN IF EXISTS volume,
    DROP COLUMN IF EXISTS batch_no,
    DROP COLUMN IF EXISTS serial_no;

ALTER TABLE wms.wms_shipments
    DROP COLUMN IF EXISTS dock_door_id,
    DROP COLUMN IF EXISTS staging_area,
    DROP COLUMN IF EXISTS load_plan_id,
    DROP COLUMN IF EXISTS tracking_url,
    DROP COLUMN IF EXISTS label_data,
    DROP COLUMN IF EXISTS label_generated_at,
    DROP COLUMN IF EXISTS dispatched_by,
    DROP COLUMN IF EXISTS delivered_at;

ALTER TABLE wms.wms_vas_orders
    DROP COLUMN IF EXISTS outbound_header_id,
    DROP COLUMN IF EXISTS completed_at;