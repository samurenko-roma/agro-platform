-- Схема
CREATE SCHEMA IF NOT EXISTS operations;

-- ============================================================
-- operations.tasks — задачи (что делать на грядке)
-- ============================================================
CREATE TABLE operations.tasks
(
    id                    UUID PRIMARY KEY,
    owner_id              UUID           NOT NULL REFERENCES iam.organizations (id) ON DELETE CASCADE,

    -- связи
    batch_id              UUID           NULL REFERENCES cultivation.batches (id) ON DELETE SET NULL,
    production_unit_id    UUID           NULL REFERENCES spatial.production_units (id) ON DELETE SET NULL,

    -- что делать
    title                 VARCHAR(255)   NOT NULL,
    description           TEXT           NULL,
    operation_type        VARCHAR(50)    NOT NULL,

    -- статус/приоритет
    status                VARCHAR(20)    NOT NULL,
    priority              VARCHAR(20)    NOT NULL,

    -- исполнитель
    assignee_id           UUID           NULL REFERENCES iam.users (id) ON DELETE SET NULL,

    -- сроки
    due_date              TIMESTAMPTZ    NULL,
    started_at            TIMESTAMPTZ    NULL,
    completed_at          TIMESTAMPTZ    NULL,

    -- план (что ожидалось) и факт (что сделали)
    payload               JSONB          NOT NULL DEFAULT '{}'::jsonb,
    actual                JSONB          NOT NULL DEFAULT '{}'::jsonb,

    metadata              JSONB          NOT NULL DEFAULT '{}'::jsonb,

    created_at            TIMESTAMPTZ    NOT NULL,
    updated_at            TIMESTAMPTZ    NOT NULL,
    archived_at           TIMESTAMPTZ    NULL
);

-- Индексы: списки, фильтры, «мои задачи на день»
CREATE INDEX idx_tasks_owner_status_due
    ON operations.tasks (owner_id, status, due_date);
CREATE INDEX idx_tasks_owner_assignee_status
    ON operations.tasks (owner_id, assignee_id, status);
CREATE INDEX idx_tasks_owner_batch
    ON operations.tasks (owner_id, batch_id);
CREATE INDEX idx_tasks_owner_unit
    ON operations.tasks (owner_id, production_unit_id);
CREATE INDEX idx_tasks_archived_at
    ON operations.tasks (archived_at);
CREATE INDEX idx_tasks_metadata
    ON operations.tasks USING GIN (metadata);

-- ============================================================
-- operations.operation_events — журнал операций (факт)
-- ============================================================
CREATE TABLE operations.operation_events
(
    id                    UUID PRIMARY KEY,
    owner_id              UUID           NOT NULL REFERENCES iam.organizations (id) ON DELETE CASCADE,

    task_id               UUID           NULL REFERENCES operations.tasks (id) ON DELETE SET NULL,
    batch_id              UUID           NULL REFERENCES cultivation.batches (id) ON DELETE SET NULL,
    production_unit_id    UUID           NULL REFERENCES spatial.production_units (id) ON DELETE SET NULL,
    harvest_batch_id      UUID           NULL,
    yield_batch_id        UUID           NULL,

    operation_type        VARCHAR(50)    NOT NULL,

    performed_by          UUID           NULL REFERENCES iam.users (id) ON DELETE SET NULL,
    occurred_at           TIMESTAMPTZ    NOT NULL,

    payload               JSONB          NOT NULL DEFAULT '{}'::jsonb,
    metadata              JSONB          NOT NULL DEFAULT '{}'::jsonb,

    created_at            TIMESTAMPTZ    NOT NULL
);

-- Индексы: таймлайн, фильтры
CREATE INDEX idx_operation_events_owner_occurred
    ON operations.operation_events (owner_id, occurred_at DESC);
CREATE INDEX idx_operation_events_owner_batch
    ON operations.operation_events (owner_id, batch_id);
CREATE INDEX idx_operation_events_owner_unit
    ON operations.operation_events (owner_id, production_unit_id);
CREATE INDEX idx_operation_events_owner_type
    ON operations.operation_events (owner_id, operation_type);
CREATE INDEX idx_operation_events_task
    ON operations.operation_events (task_id);

-- ============================================================
-- operations.timeline_items — проекция таймлайна
-- ============================================================
CREATE TABLE operations.timeline_items
(
    id                    UUID PRIMARY KEY,
    owner_id              UUID           NOT NULL REFERENCES iam.organizations (id) ON DELETE CASCADE,

    batch_id              UUID           NULL REFERENCES cultivation.batches (id) ON DELETE CASCADE,
    production_unit_id    UUID           NULL REFERENCES spatial.production_units (id) ON DELETE CASCADE,

    source_type           VARCHAR(30)    NOT NULL,  -- TASK | OPERATION | HARVEST | YIELD | TELEMETRY | ALERT | AUTOMATION
    source_id             UUID           NOT NULL,  -- id из source (task_id, operation_id, ...)

    title                 VARCHAR(255)   NOT NULL,
    description           TEXT           NULL,
    payload               JSONB          NOT NULL DEFAULT '{}'::jsonb,

    occurred_at           TIMESTAMPTZ    NOT NULL,
    created_at            TIMESTAMPTZ    NOT NULL
);

-- Индексы: лента по batch/unit, курсорная пагинация по occurred_at
CREATE INDEX idx_timeline_items_owner_occurred
    ON operations.timeline_items (owner_id, occurred_at DESC);
CREATE INDEX idx_timeline_items_owner_batch
    ON operations.timeline_items (owner_id, batch_id, occurred_at DESC);
CREATE INDEX idx_timeline_items_owner_unit
    ON operations.timeline_items (owner_id, production_unit_id, occurred_at DESC);
CREATE INDEX idx_timeline_items_source
    ON operations.timeline_items (source_type, source_id);

-- Дедупликация: один source_id — одна запись в таймлайне (идемпотентность)
CREATE UNIQUE INDEX ux_timeline_items_source
    ON operations.timeline_items (source_type, source_id);