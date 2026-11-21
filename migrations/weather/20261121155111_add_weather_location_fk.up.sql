ALTER TABLE iam.organizations
    ADD COLUMN location    geometry(Point, 4326) NULL,
    ADD COLUMN location_id UUID REFERENCES weather.locations (id) ON DELETE SET NULL;

CREATE INDEX idx_organizations_location_id ON iam.organizations (location_id);
CREATE INDEX idx_organizations_location_geom ON iam.organizations USING GIST (location);

ALTER TABLE spatial.production_units
    ADD COLUMN location    geometry(Point, 4326) NULL,
    ADD COLUMN location_id UUID REFERENCES weather.locations (id) ON DELETE SET NULL;

CREATE INDEX idx_production_units_location_id ON spatial.production_units (location_id);
CREATE INDEX idx_production_units_location_geom ON spatial.production_units USING GIST (location);