-- ============================================================
-- Drop legacy projection.inventory_availability
-- internal/inventory/migrations/000004_drop_legacy_inventory_availability.up.sql
-- Database: wms_core
-- ============================================================
--
-- Rationale:
--   projection.availability_read_model is the canonical CQRS read model
--   (see availability_worker + AvailabilityQueryUseCase). The older
--   projection.inventory_availability table duplicated overlapping fields
--   and was never written by current application code.
--
--   Data was backfilled into availability_read_model via 000003 when present.

DROP TABLE IF EXISTS projection.inventory_availability;
