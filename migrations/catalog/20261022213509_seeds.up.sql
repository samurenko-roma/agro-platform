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
        }'::jsonb);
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
RETURNING id;