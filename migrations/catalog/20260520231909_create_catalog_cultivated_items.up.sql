-- ============================================================
-- catalog.cultivated_items
-- Справочник культивируемых сущностей: растения, грибы, животные.
-- growing_profile — полиморфный JSONB, структура зависит от kind:
--   PLANT    → { "agronomy": { ... } }
--   MUSHROOM → { "mycology": { ... } }
--   ANIMAL   → { "husbandry": { ... } }
-- ============================================================
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE SCHEMA IF NOT EXISTS catalog;

CREATE TABLE catalog.cultivated_items (
                                          id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Идентификация
                                          name            VARCHAR(255) NOT NULL,
                                          latin_name      VARCHAR(255),
                                          kind            VARCHAR(20)  NOT NULL,
                                          category        VARCHAR(50)  NOT NULL,
                                          family          VARCHAR(100) NOT NULL,
                                          description     TEXT,

    -- Полиморфный профиль выращивания
                                          growing_profile JSONB,

    -- Произвольные расширения (теги, источники, служебные пометки)
                                          metadata        JSONB        NOT NULL DEFAULT '{}'::jsonb,

    -- Мягкое удаление
                                          archived_at     TIMESTAMPTZ,

    -- Аудит
                                          created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
                                          updated_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),

    -- Инварианты
                                          CONSTRAINT chk_cultivated_items_kind
                                              CHECK (kind IN ('PLANT', 'MUSHROOM', 'ANIMAL')),

                                          CONSTRAINT chk_cultivated_items_category
                                              CHECK (category IN (
                                                                'VEGETABLE', 'FRUIT', 'BERRY', 'LEAFY', 'ROOT', 'CEREAL', 'LEGUME', 'HERB', 'MICROGREEN', 'FLOWER', 'TREE', 'INDUSTRIAL', 'FODDER',
                                                                'CATTLE', 'POULTRY','RABBIT','SHEEP','PIG','BEE','FISH',
                                                                'EDIBLE', 'MEDICINAL', 'MUSHROOM', 'LIVESTOCK'
                                                  )),


                                          CONSTRAINT chk_cultivated_items_name_not_empty
                                              CHECK (length(trim(name)) > 0),

    -- growing_profile должен быть объектом, не массивом/скаляром
                                          CONSTRAINT chk_cultivated_items_growing_profile_is_object
                                              CHECK (growing_profile IS NULL OR jsonb_typeof(growing_profile) = 'object'),

    -- metadata должен быть объектом
                                          CONSTRAINT chk_cultivated_items_metadata_is_object
                                              CHECK (jsonb_typeof(metadata) = 'object')
);

-- Уникальность имени среди неудалённых записей
CREATE UNIQUE INDEX uq_cultivated_items_name_active
    ON catalog.cultivated_items (lower(name))
    WHERE archived_at IS NULL;

-- Поиск по kind (часто фильтруем растения/грибы/животных)
CREATE INDEX idx_cultivated_items_kind
    ON catalog.cultivated_items (kind)
    WHERE archived_at IS NULL;

-- Поиск по категории
CREATE INDEX idx_cultivated_items_category
    ON catalog.cultivated_items (category)
    WHERE archived_at IS NULL;

-- Поиск по семейству (для агрономических группировок)
CREATE INDEX idx_cultivated_items_family
    ON catalog.cultivated_items (family)
    WHERE archived_at IS NULL;

-- Полнотекстовый поиск по имени (для автокомплита)
CREATE INDEX idx_cultivated_items_name_trgm
    ON catalog.cultivated_items USING gin (lower(name) gin_trgm_ops)
    WHERE archived_at IS NULL;

-- GIN-индекс по growing_profile: позволяет запрашивать
-- WHERE growing_profile @> '{"agronomy":{"ThermalRequirements":{"BaseTemperature":13}}}'
CREATE INDEX idx_cultivated_items_growing_profile
    ON catalog.cultivated_items USING gin (growing_profile);

-- GIN-индекс по metadata
CREATE INDEX idx_cultivated_items_metadata
    ON catalog.cultivated_items USING gin (metadata);

-- Триггер обновления updated_at
CREATE OR REPLACE FUNCTION catalog_set_updated_at()
    RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_cultivated_items_updated_at
    BEFORE UPDATE ON catalog.cultivated_items
    FOR EACH ROW
EXECUTE FUNCTION catalog_set_updated_at();