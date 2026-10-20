-- ============================================================
-- catalog.cultivated_variants
-- Подсущности культивируемых сущностей:
--   VARIETY → сорт растения
--   BREED   → порода животного
--   STRAIN  → штамм гриба
-- variant_profile — полиморфный JSONB, структура зависит от variant_type.
-- ============================================================

CREATE TABLE catalog.cultivated_variants (
                                             id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                             cultivated_item_id  UUID NOT NULL
                                                 REFERENCES catalog.cultivated_items(id) ON DELETE CASCADE,

    -- Идентификация
                                             name                VARCHAR(255) NOT NULL,
                                             variant_type        VARCHAR(20)  NOT NULL,
                                             breeder             VARCHAR(255),

    -- Полиморфный профиль варианта
                                             variant_profile     JSONB,

    -- Произвольные расширения
                                             metadata            JSONB        NOT NULL DEFAULT '{}'::jsonb,

    -- Мягкое удаление
                                             archived_at         TIMESTAMPTZ,

    -- Аудит
                                             created_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),
                                             updated_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),

    -- Инварианты
                                             CONSTRAINT chk_cultivated_variants_type
                                                 CHECK (variant_type IN ('VARIETY', 'BREED', 'STRAIN')),

                                             CONSTRAINT chk_cultivated_variants_name_not_empty
                                                 CHECK (length(trim(name)) > 0),

                                             CONSTRAINT chk_cultivated_variants_profile_is_object
                                                 CHECK (variant_profile IS NULL OR jsonb_typeof(variant_profile) = 'object'),

                                             CONSTRAINT chk_cultivated_variants_metadata_is_object
                                                 CHECK (jsonb_typeof(metadata) = 'object')
);

-- Уникальность имени варианта в рамках культуры (среди неудалённых)
CREATE UNIQUE INDEX uq_cultivated_variants_name_per_item_active
    ON catalog.cultivated_variants (cultivated_item_id, lower(name))
    WHERE archived_at IS NULL;

-- Быстрый поиск вариантов по культуре
CREATE INDEX idx_cultivated_variants_item
    ON catalog.cultivated_variants (cultivated_item_id)
    WHERE archived_at IS NULL;

-- Фильтр по типу варианта
CREATE INDEX idx_cultivated_variants_type
    ON catalog.cultivated_variants (variant_type)
    WHERE archived_at IS NULL;

-- Полнотекстовый поиск по имени варианта
CREATE INDEX idx_cultivated_variants_name_trgm
    ON catalog.cultivated_variants USING gin (lower(name) gin_trgm_ops)
    WHERE archived_at IS NULL;

-- GIN по variant_profile (например, поиск сортов с days_to_harvest < 90)
CREATE INDEX idx_cultivated_variants_profile
    ON catalog.cultivated_variants USING gin (variant_profile);

-- GIN по metadata
CREATE INDEX idx_cultivated_variants_metadata
    ON catalog.cultivated_variants USING gin (metadata);

-- Триггер updated_at (переиспользуем функцию из миграции 000001)
CREATE TRIGGER trg_cultivated_variants_updated_at
    BEFORE UPDATE ON catalog.cultivated_variants
    FOR EACH ROW
EXECUTE FUNCTION catalog_set_updated_at();
