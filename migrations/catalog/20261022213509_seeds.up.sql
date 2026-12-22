-- Растение: томат
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, growing_profile)
VALUES ('f271762a-8322-4269-9351-14039e1f8d5c',
        'Томат',
        'Solanum lycopersicum',
        'PLANT',
        'VEGETABLE',
        'Паслёновые',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 10,
              "UpperTemperature": 32
            }
          }
        }'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Сорт томата
INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile)
VALUES ('851c3783-3623-4b88-ba45-446a0cb239b8',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Томат' AND archived_at IS NULL),
        'Черри',
        'VARIETY',
        'Селекция РФ',
        '{
          "variety": {
            "Maturity": {
              "DaysToHarvest": 85,
              "GDDToHarvest": 1000
            },
            "Tolerance": {
              "Temperature": {"Min": 18,"Max": 28}
            }
          }
        }'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile,
                                      metadata)
VALUES ('9447268e-e5a0-44c9-8334-7f91e24a0d18',
        'Огурец',
        'Cucumis sativus',
        'PLANT',
        'VEGETABLE',
        'Тыквенные',
        'Однолетнее травянистое растение, популярная овощная культура',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 12,
              "UpperTemperature": 35
            }
          }
        }'::jsonb,
        '{
          "imageUrl": "/images/crops/cucumber.png",
          "source": "manual"
        }'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile,
                                      metadata)
VALUES ('b54ffbf5-82c5-4e69-8a42-54dcbfb6e4ee',
        'Пшеница мягкая озимая',
        'Triticum aestivum',
        'PLANT',
        'CEREAL',
        'Злаковые',
        'Основная зерновая культура, возделывается озимым способом',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 3,
              "UpperTemperature": 30
            }
          }
        }'::jsonb,
        '{
          "imageUrl": "/images/crops/wheat.png",
          "source": "manual"
        }'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile,
                                      metadata)
VALUES ('23bb3aed-fda0-4314-918f-6af8579d8506',
        'Шампиньон двуспоровый',
        'Agaricus bisporus',
        'MUSHROOM',
        'MUSHROOM',
        'Агариковые',
        'Промышленно выращиваемый гриб, используется в свежем и переработанном виде',
        '{
          "mycology": {
            "Substrate": [
              "компост на основе соломы",
              "конский навоз",
              "куриный помёт",
              "гипс"
            ],
            "FruitingTemperature": {
              "Min": 14,
              "Max": 18
            },
            "IncubationTemperature": {
              "Min": 22,
              "Max": 26
            },
            "Humidity": {
              "Min": 85,
              "Max": 92
            },
            "LightRequirement": "low",
            "FruitingWaves": 3,
            "CycleDays": 60
          }
        }'::jsonb,
        '{
          "imageUrl": "/images/crops/champignon.png",
          "source": "manual"
        }'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile,
                                      metadata)
VALUES ('fca87a86-dc61-4479-98e4-4db9214dbd83',
        'Вешенка обыкновенная',
        'Pleurotus ostreatus',
        'MUSHROOM',
        'MUSHROOM',
        'Плевротовые',
        'Неприхотливый гриб, выращивается на растительных субстратах',
        '{
          "mycology": {
            "Substrate": [
              "солома пшеницы",
              "опилки лиственных пород",
              "лузга подсолнечника"
            ],
            "FruitingTemperature": {
              "Min": 12,
              "Max": 18
            },
            "IncubationTemperature": {
              "Min": 22,
              "Max": 26
            },
            "Humidity": {
              "Min": 85,
              "Max": 95
            },
            "LightRequirement": "medium",
            "FruitingWaves": 4,
            "CycleDays": 45
          }
        }'::jsonb,
        '{
          "imageUrl": "/images/crops/pleurotus.png",
          "source": "manual"
        }'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile,
                                      metadata)
VALUES ('b1160580-d11f-473d-a75d-ad070c39d5f8',
        'Корова',
        'Bos taurus',
        'ANIMAL',
        'LIVESTOCK',
        'Полорогие',
        'Крупный рогатый скот молочного направления продуктивности',
        '{
          "husbandry": {
            "FeedType": "сено, силос, комбикорм",
            "FeedingPerDay": 3,
            "WaterPerDayL": 80,
            "AverageWeightKg": 650,
            "MaturityAgeDays": 730,
            "Productivity": {
              "Type": "milk",
              "Unit": "л/день",
              "Amount": 28
            },
            "SpacePerHeadM2": 8.0
          }
        }'::jsonb,
        '{
          "imageUrl": "/images/crops/cow.png",
          "source": "manual"
        }'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile,
                                      metadata)
