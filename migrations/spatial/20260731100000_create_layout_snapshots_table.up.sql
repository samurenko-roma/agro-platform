CREATE TABLE spatial.layout_snapshots
(
    id          UUID        PRIMARY KEY,
    owner_id    UUID        NOT NULL REFERENCES iam.organizations (id) ON DELETE CASCADE,
    version     INTEGER     NOT NULL,
    description TEXT        NULL,
    created_by  UUID        NOT NULL,
    units       JSONB       NOT NULL DEFAULT '[]',
    created_at  TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_spatial_layout_snapshots_owner_id ON spatial.layout_snapshots (owner_id);

-- Версии снапшотов одного owner'а не должны повторяться — GetLatest полагается
-- на монотонный ORDER BY version DESC.
CREATE UNIQUE INDEX ux_spatial_layout_snapshots_owner_version
    ON spatial.layout_snapshots (owner_id, version);