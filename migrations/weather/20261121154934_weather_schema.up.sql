CREATE SCHEMA IF NOT EXISTS weather;

-- Ячейки (квадраты) погоды. Одна запись на квадрат CellSize (0.1°).
-- cell_lat/cell_lon — generated из cell (ST_Y/ST_X), для B-tree UNIQUE.
CREATE TABLE weather.locations
(
    id         UUID PRIMARY KEY,
    cell       geometry(Point, 4326) NOT NULL,
    cell_lat   NUMERIC(9, 6) GENERATED ALWAYS AS (ST_Y(cell)) STORED,
    cell_lon   NUMERIC(9, 6) GENERATED ALWAYS AS (ST_X(cell)) STORED,
    created_at TIMESTAMPTZ           NOT NULL,
    updated_at TIMESTAMPTZ           NOT NULL
);

-- Уникальность ячейки: B-tree (быстро, надёжно).
CREATE UNIQUE INDEX ux_weather_locations_cell
    ON weather.locations (cell_lat, cell_lon);

-- GiST на geometry (для будущих геометрических запросов: ST_DWithin и т.п.).
CREATE INDEX idx_weather_locations_geom
    ON weather.locations USING GIST (cell);

-- Записи погоды, привязанные к ячейке.
CREATE TABLE weather.records
(
    id          UUID PRIMARY KEY,
    location_id UUID        NOT NULL REFERENCES weather.locations (id) ON DELETE CASCADE,
    source      VARCHAR(30) NOT NULL, -- OPEN_METEO, SENSOR, CUSTOM
    kind        VARCHAR(20) NOT NULL, -- CURRENT, FORECAST, HISTORICAL
    recorded_at TIMESTAMPTZ NOT NULL, -- время наблюдения / прогноза
    forecast_at TIMESTAMPTZ NULL,     -- когда был сделан прогноз (для FORECAST)
    data        JSONB       NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX ux_weather_records_location_kind_time
    ON weather.records (location_id, source, kind, recorded_at);
CREATE INDEX idx_weather_records_location ON weather.records (location_id);
CREATE INDEX idx_weather_records_kind ON weather.records (kind, recorded_at);