VALUES ('1420a686-f120-4d0a-9e1f-4cf7c08b39f1',
        'Курица',
        'Gallus gallus domesticus',
        'ANIMAL',
        'LIVESTOCK',
        'Фазановые',
        'Домашняя птица яичного направления продуктивности',
        '{
          "husbandry": {
            "FeedType": "комбикорм ПК-1, зерно, ракушка",
            "FeedingPerDay": 2,
            "WaterPerDayL": 0.3,
            "AverageWeightKg": 2.0,
            "MaturityAgeDays": 140,
            "Productivity": {
              "Type": "eggs",
              "Unit": "шт/день",
              "Amount": 0.85
            },
            "SpacePerHeadM2": 0.15
          }
        }'::jsonb,
        '{
          "imageUrl": "/images/crops/chicken.png",
          "source": "manual"
        }'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('3e46378e-b249-40c9-88fb-35b8a85d02a9',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Огурец' AND archived_at IS NULL),
        'Малютка',
        'VARIETY',
        'Селекция РФ',
        '{
          "variety": {
            "Maturity": {
              "DaysToHarvest": 49,
              "GDDToHarvest": 550
            },
            "Tolerance": {
              "Temperature": {
                "Min": 18,
                "Max": 28
              },
              "Humidity": {
                "Min": 60,
                "Max": 80
              }
            }
          }
        }'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('ae9b5b9c-a980-4a43-a2a6-80f74ef35665',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Огурец' AND archived_at IS NULL),
        'Любимый',
        'VARIETY',
        'Селекция РФ',
        '{
          "variety": {
            "Maturity": {
              "DaysToHarvest": 50,
              "GDDToHarvest": 570
            },
            "Tolerance": {
              "Temperature": {
                "Min": 18,
                "Max": 28
              },
              "Humidity": {
                "Min": 60,
                "Max": 85
              }
            }
          }
        }'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('7ebdfc38-4fcc-4baa-a573-e8b4d297c06b',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Пшеница мягкая озимая' AND archived_at IS NULL),
        'Ермоловка',
        'VARIETY',
        'Селекция РФ',
        '{
          "variety": {
            "Maturity": {
              "DaysToHarvest": 275,
              "GDDToHarvest": 1750
            },
            "Tolerance": {
              "Temperature": {
                "Min": -20,
                "Max": 30
              }
            }
          }
        }'::jsonb,
        '{
          "diseaseResistance": [
            "мучнистая роса",
            "бурая ржавчина"
          ]
        }'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('1618a1d6-4b03-40df-aa0e-33b0be74a2dd',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Пшеница мягкая озимая' AND archived_at IS NULL),
        'Система',
        'VARIETY',
        'Селекция РФ',
        '{
          "variety": {
            "Maturity": {
              "DaysToHarvest": 280,
              "GDDToHarvest": 1800
            },
            "Tolerance": {
              "Temperature": {
                "Min": -18,
                "Max": 32
              }
            }
          }
        }'::jsonb,
        '{
          "diseaseResistance": [
            "засухоустойчивость"
          ]
        }'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('2e935e3c-38dc-434c-816c-51025fb19415',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Шампиньон двуспоровый' AND archived_at IS NULL),
        'A15',
        'STRAIN',
        'Sylvan',
        '{
          "strain": {
            "Substrate": [
              "компост на основе соломы",
              "конский навоз"
            ],
            "FruitingTempRange": {
              "Min": 15,
              "Max": 17
            },
            "YieldPerKgSubstrate": 0.32,
            "CycleDays": 58
          }
        }'::jsonb,
        '{
          "color": "white"
        }'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('b0caaf33-8f0b-4b7b-871e-32e6897864a8',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Шампиньон двуспоровый' AND archived_at IS NULL),
        'U3',
        'STRAIN',
        'Sylvan',
        '{
          "strain": {
            "Substrate": [
              "компост на основе соломы",
              "куриный помёт"
            ],
            "FruitingTempRange": {
              "Min": 16,
              "Max": 18
            },
            "YieldPerKgSubstrate": 0.30,
            "CycleDays": 62
          }
        }'::jsonb,
        '{
          "color": "brown",
          "note": "кремовый оттенок"
        }'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('2922e6cc-2db9-44c2-beab-379b1aab3684',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Корова' AND archived_at IS NULL),
        'Голштинская',
        'BREED',
        'Нидерланды / США',
        '{
          "breed": {
            "AverageWeightKg": 650,
            "MilkYieldL": 28,
            "MaturityAgeDays": 730,
            "Origin": "Нидерланды"
          }
        }'::jsonb,
        '{
          "direction": "milk"
        }'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('fb64f56e-362d-4e85-aa9b-221fccca2b0e',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Корова' AND archived_at IS NULL),
        'Симментальская',
        'BREED',
        'Швейцария',
        '{
          "breed": {
            "AverageWeightKg": 700,
            "MilkYieldL": 20,
            "MaturityAgeDays": 750,
            "Origin": "Швейцария"
          }
        }'::jsonb,
        '{
          "direction": "milk-meat"
        }'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

