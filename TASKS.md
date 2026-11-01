# Spatial — чеклист правок

## Сделано

- [x] BuildCode: формат `{parent_code}-{type}{seq:02d}`.
- [x] Position в NewProps → nil.
- [x] FarmID → OwnerID везде (агрегат, репозиторий, миграция).
- [x] Индексы: дубли убраны, partial unique для sequence.
- [x] snapshot_repository.go (пустой) — удалён.
- [x] Attach + новые ошибки (ErrCrossOwner, ErrTopologyRulesRequired).
- [x] LayoutSchema.Elements.
- [x] AreaCalculator (сервис) + GeometryAreaProvider (интерфейс).
- [x] Агрегат больше не считает Area (SetGeometry/AddDimensions).
- [x] Статусы: идемпотентность (no-op без события), архивный → ErrAlreadyArchived,
  переходы любые.
- [x] Схема домена: spatial.* в миграциях.

## Открытые вопросы (на потом)

- [ ] AddDimensions / Area — закрыт выносом в AreaCalculator.
- [ ] Capacity/ClimateProfile — сеттеры с валидацией (при рефакторинге Properties).
- [ ] Capabilities: валидация известных значений (soft?).
- [ ] Attach: cycle-check — сервис/БД.
- [ ] TopologyRules: дети Container/Storage/Reservoir; новые типы
  (PADDOCK/CAGE/SUBSTRATE_BAG); CanBeRoot в интерфейсе.
- [ ] LayoutSnapshot: доп. поля ProductionUnitSnapshot, SnapshotID, payload событий —
  когда задействуем.
- [ ] Реализация GeometryAreaProvider (PostGIS ST_Area) — в репозитории.

## Catalog — рефакторинг после spatial

- [ ] Validate() профилей — инвертированные IsValid() поправлены (сделано).
- [ ] YieldPotential.Validate / EnvironmentTolerance.Validate — дописать или удалить.
- [ ] Дубли BreedProfile/HusbandryProfile, MycologyProfile/StrainProfile.
- [ ] Category: только растения или общая.
- [ ] VariantType ↔ Kind — проверять соответствие.
- [ ] SetGrowingProfile/SetVariantProfile — вызывать Validate() в сеттере.
- [ ] Archive() — идемпотентность.
- [ ] Сериализация профилей — дискриминатор + type-switch.