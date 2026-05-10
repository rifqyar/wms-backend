-- ============================================================
-- Projection Module — Analytics Projections Schema Migration
-- internal/projection/migrations/000001_analytics_schema.down.sql
-- Database: wms_core
-- ============================================================

DROP TABLE IF EXISTS projection.warehouse_daily_kpi;
DROP TABLE IF EXISTS projection.worker_daily_productivity;
DROP TABLE IF EXISTS projection.supplier_performance;
DROP TABLE IF EXISTS projection.bin_heatmap;
DROP TABLE IF EXISTS projection.product_abc_analysis;
DROP TABLE IF EXISTS projection.inventory_aging;