------------------------

-- ============================================================
-- ДОПОЛНЕНИЕ: основные огородные и сельскохозяйственные культуры
-- ============================================================

-- Баклажан
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e01',
        'Баклажан',
        'Solanum melongena',
        'PLANT',
        'VEGETABLE',
        'Паслёновые',
        'Теплолюбивая овощная культура, требовательна к теплу и свету',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 15,
              "UpperTemperature": 35
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/eggplant.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Перец
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e02',
        'Перец',
        'Capsicum annuum',
        'PLANT',
        'VEGETABLE',
        'Паслёновые',
        'Овощная культура, требовательна к теплу, чувствительна к заморозкам',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 15,
              "UpperTemperature": 35
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/pepper.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Тыква
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e03',
        'Тыква',
        'Cucurbita spp.',
        'PLANT',
        'VEGETABLE',
        'Тыквенные',
        'Теплолюбивая бахчевая культура, отличается высокой урожайностью',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 10,
              "UpperTemperature": 38
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/pumpkin.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Кабачок / Цуккини
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e04',
        'Кабачок',
        'Cucurbita pepo',
        'PLANT',
        'VEGETABLE',
        'Тыквенные',
        'Скороспелая овощная культура, близкая к тыкве',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 10,
              "UpperTemperature": 32
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/zucchini.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Картофель
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e05',
        'Картофель',
        'Solanum tuberosum',
        'PLANT',
        'VEGETABLE',
        'Паслёновые',
        'Клубневая культура, холодостойкая на ранних фазах, чувствительна к жаре',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 5,
              "UpperTemperature": 30
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/potato.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Морковь
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e06',
        'Морковь',
        'Daucus carota',
        'PLANT',
        'VEGETABLE',
        'Зонтичные',
        'Корнеплодная культура, холодостойкая, требовательна к влаге',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 4,
              "UpperTemperature": 30
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/carrot.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Свёкла столовая
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e07',
        'Свёкла столовая',
        'Beta vulgaris',
        'PLANT',
        'VEGETABLE',
        'Амарантовые',
        'Корнеплодная культура, холодостойкая, чувствительна к высокой температуре',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 4,
              "UpperTemperature": 30
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/beetroot.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Лук репчатый
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e08',
        'Лук репчатый',
        'Allium cepa',
        'PLANT',
        'VEGETABLE',
        'Амариллисовые',
        'Луковичная культура, холодостойкая, требовательна к освещению',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 1,
              "UpperTemperature": 30
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/onion.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Салат
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e09',
        'Салат',
        'Lactuca sativa',
        'PLANT',
        'VEGETABLE',
        'Астровые',
        'Зелённая культура, холодостойкая, при жаре быстро стрелкуется',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 0,
              "UpperTemperature": 25
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/lettuce.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Горох
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e10',
        'Горох',
        'Pisum sativum',
        'PLANT',
        'VEGETABLE',
        'Бобовые',
        'Холодостойкая бобовая культура, одна из самых ранних овощных культур',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 1,
              "UpperTemperature": 25
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/pea.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Фасоль
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e11',
        'Фасоль',
        'Phaseolus vulgaris',
        'PLANT',
        'VEGETABLE',
        'Бобовые',
        'Теплолюбивая бобовая культура, чувствительна к заморозкам',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 6,
              "UpperTemperature": 30
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/bean.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Кукуруза
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e12',
        'Кукуруза',
        'Zea mays',
        'PLANT',
        'CEREAL',
        'Мятликовые',
        'Зерновая и силосная культура, теплолюбивая, требовательна к свету',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 10,
              "UpperTemperature": 40
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/corn.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Чеснок
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e13',
        'Чеснок',
        'Allium sativum',
        'PLANT',
        'VEGETABLE',
        'Амариллисовые',
        'Луковичная культура, холодостойкая, озимые формы высаживают под зиму',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 3,
              "UpperTemperature": 30
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/garlic.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Капуста белокочанная
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e14',
        'Капуста белокочанная',
        'Brassica oleracea var. capitata',
        'PLANT',
        'VEGETABLE',
        'Капустные',
        'Холодостойкая овощная культура, формирует кочан',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 4,
              "UpperTemperature": 30
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/cabbage.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Капуста краснокочанная
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e15',
        'Капуста краснокочанная',
        'Brassica oleracea var. capitata f. rubra',
        'PLANT',
        'VEGETABLE',
        'Капустные',
        'Холодостойкая овощная культура с антоциановой окраской кочана',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 4,
              "UpperTemperature": 30
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/red-cabbage.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Капуста цветная
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e16',
        'Капуста цветная',
        'Brassica oleracea var. botrytis',
        'PLANT',
        'VEGETABLE',
        'Капустные',
        'Холодостойкая овощная культура, формирует головку',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 5,
              "UpperTemperature": 25
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/cauliflower.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Капуста брокколи
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e17',
        'Капуста брокколи',
        'Brassica oleracea var. italica',
        'PLANT',
        'VEGETABLE',
        'Капустные',
        'Холодостойкая овощная культура, формирует головку из бутонов',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 5,
              "UpperTemperature": 25
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/broccoli.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Капуста пекинская
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e18',
        'Капуста пекинская',
        'Brassica rapa subsp. pekinensis',
        'PLANT',
        'VEGETABLE',
        'Капустные',
        'Скороспелая холодостойкая культура, чувствительна к жаре и длинному дню',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 4,
              "UpperTemperature": 25
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/napa-cabbage.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Подсолнечник
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e19',
        'Подсолнечник',
        'Helianthus annuus',
        'PLANT',
        'INDUSTRIAL',
        'Астровые',
        'Масличная культура, теплолюбивая и засухоустойчивая',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 4,
              "UpperTemperature": 40
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/sunflower.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Соя
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e20',
        'Соя',
        'Glycine max',
        'PLANT',
        'INDUSTRIAL',
        'Бобовые',
        'Теплолюбивая бобовая масличная культура',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 6,
              "UpperTemperature": 35
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/soybean.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;


