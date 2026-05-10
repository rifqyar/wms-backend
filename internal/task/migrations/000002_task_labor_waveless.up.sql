-- ============================================================
-- Task Module — Labor Management & Waveless Optimization
-- internal/task/migrations/000002_task_labor_waveless.up.sql
-- Database: wms_core
-- ============================================================

-- Worker Profiles: Tracks skills, availability, and fatigue limits
CREATE TABLE IF NOT EXISTS task.task_worker_profiles (
    user_id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    zone_id UUID, -- Optional restricted zone
    max_concurrent_tasks INT NOT NULL DEFAULT 1,
    active_tasks INT NOT NULL DEFAULT 0,
    skills_bitmap INT NOT NULL DEFAULT 0, -- Bitmask of capable task types
    fatigue_level FLOAT NOT NULL DEFAULT 0.0,
    is_active BOOLEAN DEFAULT true,
    last_active_at TIMESTAMPTZ DEFAULT NOW(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_task_worker_profiles_lookup ON task.task_worker_profiles(tenant_id, warehouse_id, is_active);

-- Workload Forecasts: Anticipated task volume per zone
CREATE TABLE IF NOT EXISTS task.task_workload_forecasts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    zone_id UUID NOT NULL,
    forecast_date DATE NOT NULL,
    expected_tasks INT NOT NULL DEFAULT 0,
    peak_hour SMALLINT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_task_workload_forecasts_date ON task.task_workload_forecasts(tenant_id, warehouse_id, zone_id, forecast_date);
