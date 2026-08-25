CREATE TABLE IF NOT EXISTS rp_configs (id text primary key, tenant_id text not null, rp_id text not null, version bigint not null);
CREATE TABLE IF NOT EXISTS credentials (id text primary key, tenant_id text not null, user_id text not null, sign_count bigint not null, revoked boolean not null);
CREATE TABLE IF NOT EXISTS audit_events (id text primary key, tenant_id text not null, kind text not null, created_at timestamptz not null);
