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

## Catalog — рефакторинг после spatial

- [ ] Validate() профилей — инвертированные IsValid() поправлены (сделано).
- [ ] YieldPotential.Validate / EnvironmentTolerance.Validate — дописать или удалить.
- [ ] Дубли BreedProfile/HusbandryProfile, MycologyProfile/StrainProfile.
- [ ] Category: только растения или общая.
- [ ] VariantType ↔ Kind — проверять соответствие.
- [ ] SetGrowingProfile/SetVariantProfile — вызывать Validate() в сеттере.
- [ ] Archive() — идемпотентность.
- [ ] Сериализация профилей — дискриминатор + type-switch.