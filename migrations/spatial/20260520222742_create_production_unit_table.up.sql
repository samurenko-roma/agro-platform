CREATE TABLE spatial.production_units
(
    id          UUID PRIMARY KEY,
    owner_id    UUID REFERENCES iam.organizations (id) ON DELETE CASCADE,
    parent_id   UUID                     NULL REFERENCES spatial.production_units (id) ON DELETE RESTRICT,
    type        VARCHAR(50)              NOT NULL,
    sequence    INTEGER                  NOT NULL,
    status      VARCHAR(30)              NOT NULL,
    code        TEXT                     NOT NULL,
    area        NUMERIC(12, 6)           NOT NULL DEFAULT 0,
    geometry    geometry(Geometry, 4326) NULL,
    properties  JSONB                    NOT NULL DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ              NOT NULL,
    updated_at  TIMESTAMPTZ              NOT NULL,
    archived_at TIMESTAMPTZ              NULL
);

CREATE INDEX idx_production_units_parent_id ON spatial.production_units (parent_id);
CREATE INDEX idx_production_units_type ON spatial.production_units (type);
CREATE INDEX idx_production_units_status ON spatial.production_units (status);
CREATE INDEX idx_production_units_archived_at ON spatial.production_units (archived_at);
CREATE INDEX idx_production_units_properties ON spatial.production_units USING GIN (properties);

CREATE UNIQUE INDEX ux_production_units_code ON spatial.production_units (owner_id, code);

-- Sequence уникален в рамках (owner, parent, type). Отдельные partial-индексы
-- для root (parent_id IS NULL) и child: в Postgres NULL != NULL в unique-индексе,
-- поэтому без partial root-узлы не защищены.
CREATE UNIQUE INDEX ux_production_units_sequence_child
    ON spatial.production_units (owner_id, parent_id, type, sequence)
    WHERE parent_id IS NOT NULL;

CREATE UNIQUE INDEX ux_production_units_sequence_root
    ON spatial.production_units (owner_id, type, sequence)
    WHERE parent_id IS NULL;