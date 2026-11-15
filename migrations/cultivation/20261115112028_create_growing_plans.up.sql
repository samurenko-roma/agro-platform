-- 20261115_100000_create_growing_plans_table.up.sql
CREATE SCHEMA IF NOT EXISTS cultivation;

CREATE TABLE cultivation.growing_plans
(
    id                      UUID PRIMARY KEY,
    owner_id                UUID        NOT NULL REFERENCES iam.organizations (id) ON DELETE CASCADE,
    cultivated_item_id      UUID        NOT NULL REFERENCES catalog.cultivated_items (id) ON DELETE RESTRICT,
    cultivated_variant_id   UUID        NULL REFERENCES catalog.cultivated_variants (id) ON DELETE RESTRICT,
    name                    TEXT        NOT NULL,
    description             TEXT        NULL,
    stages                  JSONB       NOT NULL DEFAULT '[]'::jsonb,
    estimated_duration_days INTEGER     NULL,
    estimated_cost          NUMERIC(12, 2) NULL,
    metadata                JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at              TIMESTAMPTZ NOT NULL,
    updated_at              TIMESTAMPTZ NOT NULL,
    archived_at             TIMESTAMPTZ NULL
);

CREATE INDEX idx_growing_plans_owner_id ON cultivation.growing_plans (owner_id);
CREATE INDEX idx_growing_plans_item_id ON cultivation.growing_plans (cultivated_item_id);
CREATE INDEX idx_growing_plans_variant_id ON cultivation.growing_plans (cultivated_variant_id);
CREATE INDEX idx_growing_plans_archived_at ON cultivation.growing_plans (archived_at);
CREATE INDEX idx_growing_plans_stages ON cultivation.growing_plans USING GIN (stages);

-- Один план не должен дублироваться по имени в рамках item+variant у owner'а.
CREATE UNIQUE INDEX ux_growing_plans_owner_item_variant_name
    ON cultivation.growing_plans (
                                  owner_id,
                                  cultivated_item_id,
                                  COALESCE(cultivated_variant_id, '00000000-0000-0000-0000-000000000000'::uuid),
                                  lower(name)
        )
    WHERE archived_at IS NULL;