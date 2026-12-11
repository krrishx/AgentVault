-- AgentVault v2.0 Minimal MVP Schema
-- Core tables: users, tasks, task_events, sandbox_refs, audit_events

-- 1. Users Table (Seeded local operator/viewer accounts; no public signup in MVP)
CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(64) PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role VARCHAR(32) NOT NULL DEFAULT 'viewer',
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    CONSTRAINT chk_user_role CHECK (role IN ('operator', 'viewer'))
);

-- 2. Tasks Table (Bounded execution requests and results)
CREATE TABLE IF NOT EXISTS tasks (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    state VARCHAR(32) NOT NULL DEFAULT 'queued',
    runtime_profile VARCHAR(64) NOT NULL,
    fixture VARCHAR(64) NOT NULL,
    resource_profile VARCHAR(64) NOT NULL DEFAULT 'small-v1',
    timeout_seconds INT NOT NULL DEFAULT 30,
    idempotency_key VARCHAR(128),
    exit_code INT,
    reason TEXT NOT NULL DEFAULT '',
    bounded_output TEXT NOT NULL DEFAULT '',
    output_truncated BOOLEAN NOT NULL DEFAULT FALSE,
    correlation_id VARCHAR(64) NOT NULL,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    CONSTRAINT chk_task_state CHECK (
        state IN (
            'queued',
            'provisioning',
            'ready',
            'running',
            'succeeded',
            'failed',
            'timed_out',
            'blocked',
            'cleanup_pending',
            'cleaned',
            'cleanup_failed'
        )
    )
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_tasks_user_idempotency ON tasks(user_id, idempotency_key) WHERE idempotency_key IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_tasks_user_created ON tasks(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_tasks_state ON tasks(state);

-- 3. Task Events Table (Explicit lifecycle state history)
CREATE TABLE IF NOT EXISTS task_events (
    id VARCHAR(64) PRIMARY KEY,
    task_id VARCHAR(64) NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    from_state VARCHAR(32) NOT NULL,
    to_state VARCHAR(32) NOT NULL,
    reason TEXT NOT NULL DEFAULT '',
    correlation_id VARCHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC')
);
CREATE INDEX IF NOT EXISTS idx_task_events_task_created ON task_events(task_id, created_at ASC);

-- 4. Sandbox Refs Table (Kubernetes Agent Sandbox reference & cleanup verification)
CREATE TABLE IF NOT EXISTS sandbox_refs (
    id VARCHAR(64) PRIMARY KEY,
    task_id VARCHAR(64) NOT NULL UNIQUE REFERENCES tasks(id) ON DELETE RESTRICT,
    namespace VARCHAR(128) NOT NULL,
    sandbox_ref VARCHAR(255) NOT NULL,
    runtime_class VARCHAR(64) NOT NULL DEFAULT 'runc',
    cleanup_status VARCHAR(32) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC'),
    cleaned_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_sandbox_refs_cleanup ON sandbox_refs(cleanup_status);

-- 5. Audit Events Table (Append-only security & operator audit log)
CREATE TABLE IF NOT EXISTS audit_events (
    id VARCHAR(64) PRIMARY KEY,
    actor_id VARCHAR(64) NOT NULL,
    task_id VARCHAR(64) REFERENCES tasks(id) ON DELETE SET NULL,
    action VARCHAR(128) NOT NULL,
    outcome VARCHAR(32) NOT NULL,
    correlation_id VARCHAR(64) NOT NULL,
    evidence_ref TEXT NOT NULL DEFAULT '',
    timestamp TIMESTAMPTZ NOT NULL DEFAULT (NOW() AT TIME ZONE 'UTC')
);
CREATE INDEX IF NOT EXISTS idx_audit_events_time ON audit_events(timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_audit_events_task ON audit_events(task_id);
CREATE INDEX IF NOT EXISTS idx_audit_events_correlation ON audit_events(correlation_id);
