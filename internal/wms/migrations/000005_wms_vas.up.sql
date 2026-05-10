-- ============================================================
-- WMS Module — Value Added Services (VAS) Schema Migration
-- internal/wms/migrations/000005_wms_vas.up.sql
-- Database: wms_core
-- ============================================================

CREATE TABLE IF NOT EXISTS wms.wms_vas_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    vas_no VARCHAR(50) NOT NULL,
    reference_type VARCHAR(50),
    reference_id UUID,
    status SMALLINT NOT NULL DEFAULT 0,
    created_by UUID,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_wms_vas_orders_no ON wms.wms_vas_orders(tenant_id, vas_no);

CREATE TABLE IF NOT EXISTS wms.wms_vas_tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    vas_order_id UUID NOT NULL,
    task_id UUID NOT NULL, -- Link to central Task Orchestration
    activity_type VARCHAR(50) NOT NULL,
    product_id UUID NOT NULL,
    qty FLOAT NOT NULL,
    workstation_bin_id UUID,
    status SMALLINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_wms_vas_tasks_order ON wms.wms_vas_tasks(vas_order_id);
CREATE INDEX IF NOT EXISTS idx_wms_vas_tasks_task ON wms.wms_vas_tasks(task_id);

CREATE TABLE IF NOT EXISTS wms.wms_vas_materials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    vas_task_id UUID NOT NULL,
    product_id UUID NOT NULL,
    qty_consumed FLOAT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_wms_vas_materials_task ON wms.wms_vas_materials(vas_task_id);
