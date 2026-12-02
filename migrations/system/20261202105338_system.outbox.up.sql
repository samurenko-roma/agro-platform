CREATE SCHEMA IF NOT EXISTS system;

CREATE TABLE system.outbox
(
    id             UUID PRIMARY KEY,
    event_type     VARCHAR(255) NOT NULL,
    aggregate_id   UUID         NOT NULL,
    payload        JSONB        NOT NULL,
    occurred_at    TIMESTAMPTZ  NOT NULL,

    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    processed_at   TIMESTAMPTZ,
    attempts       INT          NOT NULL DEFAULT 0,
    next_retry_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    last_error     TEXT,
    dead_letter_at TIMESTAMPTZ
);

CREATE INDEX idx_outbox_pending
    ON system.outbox (next_retry_at)
    WHERE processed_at IS NULL AND dead_letter_at IS NULL;

CREATE INDEX idx_outbox_aggregate
    ON system.outbox (aggregate_id, occurred_at DESC);

CREATE INDEX idx_outbox_event_id ON system.outbox (id);