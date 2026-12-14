ALTER TABLE cultivation.batches
    ADD COLUMN accumulated_gdd NUMERIC(12,2) NULL,
    ADD COLUMN last_gdd_calc_at TIMESTAMPTZ NULL;