CREATE SCHEMA IF NOT EXISTS inventory;

CREATE TABLE inventory.stock_items (
                                       id             UUID PRIMARY KEY,
                                       owner_id       UUID NOT NULL REFERENCES iam.organizations (id) ON DELETE CASCADE,
                                       name           TEXT NOT NULL,
                                       sku            TEXT NULL,
                                       category       VARCHAR(30) NOT NULL,
                                       kind           VARCHAR(20) NOT NULL,
                                       quantity       NUMERIC(14,3) NOT NULL DEFAULT 0,
                                       unit           VARCHAR(10) NOT NULL,
                                       min_quantity   NUMERIC(14,3) NULL,
                                       unit_cost      NUMERIC(14,2) NULL,
                                       batch_number   TEXT NULL,
                                       expiry_date    DATE NULL,
                                       location       TEXT NULL,
                                       source_bill_id UUID NULL,
                                       source_batch_id UUID NULL,
                                       notes          TEXT NULL,
                                       metadata       JSONB NOT NULL DEFAULT '{}'::jsonb,
                                       created_at     TIMESTAMPTZ NOT NULL,
                                       updated_at     TIMESTAMPTZ NOT NULL,
                                       archived_at    TIMESTAMPTZ NULL
);

CREATE INDEX idx_stock_items_owner ON inventory.stock_items (owner_id);
CREATE INDEX idx_stock_items_category ON inventory.stock_items (category);
CREATE INDEX idx_stock_items_kind ON inventory.stock_items (kind);
CREATE INDEX idx_stock_items_archived ON inventory.stock_items (archived_at);
CREATE INDEX idx_stock_items_source_bill ON inventory.stock_items (source_bill_id);
CREATE INDEX idx_stock_items_source_batch ON inventory.stock_items (source_batch_id);
CREATE INDEX idx_stock_items_name ON inventory.stock_items (lower(name));