-- ============================================================
-- ДЕМОНСТРАЦИОННЫЕ СОРТА ДЛЯ НОВЫХ КУЛЬТУР
-- ============================================================

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('7a2d3e40-4c5f-4a6b-8d01-1a2b3c4d5f01',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Баклажан' AND archived_at IS NULL),
        'Алмаз',
        'VARIETY',
        'Селекция РФ',
        '{
          "variety": {
            "Maturity": {"DaysToHarvest": 110, "GDDToHarvest": 1400},
            "Tolerance": {"Temperature": {"Min": 18, "Max": 30}}
          }
        }'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('7a2d3e40-4c5f-4a6b-8d01-1a2b3c4d5f02',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Перец' AND archived_at IS NULL),
        'Калифорнийское чудо',
        'VARIETY',
        'Селекция РФ',
        '{
          "variety": {
            "Maturity": {"DaysToHarvest": 115, "GDDToHarvest": 1500},
            "Tolerance": {"Temperature": {"Min": 18, "Max": 30}}
          }
        }'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('7a2d3e40-4c5f-4a6b-8d01-1a2b3c4d5f03',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Картофель' AND archived_at IS NULL),
        'Невский',
        'VARIETY',
        'Селекция РФ',
        '{
          "variety": {
            "Maturity": {"DaysToHarvest": 90, "GDDToHarvest": 1200},
            "Tolerance": {"Temperature": {"Min": 8, "Max": 25}}
          }
        }'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('7a2d3e40-4c5f-4a6b-8d01-1a2b3c4d5f04',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Чеснок' AND archived_at IS NULL),
        'Любаша',
        'VARIETY',
        'Селекция РФ',
        '{
          "variety": {
            "Maturity": {"DaysToHarvest": 280, "GDDToHarvest": 1800},
            "Tolerance": {"Temperature": {"Min": -25, "Max": 25}}
          }
        }'::jsonb,
        '{"type": "winter"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('7a2d3e40-4c5f-4a6b-8d01-1a2b3c4d5f05',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Капуста белокочанная' AND archived_at IS NULL),
        'Июньская',
        'VARIETY',
        'Селекция РФ',
        '{
          "variety": {
            "Maturity": {"DaysToHarvest": 70, "GDDToHarvest": 900},
            "Tolerance": {"Temperature": {"Min": 4, "Max": 25}}
          }
        }'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- ============================================================
