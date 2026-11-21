ALTER TABLE spatial.production_units DROP COLUMN IF EXISTS location_id, DROP COLUMN IF EXISTS location;
ALTER TABLE iam.organizations DROP COLUMN IF EXISTS location_id, DROP COLUMN IF EXISTS location;