ALTER TABLE cultivation.batches
    DROP COLUMN IF EXISTS accumulated_gdd,
    DROP COLUMN IF EXISTS last_gdd_calc_at;