-- ДОПОЛНЕНИЕ 2: редис, шпинат, сельдерей, петрушка,
-- арбуз, дыня, ячмень, свёкла кормовая, люцерна
-- ============================================================

-- Редис
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e21',
        'Редис',
        'Raphanus sativus',
        'PLANT',
        'VEGETABLE',
        'Капустные',
        'Скороспелая холодостойкая корнеплодная культура, при жаре стрелкуется',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 4,
              "UpperTemperature": 20
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/radish.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Шпинат
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e22',
        'Шпинат',
        'Spinacia oleracea',
        'PLANT',
        'VEGETABLE',
        'Амарантовые',
        'Холодостойкая зелённая культура, плохо переносит жару',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 3,
              "UpperTemperature": 25
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/spinach.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Сельдерей
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e23',
        'Сельдерей',
        'Apium graveolens',
        'PLANT',
        'VEGETABLE',
        'Зонтичные',
        'Холодостойкая пряно-овощная культура, требовательна к влаге',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 5,
              "UpperTemperature": 25
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/celery.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Петрушка
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e24',
        'Петрушка',
        'Petroselinum crispum',
        'PLANT',
        'VEGETABLE',
        'Зонтичные',
        'Холодостойкая пряная культура, выращивается ради листьев и корнеплодов',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 2,
              "UpperTemperature": 25
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/parsley.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Арбуз
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e25',
        'Арбуз',
        'Citrullus lanatus',
        'PLANT',
        'VEGETABLE',
        'Тыквенные',
        'Теплолюбивая бахчевая культура, требовательна к теплу и свету',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 12,
              "UpperTemperature": 40
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/watermelon.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Дыня
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e26',
        'Дыня',
        'Cucumis melo',
        'PLANT',
        'VEGETABLE',
        'Тыквенные',
        'Теплолюбивая бахчевая культура, чувствительна к холоду',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 12,
              "UpperTemperature": 40
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/melon.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Ячмень
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e27',
        'Ячмень',
        'Hordeum vulgare',
        'PLANT',
        'CEREAL',
        'Мятликовые',
        'Зерновая культура умеренного пояса, холодостойкая и засухоустойчивая',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 1,
              "UpperTemperature": 32
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/barley.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Свёкла кормовая
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e28',
        'Свёкла кормовая',
        'Beta vulgaris',
        'PLANT',
        'FODDER',
        'Амарантовые',
        'Кормовая корнеплодная культура, близкая к столовой свёкле',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 4,
              "UpperTemperature": 30
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/fodder-beet.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Люцерна
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('6f1c2a10-3b7e-4d5a-9c01-1a2b3c4d5e29',
        'Люцерна',
        'Medicago sativa',
        'PLANT',
        'FODDER',
        'Бобовые',
        'Многолетняя кормовая бобовая трава, одна из самых жаростойких культур',
        '{
          "agronomy": {
            "ThermalRequirements": {
              "BaseTemperature": 2,
              "UpperTemperature": 40
            }
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/alfalfa.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- ============================================================
-- ДЕМОНСТРАЦИОННЫЕ СОРТА ДЛЯ ДОПОЛНЕНИЯ 2
-- ============================================================

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('7a2d3e40-4c5f-4a6b-8d01-1a2b3c4d5f06',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Редис' AND archived_at IS NULL),
        '18 дней',
        'VARIETY',
        'Селекция РФ',
        '{
          "variety": {
            "Maturity": {"DaysToHarvest": 18, "GDDToHarvest": 250},
            "Tolerance": {"Temperature": {"Min": 4, "Max": 20}}
          }
        }'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('7a2d3e40-4c5f-4a6b-8d01-1a2b3c4d5f07',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Шпинат' AND archived_at IS NULL),
        'Вирофле',
        'VARIETY',
        'Селекция РФ',
        '{
          "variety": {
            "Maturity": {"DaysToHarvest": 30, "GDDToHarvest": 400},
            "Tolerance": {"Temperature": {"Min": 3, "Max": 22}}
          }
        }'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('7a2d3e40-4c5f-4a6b-8d01-1a2b3c4d5f08',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Арбуз' AND archived_at IS NULL),
        'Астраханский',
        'VARIETY',
        'Селекция РФ',
        '{
          "variety": {
            "Maturity": {"DaysToHarvest": 80, "GDDToHarvest": 1100},
            "Tolerance": {"Temperature": {"Min": 15, "Max": 35}}
          }
        }'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('7a2d3e40-4c5f-4a6b-8d01-1a2b3c4d5f09',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Дыня' AND archived_at IS NULL),
        'Колхозница',
        'VARIETY',
        'Селекция РФ',
        '{
          "variety": {
            "Maturity": {"DaysToHarvest": 75, "GDDToHarvest": 1000},
            "Tolerance": {"Temperature": {"Min": 15, "Max": 35}}
          }
        }'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('7a2d3e40-4c5f-4a6b-8d01-1a2b3c4d5f10',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Сельдерей' AND archived_at IS NULL),
        'Корневой',
        'VARIETY',
        'Селекция РФ',
        '{
          "variety": {
            "Maturity": {"DaysToHarvest": 140, "GDDToHarvest": 1800},
            "Tolerance": {"Temperature": {"Min": 6, "Max": 22}}
          }
        }'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- ============================================================
