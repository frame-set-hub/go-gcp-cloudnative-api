CREATE TABLE tasks (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title       VARCHAR(500) NOT NULL,
    description TEXT,
    status      VARCHAR(50) NOT NULL DEFAULT 'todo',
    priority    VARCHAR(20) NOT NULL DEFAULT 'medium',
    due_date    TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tasks_user_id ON tasks (user_id);

CREATE INDEX idx_tasks_user_status_created
    ON tasks (user_id, status, created_at DESC);

CREATE INDEX idx_tasks_active
    ON tasks (user_id, created_at DESC)
    WHERE status != 'done';

CREATE INDEX idx_tasks_user_priority_created
    ON tasks (user_id, priority, created_at DESC);

CREATE INDEX idx_tasks_user_due
    ON tasks (user_id, due_date DESC NULLS LAST);
