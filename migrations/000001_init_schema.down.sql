-- ============================================================
-- WMS Backend — Rollback Initial Schema Migration
-- 000001_init_schema.down.sql
-- ============================================================

DROP TABLE IF EXISTS wms_tasks;
DROP TABLE IF EXISTS form_data;
DROP TABLE IF EXISTS form_schemas;
DROP TABLE IF EXISTS business_rules;
DROP TABLE IF EXISTS workflow_definitions;
DROP TABLE IF EXISTS wms_inbound_lines;
DROP TABLE IF EXISTS wms_inbounds;
DROP TABLE IF EXISTS oms_order_lines;
DROP TABLE IF EXISTS oms_orders;
DROP TABLE IF EXISTS outbox_records;
DROP TABLE IF EXISTS inv_balance_projections;
DROP TABLE IF EXISTS inv_reservations;
DROP TABLE IF EXISTS inv_movements;
DROP TABLE IF EXISTS inv_stocks;
DROP TABLE IF EXISTS iam_sessions;
DROP TABLE IF EXISTS role_permissions;
DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS iam_users;
DROP TABLE IF EXISTS iam_roles;
DROP TABLE IF EXISTS iam_permissions;
