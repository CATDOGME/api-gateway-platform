-- =========================================================
-- api-gateway-platform (optimized dev schema)
-- MySQL InnoDB / utf8mb4
-- =========================================================
SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ---------- tenants ----------
CREATE TABLE IF NOT EXISTS tenants (
id           BIGINT PRIMARY KEY AUTO_INCREMENT,
name         VARCHAR(128) NOT NULL,
description  TEXT NULL,
external_key VARCHAR(128) NULL,
enabled      TINYINT(1) NOT NULL DEFAULT 1,
version      BIGINT NOT NULL DEFAULT 1,
created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
updated_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
UNIQUE KEY uk_tenants_name (name),
KEY idx_tenants_enabled (enabled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ---------- api_keys (production grade) ----------
CREATE TABLE IF NOT EXISTS api_keys (
id           BIGINT PRIMARY KEY AUTO_INCREMENT,
tenant_id    BIGINT NOT NULL,
name         VARCHAR(128) NOT NULL,
note         TEXT NULL,
status       ENUM('active','disabled','revoked') NOT NULL DEFAULT 'active',
key_hash     CHAR(64) NOT NULL,
key_prefix   CHAR(12) NOT NULL,
hash_algo    VARCHAR(16) NOT NULL DEFAULT 'SHA256',
meta_json    JSON NULL,
scopes_json  JSON NULL,
expires_at   DATETIME NULL,
revoked_at   DATETIME NULL,
revoked_reason VARCHAR(256) NULL,
last_used_at DATETIME NULL,
last_used_ip VARBINARY(16) NULL,
rotated_from_key_id BIGINT NULL,
version      BIGINT NOT NULL DEFAULT 1,
created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
updated_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
UNIQUE KEY uk_api_keys_key_hash (key_hash),
UNIQUE KEY uk_api_keys_tenant_name (tenant_id, name),
KEY idx_api_keys_tenant (tenant_id),
KEY idx_api_keys_tenant_status (tenant_id, status),
KEY idx_api_keys_tenant_status_exp (tenant_id, status, expires_at),
KEY idx_api_keys_tenant_last_used (tenant_id, last_used_at),
KEY idx_api_keys_prefix (tenant_id, key_prefix),
KEY idx_api_keys_rotated_from (rotated_from_key_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ---------- routes ----------
CREATE TABLE IF NOT EXISTS routes (
id             BIGINT PRIMARY KEY AUTO_INCREMENT,
tenant_id      BIGINT NOT NULL,
name           VARCHAR(128) NOT NULL,
method         VARCHAR(16) NOT NULL,
path_prefix    VARCHAR(512) NOT NULL,
upstream_url   VARCHAR(1024) NOT NULL,

quota_window   VARCHAR(16) NULL,
daily_quota    BIGINT UNSIGNED NULL,
qps            INT UNSIGNED NULL,
burst          INT UNSIGNED NULL,

enabled        TINYINT(1) NOT NULL DEFAULT 1,
meta_json      LONGTEXT NULL,

created_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
updated_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

UNIQUE KEY uk_routes (tenant_id, method, path_prefix),
KEY idx_routes_tenant_enabled (tenant_id, enabled),
KEY idx_routes_tenant_path_prefix (tenant_id, path_prefix(191)),

CONSTRAINT fk_routes_tenant
FOREIGN KEY (tenant_id) REFERENCES tenants(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ---------- acl_rules ----------
CREATE TABLE IF NOT EXISTS acl_rules (
id         BIGINT PRIMARY KEY AUTO_INCREMENT,
tenant_id  BIGINT NOT NULL,
key_id     BIGINT NOT NULL DEFAULT 0,
method     VARCHAR(16) NOT NULL,
path       VARCHAR(512) NOT NULL,
allow      TINYINT(1) NOT NULL,
version    BIGINT NOT NULL DEFAULT 1,
created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
UNIQUE KEY uk_acl (tenant_id, key_id, method, path),
KEY idx_acl_tenant (tenant_id),
KEY idx_acl_tenant_key (tenant_id, key_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;


-- ---------- policy_versions ----------
CREATE TABLE IF NOT EXISTS policy_versions (
id         BIGINT PRIMARY KEY AUTO_INCREMENT,
tenant_id  BIGINT NOT NULL,
version    BIGINT NOT NULL,             -- business version number (monotonic per tenant)
comment    TEXT NULL,
actor      VARCHAR(128) NULL,
created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
UNIQUE KEY uk_policy_versions (tenant_id, version),
KEY idx_pv_tenant (tenant_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ---------- policy_snapshots ----------
-- NOTE: "version" here is the SAME as policy_versions.version (business version number)
CREATE TABLE IF NOT EXISTS policy_snapshots (
id         BIGINT PRIMARY KEY AUTO_INCREMENT,
tenant_id  BIGINT NOT NULL,
version    BIGINT NOT NULL,
blob_json  LONGTEXT NOT NULL,
blob_hash  CHAR(64) NULL,               -- sha256(blob_json)
created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
UNIQUE KEY uk_ps (tenant_id, version),
KEY idx_ps_tenant (tenant_id),
KEY idx_ps_tenant_version (tenant_id, version),
KEY idx_ps_hash (blob_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;


------------ feature_flags ----------
CREATE TABLE IF NOT EXISTS feature_flags (
id         BIGINT PRIMARY KEY AUTO_INCREMENT,
tenant_id  BIGINT NOT NULL,
flag_key   VARCHAR(128) NOT NULL,
enabled    TINYINT(1) NOT NULL DEFAULT 0,
rules_json LONGTEXT NULL,
created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
UNIQUE KEY uk_ff (tenant_id, flag_key),
KEY idx_ff_tenant_enabled (tenant_id, enabled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;


-- ---------- audit_events ----------
CREATE TABLE IF NOT EXISTS audit_events (
id         BIGINT PRIMARY KEY AUTO_INCREMENT,
tenant_id  BIGINT NOT NULL,
key_id     BIGINT NOT NULL DEFAULT 0,
route_id   BIGINT NOT NULL DEFAULT 0,
method     VARCHAR(16) NOT NULL,
path       VARCHAR(1024) NOT NULL,
status     INT NOT NULL,
latency_ms BIGINT NOT NULL,
request_id VARCHAR(128) NULL,
ip         VARCHAR(64) NULL,
user_agent VARCHAR(512) NULL,
created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
extra_json LONGTEXT NULL,
KEY idx_ae_tenant_created_at (tenant_id, created_at),
KEY idx_ae_key_created_at (key_id, created_at),
KEY idx_ae_route_created_at (route_id, created_at),
KEY idx_ae_tenant_rid (tenant_id, request_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;


-- ---------- admin_users ----------
CREATE TABLE IF NOT EXISTS admin_users (
id            BIGINT PRIMARY KEY AUTO_INCREMENT,
username      VARCHAR(128) NOT NULL,
password_hash VARCHAR(255) NOT NULL,
status        VARCHAR(32) NOT NULL,
roles_json    LONGTEXT NULL,
created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
updated_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
UNIQUE KEY uk_admin_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ---------- RBAC ----------
CREATE TABLE IF NOT EXISTS rbac_user_roles (
user_id   BIGINT NOT NULL,
role_name VARCHAR(128) NOT NULL,
PRIMARY KEY (user_id, role_name),
KEY idx_rur_role_user (role_name, user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS rbac_role_perms (
role_name VARCHAR(128) NOT NULL,
perm      VARCHAR(128) NOT NULL,
PRIMARY KEY (role_name, perm),
KEY idx_rrp_perm_role (perm, role_name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;


-- Usage:
-- docker exec -i apigw-mysql mysql -uapigw -papigwpass api_gateway < migrate/000_dev_schema.sql