-- ДОПОЛНЕНИЕ 3: оставшиеся сорта (тыква, кабачок, морковь,
-- свёкла, лук, салат, горох, фасоль, кукуруза, капусты,
-- подсолнечник, соя, люцерна, ячмень)
-- ============================================================

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e01',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Тыква' AND archived_at IS NULL),
        'Мускатная',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 110, "GDDToHarvest": 1400}, "Tolerance": {"Temperature": {"Min": 12, "Max": 32}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e02',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Кабачок' AND archived_at IS NULL),
        'Цукеша',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 45, "GDDToHarvest": 500}, "Tolerance": {"Temperature": {"Min": 12, "Max": 30}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e03',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Морковь' AND archived_at IS NULL),
        'Нантская',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 100, "GDDToHarvest": 1200}, "Tolerance": {"Temperature": {"Min": 5, "Max": 25}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e04',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Свёкла столовая' AND archived_at IS NULL),
        'Бордо',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 95, "GDDToHarvest": 1100}, "Tolerance": {"Temperature": {"Min": 5, "Max": 28}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e05',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Лук репчатый' AND archived_at IS NULL),
        'Штутгартер',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 110, "GDDToHarvest": 1300}, "Tolerance": {"Temperature": {"Min": 2, "Max": 28}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e06',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Салат' AND archived_at IS NULL),
        'Лолло Росса',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 40, "GDDToHarvest": 450}, "Tolerance": {"Temperature": {"Min": 2, "Max": 22}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e07',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Горох' AND archived_at IS NULL),
        'Альфа',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 55, "GDDToHarvest": 600}, "Tolerance": {"Temperature": {"Min": 2, "Max": 22}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e08',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Фасоль' AND archived_at IS NULL),
        'Сакса',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 65, "GDDToHarvest": 750}, "Tolerance": {"Temperature": {"Min": 8, "Max": 28}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e09',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Кукуруза' AND archived_at IS NULL),
        'Сахарная',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 85, "GDDToHarvest": 1000}, "Tolerance": {"Temperature": {"Min": 10, "Max": 35}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e10',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Капуста цветная' AND archived_at IS NULL),
        'Гарантия',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 85, "GDDToHarvest": 1000}, "Tolerance": {"Temperature": {"Min": 6, "Max": 22}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e11',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Капуста брокколи' AND archived_at IS NULL),
        'Тонус',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 75, "GDDToHarvest": 900}, "Tolerance": {"Temperature": {"Min": 6, "Max": 22}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e12',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Капуста пекинская' AND archived_at IS NULL),
        'Ника',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 60, "GDDToHarvest": 700}, "Tolerance": {"Temperature": {"Min": 5, "Max": 22}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e13',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Подсолнечник' AND archived_at IS NULL),
        'Енисей',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 110, "GDDToHarvest": 1400}, "Tolerance": {"Temperature": {"Min": 6, "Max": 38}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e14',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Соя' AND archived_at IS NULL),
        'Светлая',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 105, "GDDToHarvest": 1300}, "Tolerance": {"Temperature": {"Min": 8, "Max": 32}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e15',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Люцерна' AND archived_at IS NULL),
        'Синская',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 60, "GDDToHarvest": 700}, "Tolerance": {"Temperature": {"Min": 3, "Max": 38}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('8b3e4f50-5d6a-4b7c-9e01-1a2b3c4d5e16',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Ячмень' AND archived_at IS NULL),
        'Нур',
        'VARIETY',
        'Селекция РФ',
        '{"variety": {"Maturity": {"DaysToHarvest": 85, "GDDToHarvest": 1000}, "Tolerance": {"Temperature": {"Min": 2, "Max": 30}}}}'::jsonb,
        '{}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- ============================================================
-- ДОПОЛНЕНИЕ 4: грибы для культивационных помещений
-- ============================================================

-- Шиитаке
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('9c4f5a60-6e7b-4c8d-9f01-1a2b3c4d5e01',
        'Шиитаке',
        'Lentinula edodes',
        'MUSHROOM',
        'MUSHROOM',
        'Негниючниковые',
        'Ценный культивируемый гриб, растёт на древесных субстратах',
        '{
          "mycology": {
            "Substrate": ["опилки лиственных пород", "щепа", "солома"],
            "FruitingTemperature": {"Min": 10, "Max": 20},
            "IncubationTemperature": {"Min": 20, "Max": 26},
            "Humidity": {"Min": 80, "Max": 90},
            "LightRequirement": "low",
            "FruitingWaves": 3,
            "CycleDays": 70
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/shiitake.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Королевская вешенка (эрінги)
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('9c4f5a60-6e7b-4c8d-9f01-1a2b3c4d5e02',
        'Вешенка королевская',
        'Pleurotus eryngii',
        'MUSHROOM',
        'MUSHROOM',
        'Плевротовые',
        'Ценится за плотную мясистую текстуру и толстую ножку',
        '{
          "mycology": {
            "Substrate": ["опилки лиственных пород", "солома", "лузга"],
            "FruitingTemperature": {"Min": 12, "Max": 18},
            "IncubationTemperature": {"Min": 18, "Max": 24},
            "Humidity": {"Min": 85, "Max": 90},
            "LightRequirement": "low",
            "FruitingWaves": 3,
            "CycleDays": 55
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/king-oyster.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Зимний опёнок
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('9c4f5a60-6e7b-4c8d-9f01-1a2b3c4d5e03',
        'Опёнок зимний',
        'Flammulina velutipes',
        'MUSHROOM',
        'MUSHROOM',
        'Физалакриевые',
        'Холодолюбивый гриб, плодоносит при низких температурах',
        '{
          "mycology": {
            "Substrate": ["опилки", "солома", "отруби"],
            "FruitingTemperature": {"Min": 3, "Max": 8},
            "IncubationTemperature": {"Min": 17, "Max": 25},
            "Humidity": {"Min": 80, "Max": 90},
            "LightRequirement": "low",
            "FruitingWaves": 2,
            "CycleDays": 50
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/enoki.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Розовая вешенка
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('9c4f5a60-6e7b-4c8d-9f01-1a2b3c4d5e04',
        'Вешенка розовая',
        'Pleurotus djamor',
        'MUSHROOM',
        'MUSHROOM',
        'Плевротовые',
        'Теплолюбивый экзотический гриб с розовой окраской',
        '{
          "mycology": {
            "Substrate": ["солома", "опилки лиственных пород"],
            "FruitingTemperature": {"Min": 20, "Max": 30},
            "IncubationTemperature": {"Min": 24, "Max": 28},
            "Humidity": {"Min": 85, "Max": 95},
            "LightRequirement": "medium",
            "FruitingWaves": 3,
            "CycleDays": 40
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/pink-oyster.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Лимонная вешенка
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('9c4f5a60-6e7b-4c8d-9f01-1a2b3c4d5e05',
        'Вешенка лимонная',
        'Pleurotus citrinopileatus',
        'MUSHROOM',
        'MUSHROOM',
        'Плевротовые',
        'Жёлтый экзотический гриб, чувствителен к высоким температурам',
        '{
          "mycology": {
            "Substrate": ["солома", "опилки лиственных пород"],
            "FruitingTemperature": {"Min": 15, "Max": 25},
            "IncubationTemperature": {"Min": 22, "Max": 26},
            "Humidity": {"Min": 85, "Max": 95},
            "LightRequirement": "medium",
            "FruitingWaves": 3,
            "CycleDays": 45
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/golden-oyster.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- ============================================================
-- ДОПОЛНЕНИЕ 5: животноводство — свинья, овца
-- ============================================================

-- Свинья
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('ad506b70-7f8c-4d9e-8a01-1a2b3c4d5e01',
        'Свинья',
        'Sus scrofa domesticus',
        'ANIMAL',
        'LIVESTOCK',
        'Свиные',
        'Сельскохозяйственное животное мясного направления продуктивности',
        '{
          "husbandry": {
            "FeedType": "комбикорм, зерно, отруби",
            "FeedingPerDay": 2.5,
            "WaterPerDayL": 10,
            "AverageWeightKg": 220,
            "MaturityAgeDays": 300,
            "Productivity": {"Type": "meat", "Unit": "кг", "Amount": 90},
            "SpacePerHeadM2": 1.2
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/pig.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

-- Овца
INSERT INTO catalog.cultivated_items (id, name, latin_name, kind, category, family, description, growing_profile, metadata)
VALUES ('ad506b70-7f8c-4d9e-8a01-1a2b3c4d5e02',
        'Овца',
        'Ovis aries',
        'ANIMAL',
        'LIVESTOCK',
        'Полорогие',
        'Сельскохозяйственное животное мясо-шёрстного направления продуктивности',
        '{
          "husbandry": {
            "FeedType": "сено, трава, комбикорм",
            "FeedingPerDay": 2,
            "WaterPerDayL": 5,
            "AverageWeightKg": 60,
            "MaturityAgeDays": 365,
            "Productivity": {"Type": "wool_meat", "Unit": "кг", "Amount": 4},
            "SpacePerHeadM2": 1.5
          }
        }'::jsonb,
        '{"imageUrl": "/images/crops/sheep.png", "source": "manual"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('be617c80-809d-4eaf-9b01-1a2b3c4d5e01',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Свинья' AND archived_at IS NULL),
        'Крупная белая',
        'BREED',
        'Селекция РФ',
        '{"breed": {"AverageWeightKg": 250, "MaturityAgeDays": 300, "Origin": "Россия"}}'::jsonb,
        '{"direction": "meat"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('be617c80-809d-4eaf-9b01-1a2b3c4d5e02',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Свинья' AND archived_at IS NULL),
        'Ландрас',
        'BREED',
        'Дания',
        '{"breed": {"AverageWeightKg": 230, "MaturityAgeDays": 290, "Origin": "Дания"}}'::jsonb,
        '{"direction": "meat"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('be617c80-809d-4eaf-9b01-1a2b3c4d5e03',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Свинья' AND archived_at IS NULL),
        'Дюрок',
        'BREED',
        'США',
        '{"breed": {"AverageWeightKg": 240, "MaturityAgeDays": 310, "Origin": "США"}}'::jsonb,
        '{"direction": "meat"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('be617c80-809d-4eaf-9b01-1a2b3c4d5e04',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Свинья' AND archived_at IS NULL),
        'Пьетрен',
        'BREED',
        'Бельгия',
        '{"breed": {"AverageWeightKg": 210, "MaturityAgeDays": 295, "Origin": "Бельгия"}}'::jsonb,
        '{"direction": "meat"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('be617c80-809d-4eaf-9b01-1a2b3c4d5e05',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Овца' AND archived_at IS NULL),
        'Романовская',
        'BREED',
        'Селекция РФ',
        '{"breed": {"AverageWeightKg": 55, "MaturityAgeDays": 350, "Origin": "Россия"}}'::jsonb,
        '{"direction": "meat-wool"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('be617c80-809d-4eaf-9b01-1a2b3c4d5e06',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Овца' AND archived_at IS NULL),
        'Цигайская',
        'BREED',
        'Молдова / Украина',
        '{"breed": {"AverageWeightKg": 65, "MaturityAgeDays": 370, "Origin": "Молдова"}}'::jsonb,
        '{"direction": "meat-wool"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('be617c80-809d-4eaf-9b01-1a2b3c4d5e07',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Овца' AND archived_at IS NULL),
        'Сукфольк',
        'BREED',
        'Великобритания',
        '{"breed": {"AverageWeightKg": 80, "MaturityAgeDays": 340, "Origin": "Великобритания"}}'::jsonb,
        '{"direction": "meat"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;

INSERT INTO catalog.cultivated_variants (id, cultivated_item_id, name, variant_type, breeder, variant_profile, metadata)
VALUES ('be617c80-809d-4eaf-9b01-1a2b3c4d5e08',
        (SELECT id FROM catalog.cultivated_items WHERE name = 'Овца' AND archived_at IS NULL),
        'Дорпер',
        'BREED',
        'ЮАР',
        '{"breed": {"AverageWeightKg": 85, "MaturityAgeDays": 330, "Origin": "ЮАР"}}'::jsonb,
        '{"direction": "meat"}'::jsonb)
ON CONFLICT (id) DO NOTHING
RETURNING id;