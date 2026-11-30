-- Материалы (агрохимия, субстраты, корма, ...)
CREATE TABLE catalog.materials
(
    id          UUID PRIMARY KEY,
    owner_id    UUID        NOT NULL REFERENCES iam.organizations (id) ON DELETE CASCADE,
    type        VARCHAR(30) NOT NULL,
    name        TEXT        NOT NULL,
    brand       TEXT        NULL,
    category    TEXT        NULL,
    profile     JSONB       NOT NULL DEFAULT '{}'::jsonb,
    metadata    JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL,
    archived_at TIMESTAMPTZ NULL
);

CREATE INDEX idx_materials_owner ON catalog.materials (owner_id);
CREATE INDEX idx_materials_type ON catalog.materials (type);
CREATE INDEX idx_materials_name ON catalog.materials (lower(name));
CREATE INDEX idx_materials_archived ON catalog.materials (archived_at);

-- Активы (оборудование, техника, расходники, запчасти)
CREATE TABLE catalog.assets
(
    id          UUID PRIMARY KEY,
    owner_id    UUID        NOT NULL REFERENCES iam.organizations (id) ON DELETE CASCADE,
    type        VARCHAR(30) NOT NULL,
    name        TEXT        NOT NULL,
    brand       TEXT        NULL,
    category    TEXT        NULL,
    profile     JSONB       NOT NULL DEFAULT '{}'::jsonb,
    metadata    JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL,
    archived_at TIMESTAMPTZ NULL
);

CREATE INDEX idx_assets_owner ON catalog.assets (owner_id);
CREATE INDEX idx_assets_type ON catalog.assets (type);
CREATE INDEX idx_assets_name ON catalog.assets (lower(name));
CREATE INDEX idx_assets_archived ON catalog.assets (archived_at);