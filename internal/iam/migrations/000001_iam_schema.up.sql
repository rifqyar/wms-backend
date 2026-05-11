-- ============================================================
-- IAM Module — Identity, Auth, Session Schema Migration
-- internal/iam/migrations/000001_iam_schema.up.sql
-- Database: wms_iam
-- ============================================================

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Schemas
CREATE SCHEMA IF NOT EXISTS identity;
CREATE SCHEMA IF NOT EXISTS authentication;
CREATE SCHEMA IF NOT EXISTS auth;
CREATE SCHEMA IF NOT EXISTS session;
CREATE SCHEMA IF NOT EXISTS api;
CREATE SCHEMA IF NOT EXISTS security;
CREATE SCHEMA IF NOT EXISTS audit;
CREATE SCHEMA IF NOT EXISTS organization;

-- ---- identity.users ---------------------------------------------------
CREATE TABLE IF NOT EXISTS identity.users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    username VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    user_status SMALLINT DEFAULT 1,
    is_super_admin BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(tenant_id, username),
    UNIQUE(tenant_id, email)
);

CREATE TABLE IF NOT EXISTS identity.user_profiles (
    user_id UUID PRIMARY KEY,
    avatar_url TEXT,
    birth_date DATE,
    gender SMALLINT,
    timezone VARCHAR(100),
    locale VARCHAR(20),
    metadata JSONB
);

CREATE TABLE IF NOT EXISTS identity.user_contacts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    contact_type SMALLINT NOT NULL,
    contact_value VARCHAR(255) NOT NULL,
    is_primary BOOLEAN DEFAULT FALSE
);

CREATE INDEX IF NOT EXISTS idx_users_tenant
ON identity.users(tenant_id);

CREATE INDEX IF NOT EXISTS idx_users_tenant_status
ON identity.users(tenant_id, user_status);

CREATE INDEX IF NOT EXISTS idx_users_email
ON identity.users(email);

CREATE INDEX IF NOT EXISTS idx_users_username
ON identity.users(username);

CREATE INDEX IF NOT EXISTS idx_users_created_at
ON identity.users(created_at);

CREATE INDEX IF NOT EXISTS idx_user_contacts_user
ON identity.user_contacts(user_id);

CREATE INDEX IF NOT EXISTS idx_user_contacts_value
ON identity.user_contacts(contact_value);

-- ---- session.user_sessions --------------------------------------------
CREATE TABLE IF NOT EXISTS session.user_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    session_token_hash TEXT NOT NULL,
    ip_address VARCHAR(100),
    user_agent TEXT,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS session.device_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    device_identifier VARCHAR(255),
    device_name VARCHAR(255),
    last_seen_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_user_sessions_user
ON session.user_sessions(user_id);

CREATE INDEX IF NOT EXISTS idx_user_sessions_expires
ON session.user_sessions(expires_at);

CREATE INDEX IF NOT EXISTS idx_user_sessions_revoked
ON session.user_sessions(revoked_at);

CREATE INDEX IF NOT EXISTS idx_user_sessions_created
ON session.user_sessions(created_at);

CREATE INDEX IF NOT EXISTS idx_device_sessions_user
ON session.device_sessions(user_id);

CREATE INDEX IF NOT EXISTS idx_device_sessions_identifier
ON session.device_sessions(device_identifier);

-- ---- Authentication -----------------------------------------------------
CREATE TABLE IF NOT EXISTS authentication.credentials (
    user_id UUID PRIMARY KEY,
    password_hash TEXT NOT NULL,
    password_changed_at TIMESTAMPTZ,
    failed_login_attempts INT DEFAULT 0,
    locked_until TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS authentication.refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    refresh_token_hash TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS authentication.login_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID,
    ip_address VARCHAR(100),
    login_status SMALLINT,
    attempted_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS authentication.password_histories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    password_hash TEXT NOT NULL,
    changed_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS authentication.mfa_settings (
    user_id UUID PRIMARY KEY,
    mfa_enabled BOOLEAN DEFAULT FALSE,
    mfa_secret TEXT,
    backup_codes JSONB
);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user
ON authentication.refresh_tokens(user_id);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires
ON authentication.refresh_tokens(expires_at);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_revoked
ON authentication.refresh_tokens(revoked_at);

CREATE INDEX IF NOT EXISTS idx_login_attempts_user
ON authentication.login_attempts(user_id);

CREATE INDEX IF NOT EXISTS idx_login_attempts_ip
ON authentication.login_attempts(ip_address);

CREATE INDEX IF NOT EXISTS idx_login_attempts_attempted
ON authentication.login_attempts(attempted_at);

CREATE INDEX IF NOT EXISTS idx_password_histories_user
ON authentication.password_histories(user_id);

-- ---- Authorization ------------------------------------------------------
CREATE TABLE IF NOT EXISTS auth.roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    role_code VARCHAR(100) NOT NULL,
    role_name VARCHAR(255) NOT NULL,
    is_system_role BOOLEAN DEFAULT FALSE,
    UNIQUE(tenant_id, role_code)
);

CREATE TABLE IF NOT EXISTS auth.permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    permission_code VARCHAR(150) NOT NULL UNIQUE,
    permission_name VARCHAR(255),
    module_name VARCHAR(100)
);

CREATE TABLE IF NOT EXISTS auth.role_permissions (
    role_id UUID NOT NULL,
    permission_id UUID NOT NULL,
    PRIMARY KEY(role_id, permission_id)
);

CREATE TABLE IF NOT EXISTS auth.user_roles (
    user_id UUID NOT NULL,
    role_id UUID NOT NULL,
    assigned_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY(user_id, role_id)
);

CREATE INDEX IF NOT EXISTS idx_roles_tenant
ON auth.roles(tenant_id);

