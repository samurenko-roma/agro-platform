CREATE TABLE cultivation.plantings
(
    id                      UUID PRIMARY KEY,
    owner_id                UUID        NOT NULL REFERENCES iam.organizations (id) ON DELETE CASCADE,
    production_unit_id      UUID        NOT NULL REFERENCES spatial.production_units (id) ON DELETE RESTRICT,
    cultivated_item_id      UUID        NOT NULL REFERENCES catalog.cultivated_items (id) ON DELETE RESTRICT,
    cultivated_variant_id   UUID        NULL REFERENCES catalog.cultivated_variants (id) ON DELETE RESTRICT,
    plan_id                 UUID        NULL REFERENCES cultivation.growing_plans (id) ON DELETE SET NULL,

    status                  VARCHAR(30) NOT NULL,

    planted_at              TIMESTAMPTZ NULL,
    expected_harvest_at     TIMESTAMPTZ NULL,
    actual_harvest_at       TIMESTAMPTZ NULL,
    completed_at            TIMESTAMPTZ NULL,

    seeds_count             INT         NULL,
    seeds_weight_g          NUMERIC(12, 3) NULL,
    plant_count             INT         NULL,
    area_m2                 NUMERIC(12, 6) NULL,
    spacing                 JSONB       NULL,

    stages                  JSONB       NOT NULL DEFAULT '[]'::jsonb,

    water_liters            NUMERIC(12, 3) NULL,
    fertilizer_kg           NUMERIC(12, 3) NULL,
    total_cost              NUMERIC(12, 2) NULL,

    harvested_weight_kg     NUMERIC(12, 3) NULL,
    harvested_count         INT         NULL,

    notes                   TEXT        NULL,
    metadata                JSONB       NOT NULL DEFAULT '{}'::jsonb,

    created_at              TIMESTAMPTZ NOT NULL,
    updated_at              TIMESTAMPTZ NOT NULL,
    archived_at             TIMESTAMPTZ NULL
);

CREATE INDEX idx_plantings_owner_id ON cultivation.plantings (owner_id);
CREATE INDEX idx_plantings_unit_id ON cultivation.plantings (production_unit_id);
CREATE INDEX idx_plantings_item_id ON cultivation.plantings (cultivated_item_id);
CREATE INDEX idx_plantings_variant_id ON cultivation.plantings (cultivated_variant_id);
CREATE INDEX idx_plantings_plan_id ON cultivation.plantings (plan_id);
CREATE INDEX idx_plantings_status ON cultivation.plantings (status);
CREATE INDEX idx_plantings_archived_at ON cultivation.plantings (archived_at);
CREATE INDEX idx_plantings_planted_at ON cultivation.plantings (planted_at);
CREATE INDEX idx_plantings_stages ON cultivation.plantings USING GIN (stages);

-- Один unit не может иметь два активных planting одновременно.
-- «Активные» — growing/fruiting/harvesting (planned — можно несколько,
-- completed/failed — история).
CREATE UNIQUE INDEX ux_plantings_unit_active
    ON cultivation.plantings (production_unit_id)
    WHERE status IN ('growing', 'fruiting', 'harvesting')
        AND archived_at IS NULL;