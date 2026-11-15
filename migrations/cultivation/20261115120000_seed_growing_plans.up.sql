-- Seeds: планы выращивания (томаты, огурцы, гидропоника). Dev/test.
-- owner_id — первая активная организация. Если нет — пропускаем.

DO $$
    DECLARE
        v_owner_id UUID;
        v_tomato_id UUID;
        v_cucumber_id UUID;
    BEGIN
        SELECT id INTO v_owner_id FROM iam.organizations
        WHERE is_active = true ORDER BY created_at LIMIT 1;
        IF v_owner_id IS NULL THEN
            RAISE NOTICE 'seed_growing_plans: no active organization, skip';
            RETURN;
        END IF;

        SELECT id INTO v_tomato_id FROM catalog.cultivated_items
        WHERE name = 'Томат' AND archived_at IS NULL LIMIT 1;
        SELECT id INTO v_cucumber_id FROM catalog.cultivated_items
        WHERE name = 'Огурец' AND archived_at IS NULL LIMIT 1;

        -- =====================================================================
        -- ПЛАН 1: Огурец — открытый грунт, прямой посев
        -- От всходов до сбора 40–45 дней, сбор ~30 дней. Итого ~75 дней.
        -- =====================================================================
        IF v_cucumber_id IS NOT NULL THEN
            INSERT INTO cultivation.growing_plans (
                id, owner_id, cultivated_item_id, cultivated_variant_id,
                name, description, stages, estimated_duration_days, estimated_cost,
                metadata, created_at, updated_at, archived_at
            ) VALUES (
                         gen_random_uuid(), v_owner_id, v_cucumber_id, NULL,
                         'Огурец — открытый грунт, прямой посев',
                         'Посев в грунт при +15°C. Всходы через 5–7 дней, плодоношение через 40–45 дней. Сбор ~30 дней. Схема 10–15 см в ряду.',
                         '[
                           {
                             "id": "s1", "order": 1, "type": "PREPARATION", "name": "Подготовка почвы",
                             "description": "Перекопка и внесение удобрений за 1–3 дня до посева",
                             "offsetDays": 0, "durationDays": 2,
                             "operations": [
                               {"id": "o1", "name": "Перекопать", "resources": []},
                               {"id": "o2", "name": "Внести перегной", "resources": [{"type": "SOIL_AMENDMENT", "name": "Перегной", "amount": 5, "unit": "кг", "perArea": true}]},
                               {"id": "o3", "name": "Внести комплексное удобрение", "resources": [{"type": "FERTILIZER", "name": "Нитрофоска", "amount": 30, "unit": "г", "perArea": true}]}
                             ]
                           },
                           {
                             "id": "s2", "order": 2, "type": "PLANTING", "name": "Посев в грунт",
                             "description": "Глубина 1.5–2 см, по 2 семени в лунку, расстояние 10–15 см. Укрыть спанбондом.",
                             "offsetDays": 2, "durationDays": 1,
                             "operations": [
                               {"id": "o4", "name": "Посеять", "resources": [{"type": "SEED", "name": "Семена огурца", "amount": 0.15, "unit": "г", "perArea": true}]},
                               {"id": "o5", "name": "Укрыть спанбондом", "resources": []}
                             ]
                           },
                           {
                             "id": "s3", "order": 3, "type": "CARE", "name": "Рост и уход",
                             "description": "Полив каждые 3–4 дня, подкормка каждые 10–14 дней. От всходов до плодоношения 40–45 дней.",
                             "offsetDays": 3, "durationDays": 42,
                             "operations": [
                               {"id": "o6", "name": "Полить", "recurrence": {"everyDays": 4}, "resources": [{"type": "WATER", "name": "Вода", "amount": 5, "unit": "л", "perArea": true}]},
                               {"id": "o7", "name": "Подкормить", "recurrence": {"everyDays": 12}, "resources": [{"type": "FERTILIZER", "name": "Комплексное удобрение", "amount": 20, "unit": "г", "perArea": true}]},
                               {"id": "o8", "name": "Снять укрытие", "description": "После установления стабильного тепла",  "resources": []}
                             ]
                           },
                           {
                             "id": "s4", "order": 4, "type": "HARVEST", "name": "Сбор урожая",
                             "description": "Сбор каждые 2–3 дня, ~30 дней",
                             "offsetDays": 45, "durationDays": 30,
                             "operations": [
                               {"id": "o9", "name": "Собрать", "recurrence": {"everyDays": 3},  "resources": []}
                             ]
                           }
                         ]'::jsonb,
                         75, NULL,
                         '{"source": "seed", "variant": "cucumber_open_direct"}'::jsonb,
                         now(), now(), NULL
                     );
        END IF;

        -- =====================================================================
        -- ПЛАН 2: Огурец — открытый грунт, через рассаду
        -- Рассада 20–25 дней, после высадки до сбора 30–35 дней, сбор ~30 дней.
        -- =====================================================================
        IF v_cucumber_id IS NOT NULL THEN
            INSERT INTO cultivation.growing_plans (
                id, owner_id, cultivated_item_id, cultivated_variant_id,
                name, description, stages, estimated_duration_days, estimated_cost,
                metadata, created_at, updated_at, archived_at
            ) VALUES (
                         gen_random_uuid(), v_owner_id, v_cucumber_id, NULL,
                         'Огурец — открытый грунт, через рассаду',
                         'Рассада 20–25 дней, высадка при +15°C. От высадки до сбора ~30–35 дней, сбор ~30 дней.',
                         '[
                           {
                             "id": "s1", "order": 1, "type": "PLANTING", "name": "Посев на рассаду",
                             "description": "Стаканчики, глубина 1.5–2 см, +25–28°C. Всходы через 5–7 дней.",
                             "offsetDays": 0, "durationDays": 1,
                             "operations": [
                               {"id": "o1", "name": "Посеять в стаканчики", "resources": [{"type": "SEED", "name": "Семена огурца", "amount": 0.15, "unit": "г", "perArea": true}]}
                             ]
                           },
                           {
                             "id": "s2", "order": 2, "type": "CARE", "name": "Уход за рассадой",
                             "description": "20–25 дней. Полив по мере необходимости, закаливание за 7 дней.",
                             "offsetDays": 1, "durationDays": 22,
                             "operations": [
                               {"id": "o2", "name": "Полить", "recurrence": {"everyDays": 2}, "resources": [{"type": "WATER", "name": "Вода", "amount": 0.3, "unit": "л", "perArea": false}]},
                               {"id": "o3", "name": "Закалить", "description": "За 7 дней до высадки",  "resources": []}
                             ]
                           },
                           {
                             "id": "s3", "order": 3, "type": "PREPARATION", "name": "Подготовка почвы",
                             "description": "Перекопка, перегной, комплексное удобрение",
                             "offsetDays": 22, "durationDays": 2,
                             "operations": [
                               {"id": "o4", "name": "Перекопать",  "resources": []},
                               {"id": "o5", "name": "Внести перегной", "resources": [{"type": "SOIL_AMENDMENT", "name": "Перегной", "amount": 5, "unit": "кг", "perArea": true}] }
                             ]
                           },
                           {
                             "id": "s4", "order": 4, "type": "PLANTING", "name": "Высадка рассады",
                             "description": "Почва +15°C, не заглублять корневую шейку. Схема 10–15 см.",
                             "offsetDays": 24, "durationDays": 1,
                             "operations": [
                               {"id": "o6", "name": "Высадить",  "resources": []}
                             ]
                           },
                           {
                             "id": "s5", "order": 5, "type": "CARE", "name": "Рост и уход",
                             "description": "Полив каждые 3–4 дня, подкормка каждые 10–14 дней. До сбора ~30–35 дней.",
                             "offsetDays": 25, "durationDays": 32,
                             "operations": [
                               {"id": "o7", "name": "Полить", "recurrence": {"everyDays": 4}, "resources": [{"type": "WATER", "name": "Вода", "amount": 5, "unit": "л", "perArea": true}] },
                               {"id": "o8", "name": "Подкормить", "recurrence": {"everyDays": 12}, "resources": [{"type": "FERTILIZER", "name": "Комплексное удобрение", "amount": 20, "unit": "г", "perArea": true}] }
                             ]
                           },
                           {
                             "id": "s6", "order": 6, "type": "HARVEST", "name": "Сбор урожая",
                             "offsetDays": 57, "durationDays": 30,
                             "operations": [
                               {"id": "o9", "name": "Собрать", "recurrence": {"everyDays": 3},  "resources": []}
                             ]
                           }
                         ]'::jsonb,
                         87, NULL,
                         '{"source": "seed", "variant": "cucumber_open_seedling"}'::jsonb,
                         now(), now(), NULL
                     );
        END IF;

        -- =====================================================================
        -- ПЛАН 3: Томат — открытый грунт, через рассаду (детерминантный)
        -- Рассада 45–50 дней (с пикировкой), после высадки до сбора ~50–60 дней.
        -- =====================================================================
        IF v_tomato_id IS NOT NULL THEN
            INSERT INTO cultivation.growing_plans (
                id, owner_id, cultivated_item_id, cultivated_variant_id,
                name, description, stages, estimated_duration_days, estimated_cost,
                metadata, created_at, updated_at, archived_at
            ) VALUES (
                         gen_random_uuid(), v_owner_id, v_tomato_id, NULL,
                         'Томат — открытый грунт, через рассаду (детерминантный)',
                         'Рассада 45–50 дней с пикировкой. Высадка при +15°C. Схема 50×30–40 см. Без пасынкования.',
                         '[
                           {
                             "id": "s1", "order": 1, "type": "PLANTING", "name": "Посев на рассаду",
                             "description": "Глубина 1.5–2 см, +24–26°C до всходов, затем +18–20°C",
                             "offsetDays": 0, "durationDays": 1,
                             "operations": [
                               {"id": "o1", "name": "Посеять", "resources": [{"type": "SEED", "name": "Семена томата", "amount": 0.05, "unit": "г", "perArea": true}]}
                             ]
                           },
                           {
                             "id": "s2", "order": 2, "type": "CARE", "name": "Пикировка",
                             "description": "В фазе 1–2 настоящих листьев, горшочки 8–10 см, заглубить до семядолей",
                             "offsetDays": 21, "durationDays": 1,
                             "operations": [
                               {"id": "o2", "name": "Пикировать",  "resources": []}
                             ]
                           },
                           {
                             "id": "s3", "order": 3, "type": "CARE", "name": "Уход за рассадой",
                             "description": "До 45–50 дней от посева. Полив умеренный, подкормка каждые 14 дней, закаливание за 10–14 дней.",
                             "offsetDays": 22, "durationDays": 25,
                             "operations": [
                               {"id": "o3", "name": "Полить", "recurrence": {"everyDays": 3}, "resources": [{"type": "WATER", "name": "Вода", "amount": 0.5, "unit": "л", "perArea": false}] },
                               {"id": "o4", "name": "Подкормить", "recurrence": {"everyDays": 14}, "resources": [{"type": "FERTILIZER", "name": "Комплексное удобрение", "amount": 2, "unit": "г", "perArea": false}]},
                               {"id": "o5", "name": "Закалить",  "resources": []}
                             ]
                           },
                           {
                             "id": "s4", "order": 4, "type": "PREPARATION", "name": "Подготовка почвы",
                             "description": "Перекопка, перегной, зола и суперфосфат в лунки",
                             "offsetDays": 47, "durationDays": 3,
                             "operations": [
                               {"id": "o6", "name": "Перекопать",  "resources": []},
                               {"id": "o7", "name": "Внести перегной", "resources": [{"type": "SOIL_AMENDMENT", "name": "Перегной", "amount": 4.5, "unit": "кг", "perArea": true}] },
                               {"id": "o8", "name": "Внести золу и суперфосфат", "resources": [{"type": "SOIL_AMENDMENT", "name": "Зола", "amount": 20, "unit": "г", "perArea": true}, {"type": "FERTILIZER", "name": "Суперфосфат", "amount": 20, "unit": "г", "perArea": true}] }
                             ]
                           },
                           {
                             "id": "s5", "order": 5, "type": "PLANTING", "name": "Высадка рассады",
                             "description": "Почва +15°C, заглубить до первых настоящих листьев",
                             "offsetDays": 50, "durationDays": 1,
                             "operations": [
                               {"id": "o9", "name": "Высадить",  "resources": []}
                             ]
                           },
                           {
                             "id": "s6", "order": 6, "type": "CARE", "name": "Рост и уход",
                             "description": "Полив раз в неделю (7–10 л/м²), подкормка через 2 недели после высадки, далее каждые 10–14 дней. До сбора ~50–60 дней.",
                             "offsetDays": 51, "durationDays": 55,
                             "operations": [
                               {"id": "o10", "name": "Полить", "recurrence": {"everyDays": 7}, "resources": [{"type": "WATER", "name": "Вода", "amount": 8, "unit": "л", "perArea": true}] },
                               {"id": "o11", "name": "Подкормить", "recurrence": {"everyDays": 12, "maxTimes": 4}, "resources": [{"type": "FERTILIZER", "name": "Комплексное удобрение", "amount": 25, "unit": "г", "perArea": true}] }
                             ]
                           },
                           {
                             "id": "s7", "order": 7, "type": "HARVEST", "name": "Сбор урожая",
                             "description": "По мере созревания, каждые 2–3 дня, ~40 дней",
                             "offsetDays": 106, "durationDays": 40,
                             "operations": [
                               {"id": "o12", "name": "Собрать", "recurrence": {"everyDays": 3},  "resources": []}
                             ]
                           }
                         ]'::jsonb,
                         146, NULL,
                         '{"source": "seed", "variant": "tomato_open_seedling_det"}'::jsonb,
                         now(), now(), NULL
                     );
        END IF;

        -- =====================================================================
        -- ПЛАН 4: Томат — теплица, через рассаду (индетерминантный)
        -- Рассада 50–55 дней (досветка, ЕС-контроль), высадка, сбор с пасынкованием.
        -- =====================================================================
        IF v_tomato_id IS NOT NULL THEN
            INSERT INTO cultivation.growing_plans (
                id, owner_id, cultivated_item_id, cultivated_variant_id,
                name, description, stages, estimated_duration_days, estimated_cost,
                metadata, created_at, updated_at, archived_at
            ) VALUES (
                         gen_random_uuid(), v_owner_id, v_tomato_id, NULL,
                         'Томат — теплица, через рассаду (индетерминантный)',
                         'Рассада с досветкой и ЕС-контролем (0.4–0.9 мСм). Высадка в теплицу, 1 стебель, пасынкование, нормировка кисти 4–6 завязей.',
                         '[
                           {
                             "id": "s1", "order": 1, "type": "PLANTING", "name": "Посев на рассаду",
                             "description": "Конец февраля – начало марта, досветка обязательна",
                             "offsetDays": 0, "durationDays": 1,
                             "operations": [
                               {"id": "o1", "name": "Посеять", "resources": [{"type": "SEED", "name": "Семена томата", "amount": 0.05, "unit": "г", "perArea": true}]},
                               {"id": "o2", "name": "Включить досветку",  "resources": []}
                             ]
                           },
                           {
                             "id": "s2", "order": 2, "type": "CARE", "name": "Пикировка",
                             "description": "В фазе 1–2 листьев, горшочки ≥0.5 л",
                             "offsetDays": 21, "durationDays": 1,
                             "operations": [
                               {"id": "o3", "name": "Пикировать",  "resources": []}
                             ]
                           },
                           {
                             "id": "s3", "order": 3, "type": "CARE", "name": "Уход за рассадой",
                             "description": "До 50–55 дней. Полив с удобрениями (ЕС 0.4–0.9 мСм), температура +17–24°C, закалка за 7 дней.",
                             "offsetDays": 22, "durationDays": 30,
                             "operations": [
                               {"id": "o4", "name": "Полить с удобрениями", "recurrence": {"everyDays": 2}, "resources": [{"type": "WATER", "name": "Вода", "amount": 0.5, "unit": "л", "perArea": false}, {"type": "FERTILIZER", "name": "Раствор для рассады (ЕС 0.4–0.9)", "amount": 1, "unit": "г", "perArea": false}]},
                               {"id": "o5", "name": "Закалить",  "resources": []}
                             ]
                           },
                           {
                             "id": "s4", "order": 4, "type": "PLANTING", "name": "Высадка в теплицу",
                             "description": "Почва +15°C, дворядковая схема, 45 см между растениями",
                             "offsetDays": 52, "durationDays": 1,
                             "operations": [
                               {"id": "o6", "name": "Высадить",  "resources": []}
                             ]
                           },
                           {
                             "id": "s5", "order": 5, "type": "CARE", "name": "Рост, полив, подкормка",
                             "description": "Полив каждые 2–3 дня с удобрениями (ЕС по фазе). Подкормка с каждым поливом.",
                             "offsetDays": 53, "durationDays": 45,
                             "operations": [
                               {"id": "o7", "name": "Полить", "recurrence": {"everyDays": 2}, "resources": [{"type": "WATER", "name": "Вода", "amount": 3, "unit": "л", "perArea": true}]},
                               {"id": "o8", "name": "Подкормить", "recurrence": {"everyDays": 3}, "resources": [{"type": "FERTILIZER", "name": "Сбалансированный раствор", "amount": 5, "unit": "г", "perArea": true}]}
                             ]
                           },
                           {
                             "id": "s6", "order": 6, "type": "CARE", "name": "Формирование",
                             "description": "Подвязка к шпалере, 1 стебель, пасынкование еженедельно, нормировка кисти 4–6 завязей",
                             "offsetDays": 60, "durationDays": 40,
                             "operations": [
                               {"id": "o9", "name": "Подвязать к шпалере", "description": "При 25–30 см",  "resources": []},
                               {"id": "o10", "name": "Пасынковать", "recurrence": {"everyDays": 7},  "resources": []},
                               {"id": "o11", "name": "Нормировать кисть", "description": "4–6 завязей", "recurrence": {"everyDays": 7},  "resources": []}
                             ]
                           },
                           {
                             "id": "s7", "order": 7, "type": "HARVEST", "name": "Сбор урожая",
                             "offsetDays": 100, "durationDays": 50,
                             "operations": [
                               {"id": "o12", "name": "Собрать", "recurrence": {"everyDays": 2},  "resources": []}
                             ]
                           }
                         ]'::jsonb,
                         150, NULL,
                         '{"source": "seed", "variant": "tomato_greenhouse_seedling_indet"}'::jsonb,
                         now(), now(), NULL
                     );
        END IF;

        -- =====================================================================
        -- ПЛАН 5: Огурец — гидропоника (проточная культура / Dutch bucket)
        -- По данным: рассада/укоренение 7 дней, вегетация 8–25, цветение 26–40, сбор с 40+.
        -- EC/pH по фазам (китайский источник по водной культуре огурца).
        -- =====================================================================
        IF v_cucumber_id IS NOT NULL THEN
            INSERT INTO cultivation.growing_plans (
                id, owner_id, cultivated_item_id, cultivated_variant_id,
                name, description, stages, estimated_duration_days, estimated_cost,
                metadata, created_at, updated_at, archived_at
            ) VALUES (
                         gen_random_uuid(), v_owner_id, v_cucumber_id, NULL,
                         'Огурец — гидропоника (проточная культура)',
                         'Рассада/укоренение 7 дней, вегетация 18 дней, цветение 15 дней, сбор 60+ дней. EC/pH по фазам, кокосовый субстрат.',
                         '[
                           {
                             "id": "s1", "order": 1, "type": "PLANTING", "name": "Рассада / укоренение",
                             "description": "1–7 дней. EC 0.8–1.2 мСм, pH 5.5–6.2. Подача раствора каждые 40–60 мин днём, ночью — нет.",
                             "offsetDays": 0, "durationDays": 7,
                             "operations": [
                               {"id": "o1", "name": "Высадить в субстрат", "description": "Кокосовый субстрат / Dutch bucket",  "resources": []},
                               {"id": "o2", "name": "Подача раствора", "recurrence": {"everyDays": 1}, "resources": [{"type": "WATER", "name": "Питательный раствор", "amount": 2, "unit": "л", "perArea": false}, {"type": "FERTILIZER", "name": "Сбалансированное удобрение (EC 0.8–1.2)", "amount": 1, "unit": "г", "perArea": false}] }
                             ]
                           },
                           {
                             "id": "s2", "order": 2, "type": "CARE", "name": "Вегетация (рост)",
                             "description": "8–25 дней. EC 1.6–2.0 мСм, pH 5.8–6.2. Подача каждые 30 мин днём. Высокий азот, кальций, магний.",
                             "offsetDays": 7, "durationDays": 18,
                             "operations": [
                               {"id": "o3", "name": "Подача раствора", "recurrence": {"everyDays": 1}, "resources": [{"type": "WATER", "name": "Питательный раствор", "amount": 2, "unit": "л", "perArea": false}, {"type": "FERTILIZER", "name": "Удобрение с высоким N, Ca, Mg (EC 1.6–2.0)", "amount": 1.5, "unit": "г", "perArea": false}] },
                               {"id": "o4", "name": "Подвязать к шпалере",  "resources": []}
                             ]
                           },
                           {
                             "id": "s3", "order": 3, "type": "CARE", "name": "Цветение и завязывание",
                             "description": "26–40 дней. EC 1.8–2.4 мСм, pH 5.8–6.2. Снизить азот, повысить P, K, B.",
                             "offsetDays": 25, "durationDays": 15,
                             "operations": [
                               {"id": "o5", "name": "Подача раствора", "recurrence": {"everyDays": 1}, "resources": [{"type": "WATER", "name": "Питательный раствор", "amount": 2, "unit": "л", "perArea": false}, {"type": "FERTILIZER", "name": "Удобрение с P, K, B (EC 1.8–2.4)", "amount": 2, "unit": "г", "perArea": false}] },
                               {"id": "o6", "name": "Пасынковать", "recurrence": {"everyDays": 7},  "resources": []}
                             ]
                           },
                           {
                             "id": "s4", "order": 4, "type": "CARE", "name": "Плодоношение (сбор)",
                             "description": "40+ дней. EC 2.2–3.0 мСм (зимой 2.8–3.0, летом 2.0–2.4), pH 5.8–6.2. Высокий K, Ca, Mg. Сбор каждые 2 дня.",
                             "offsetDays": 40, "durationDays": 60,
                             "operations": [
                               {"id": "o7", "name": "Подача раствора", "recurrence": {"everyDays": 1}, "resources": [{"type": "WATER", "name": "Питательный раствор", "amount": 2, "unit": "л", "perArea": false}, {"type": "FERTILIZER", "name": "Удобрение с высоким K, Ca, Mg (EC 2.2–3.0)", "amount": 2.5, "unit": "г", "perArea": false}] },
                               {"id": "o8", "name": "Собрать", "recurrence": {"everyDays": 2},  "resources": []},
                               {"id": "o9", "name": "Заменить раствор", "recurrence": {"everyDays": 7}, "description": "Полная замена, промывка системы",  "resources": []}
                             ]
                           }
                         ]'::jsonb,
                         100, NULL,
                         '{"source": "seed", "variant": "cucumber_hydroponics"}'::jsonb,
                         now(), now(), NULL
                     );
        END IF;
    END $$;