CREATE INDEX IF NOT EXISTS idx_roles_code
ON auth.roles(role_code);

CREATE INDEX IF NOT EXISTS idx_permissions_module
ON auth.permissions(module_name);

CREATE INDEX IF NOT EXISTS idx_role_permissions_permission
ON auth.role_permissions(permission_id);

CREATE INDEX IF NOT EXISTS idx_user_roles_user
ON auth.user_roles(user_id);

CREATE INDEX IF NOT EXISTS idx_user_roles_role
ON auth.user_roles(role_id);

-- ---- Organization -------------------------------------------------------
CREATE TABLE IF NOT EXISTS organization.tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_code VARCHAR(50) NOT NULL UNIQUE,
    tenant_name VARCHAR(255) NOT NULL,
    tenant_status SMALLINT DEFAULT 1,
    subscription_plan VARCHAR(50),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS organization.tenant_users (
    tenant_id UUID NOT NULL,
    user_id UUID NOT NULL,
    joined_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (tenant_id, user_id)
);

CREATE TABLE IF NOT EXISTS organization.departments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    department_name VARCHAR(255) NOT NULL
);

CREATE TABLE IF NOT EXISTS organization.teams (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    department_id UUID,
    team_name VARCHAR(255) NOT NULL
);

CREATE TABLE IF NOT EXISTS organization.warehouse_access (
    user_id UUID NOT NULL,
    warehouse_id UUID NOT NULL,
    access_level SMALLINT DEFAULT 1,
    PRIMARY KEY(user_id, warehouse_id)
);

CREATE INDEX IF NOT EXISTS idx_tenant_users_user
ON organization.tenant_users(user_id);

CREATE INDEX IF NOT EXISTS idx_tenant_users_tenant
ON organization.tenant_users(tenant_id);

CREATE INDEX IF NOT EXISTS idx_departments_tenant
ON organization.departments(tenant_id);

CREATE INDEX IF NOT EXISTS idx_teams_tenant
ON organization.teams(tenant_id);

CREATE INDEX IF NOT EXISTS idx_teams_department
ON organization.teams(department_id);

CREATE INDEX IF NOT EXISTS idx_warehouse_access_user
ON organization.warehouse_access(user_id);

CREATE INDEX IF NOT EXISTS idx_warehouse_access_warehouse
ON organization.warehouse_access(warehouse_id);

-- ---- audit -------------------------------------------------------
CREATE TABLE IF NOT EXISTS audit.audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,
    user_id UUID,
    action_type VARCHAR(100),
    entity_type VARCHAR(100),
    entity_id UUID,
    old_values JSONB,
    new_values JSONB,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS audit.access_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,
    user_id UUID,
    endpoint TEXT,
    http_method VARCHAR(10),
    response_status INT,
    ip_address VARCHAR(100),
    accessed_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_tenant
ON audit.audit_logs(tenant_id);

CREATE INDEX IF NOT EXISTS idx_audit_logs_user
ON audit.audit_logs(user_id);

CREATE INDEX IF NOT EXISTS idx_audit_logs_entity
ON audit.audit_logs(entity_type, entity_id);

CREATE INDEX IF NOT EXISTS idx_audit_logs_created
ON audit.audit_logs(created_at);

CREATE INDEX IF NOT EXISTS idx_audit_logs_tenant_created
ON audit.audit_logs(tenant_id, created_at);

CREATE INDEX IF NOT EXISTS idx_access_logs_tenant
ON audit.access_logs(tenant_id);

CREATE INDEX IF NOT EXISTS idx_access_logs_user
ON audit.access_logs(user_id);

CREATE INDEX IF NOT EXISTS idx_access_logs_status
ON audit.access_logs(response_status);

CREATE INDEX IF NOT EXISTS idx_access_logs_accessed
ON audit.access_logs(accessed_at);

CREATE INDEX IF NOT EXISTS idx_access_logs_tenant_accessed
ON audit.access_logs(tenant_id, accessed_at);

-- ---- security -------------------------------------------------------
CREATE TABLE IF NOT EXISTS security.ip_whitelists (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,
    ip_address VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS security.blocked_ips (
    ip_address VARCHAR(100) PRIMARY KEY,
    blocked_reason TEXT,
    blocked_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS security.suspicious_activities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,
    user_id UUID,
    activity_type VARCHAR(100),
    activity_payload JSONB,
    detected_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ip_whitelists_tenant
ON security.ip_whitelists(tenant_id);

CREATE INDEX IF NOT EXISTS idx_suspicious_activities_user
ON security.suspicious_activities(user_id);

CREATE INDEX IF NOT EXISTS idx_suspicious_activities_detected
ON security.suspicious_activities(detected_at);

-- ---- api -------------------------------------------------------
CREATE TABLE IF NOT EXISTS api.api_clients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,
    client_name VARCHAR(255),
    client_type SMALLINT,
    is_active BOOLEAN DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS api.api_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_id UUID NOT NULL,
    api_key_hash TEXT NOT NULL,
    expires_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS api.api_scopes (
    api_key_id UUID NOT NULL,
    scope_name VARCHAR(100) NOT NULL,
    PRIMARY KEY(api_key_id, scope_name)
);

CREATE INDEX IF NOT EXISTS idx_api_clients_tenant
ON api.api_clients(tenant_id);

CREATE INDEX IF NOT EXISTS idx_api_keys_client
ON api.api_keys(client_id);

CREATE INDEX IF NOT EXISTS idx_api_keys_expires
ON api.api_keys(expires_at);

CREATE INDEX IF NOT EXISTS idx_api_keys_revoked
ON api.api_keys(revoked_at);

CREATE INDEX IF NOT EXISTS idx_api_scopes_scope
ON api.api_scopes(scope_name);