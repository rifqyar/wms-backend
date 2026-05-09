-- ============================================================
-- IAM Module — Identity, Auth, Session Schema Migration
-- internal/iam/migrations/000001_iam_schema.up.sql
-- Database: wms_iam
-- ============================================================

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Schemas
CREATE SCHEMA IF NOT EXISTS identity;
CREATE SCHEMA IF NOT EXISTS authorization;
CREATE SCHEMA IF NOT EXISTS authentication;
CREATE SCHEMA IF NOT EXISTS auth;
CREATE SCHEMA IF NOT EXISTS session;
CREATE SCHEMA IF NOT EXISTS api;
CREATE SCHEMA IF NOT EXISTS security;
CREATE SCHEMA IF NOT EXISTS audit;
CREATE SCHEMA IF NOT EXISTS organization;

-- ---- identity.users ---------------------------------------------------
CREATE TABLE IF NOT EXISTS identity.users (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID        NOT NULL,
    warehouse_id     UUID,
    email            VARCHAR(255) NOT NULL,
    username         VARCHAR(100),
    password_hash    VARCHAR(255) NOT NULL,
    first_name       VARCHAR(100),
    last_name        VARCHAR(100),
    user_status      VARCHAR(20) DEFAULT 'active',
    failed_attempts  INT DEFAULT 0,
    locked_until     TIMESTAMPTZ,
    last_login_at    TIMESTAMPTZ,
    must_change_pass BOOLEAN DEFAULT FALSE,
    version          BIGINT DEFAULT 1,
    created_by       UUID,
    updated_by       UUID,
    created_at       TIMESTAMPTZ DEFAULT NOW(),
    updated_at       TIMESTAMPTZ DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ,
    UNIQUE (tenant_id, email),
    UNIQUE (tenant_id, username)
);
CREATE INDEX idx_users_tenant ON identity.users (tenant_id);
CREATE INDEX idx_users_email  ON identity.users (email);

-- ---- auth.roles -------------------------------------------------------
CREATE TABLE IF NOT EXISTS auth.roles (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID        NOT NULL,
    warehouse_id UUID,
    code         VARCHAR(100) NOT NULL,
    name         VARCHAR(255) NOT NULL,
    description  TEXT,
    is_system    BOOLEAN DEFAULT FALSE,
    version      BIGINT  DEFAULT 1,
    created_by   UUID,
    updated_by   UUID,
    created_at   TIMESTAMPTZ DEFAULT NOW(),
    updated_at   TIMESTAMPTZ DEFAULT NOW(),
    deleted_at   TIMESTAMPTZ,
    UNIQUE (tenant_id, code)
);
CREATE UNIQUE INDEX uix_tenant_role_code ON auth.roles (tenant_id, code);

-- ---- auth.permissions -------------------------------------------------
CREATE TABLE IF NOT EXISTS auth.permissions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code        VARCHAR(150) UNIQUE NOT NULL,
    module      VARCHAR(100) NOT NULL,
    action      VARCHAR(50)  NOT NULL,
    description TEXT
);

-- ---- Junction Tables --------------------------------------------------
CREATE TABLE IF NOT EXISTS user_roles (
    user_id UUID NOT NULL,
    role_id UUID NOT NULL,
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id       UUID NOT NULL,
    permission_id UUID NOT NULL,
    PRIMARY KEY (role_id, permission_id)
);

-- ---- session.user_sessions --------------------------------------------
CREATE TABLE IF NOT EXISTS session.user_sessions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID        NOT NULL,
    tenant_id           UUID        NOT NULL,
    session_token_hash  VARCHAR(64) NOT NULL UNIQUE,
    user_agent          VARCHAR(500),
    ip_address          VARCHAR(45),
    expires_at          TIMESTAMPTZ NOT NULL,
    revoked_at          TIMESTAMPTZ,
    created_at          TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_sessions_user   ON session.user_sessions (user_id);
CREATE INDEX idx_sessions_tenant ON session.user_sessions (tenant_id);
CREATE INDEX idx_sessions_expiry ON session.user_sessions (expires_at);

-- ---- api.api_keys -----------------------------------------------------
CREATE TABLE IF NOT EXISTS api.api_keys (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID        NOT NULL,
    key_hash     VARCHAR(64) NOT NULL UNIQUE,
    name         VARCHAR(100),
    permissions  JSONB,
    last_used_at TIMESTAMPTZ,
    expires_at   TIMESTAMPTZ,
    is_active    BOOLEAN DEFAULT TRUE,
    created_at   TIMESTAMPTZ DEFAULT NOW()
);

-- ---- audit.audit_logs -------------------------------------------------
CREATE TABLE IF NOT EXISTS audit.audit_logs (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID,
    user_id      UUID,
    action       VARCHAR(100) NOT NULL,
    resource     VARCHAR(100),
    resource_id  UUID,
    old_value    JSONB,
    new_value    JSONB,
    ip_address   VARCHAR(45),
    user_agent   VARCHAR(500),
    created_at   TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_audit_tenant ON audit.audit_logs (tenant_id);
CREATE INDEX idx_audit_user   ON audit.audit_logs (user_id);
