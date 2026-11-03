# Spatial — чеклист правок

## Сделано

- [x] BuildCode: формат `{parent_code}-{type}{seq:02d}`.
- [x] Position в NewProps → nil.
- [x] FarmID → OwnerID везде.
- [x] Индексы: дубли убраны, partial unique для sequence.
- [x] snapshot_repository.go (пустой) — удалён.
- [x] Attach + новые ошибки (ErrCrossOwner, ErrTopologyRulesRequired).
- [x] LayoutSchema.Elements.
- [x] AreaCalculator (сервис) + GeometryAreaProvider (интерфейс).
- [x] Агрегат не считает Area (SetGeometry/AddDimensions).
- [x] Статусы: идемпотентность (no-op без события), архивный → ErrAlreadyArchived,
  переходы любые.
- [x] Схема домена: spatial.* в миграциях.
- [x] Внешние ключи между схемами — оставляем (решено не изолировать на уровне БД).
- [x] Новые типы: PADDOCK, CAGE, SUBSTRATE_BAG.
- [x] TopologyRules: CanBeRoot в интерфейсе, Container → Pot/Slot/Tray/SubstrateBag,
  Paddock → Cage, GreenhouseZone → SubstrateBag, Paddock в RootTypes.

## Открытые вопросы (на потом — после связки с фронтом и тестов)

- [ ] TopologyRules: пересмотреть после фронта (дети Storage/Reservoir, Cage → Slot?).
- [ ] Capacity/ClimateProfile — сеттеры с валидацией (при рефакторинге Properties).
- [ ] Capabilities: валидация известных значений (soft?).
- [ ] Attach: cycle-check — сервис/БД.
- [ ] LayoutSnapshot: доп. поля ProductionUnitSnapshot, SnapshotID, payload событий —
  когда задействуем.
- [ ] Реализация GeometryAreaProvider (PostGIS ST_Area) — в репозитории.

### 1.4. Category для animals/mushrooms — закрыто
- [x] Category расширена: PLANT (11), ANIMAL (7: CATTLE/POULTRY/RABBIT/SHEEP/PIG/BEE/FISH),
  MUSHROOM (2: EDIBLE/MEDICINAL).
- [x] Category.IsValidFor(kind) — проверка в New.
- [x] Category.IsValid() — удалён.
- [x] Create: убрана дублирующая проверка category.IsValid().
- [x] Family — обязателен для всех Kind (оставлено).
- [x] Тесты: category_test.go (IsValidFor), item_test.go (mismatch/ok).
- [ ] ВАЖНО: фронт должен знать — category теперь зависит от Kind.
  Для ANIMAL слать CATTLE/POULTRY/..., для MUSHROOM — EDIBLE/MEDICINAL.
  Одновременно с релизом обновить валидацию на фронте.