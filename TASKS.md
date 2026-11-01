# Spatial — чеклист правок

## Решено

- [x] BuildCode: формат `{parent_code}-{type}{seq:02d}` (как в коде, не меняем).
- [x] Attach: добавляем, по варианту из обсуждения (см. ниже).
- [x] Element.Id — реальный id дочернего элемента; пока не валидируем.
- [x] Position в NewProps → nil (не {0,0}).
- [x] FarmID → OwnerID везде (агрегат, репозиторий, миграция).
- [x] Индексы: дубли убираем, partial unique для sequence.
- [x] snapshot_repository.go (пустой) — удалить.

## Attach — реализация

- [ ] `func (obj *ProductionUnit) Attach(parent *ProductionUnit, rules TopologyRules) error`
- [ ] Инварианты:
    - [ ] parent == nil → ErrParentNotFound
    - [ ] obj.ParentID != nil → ErrAlreadyHasParent
    - [ ] parent.ArchivedAt != nil → ErrParentArchived
    - [ ] obj.ArchivedAt != nil → ErrAlreadyArchived
    - [ ] rules == nil → ErrTopologyRulesRequired (новая)
    - [ ] !rules.CanAttach(parent.Type, obj.Type) → ErrInvalidHierarchy
    - [ ] obj.OwnerID != parent.OwnerID → ErrCrossOwner (новая)
- [ ] Побочные эффекты: ParentID, UpdatedAt, событие Attached. Code/Sequence не трогаем.
- [ ] Cycle-check: НЕ в агрегате, ответственность сервиса/БД (решим позже).
- [ ] ParentId в New: оставляем (Attach для существующих/перецепки не будет — смена родителя запрещена; Attach используется когда New создан с nil parent, либо когда parent задан при New и Attach подтверждает).

## LayoutSchema

- [ ] `LayoutSchema.Beds []Element` → `Elements []Element`.
- [ ] `Element.Id` — реальный id дочернего ProductionUnit (не валидируем пока).
- [ ] Координаты X/Y/Width/Length — уточнить единицы (метры относительно родителя?) — открыто.
- [ ] Схема только для родительских типов (FIELD, GREENHOUSE, BLOCK, ...), не для листьев — зафиксировать в документации.

## Миграции

### production_units

- [ ] Удалить дубль `idx_production_units_parent` (оставить `idx_production_units_parent_id`).
- [ ] Удалить `idx_production_units_org` (покрывается префиксом `ux_production_units_code (owner_id, code)`).
- [ ] Заменить `ux_production_units_sequence (owner_id, parent_id, type, sequence)` на два partial:
    - [ ] `UNIQUE (owner_id, parent_id, type, sequence) WHERE parent_id IS NOT NULL`
    - [ ] `UNIQUE (owner_id, type, sequence) WHERE parent_id IS NULL`
- [ ] `parent_id` FK — явно `ON DELETE RESTRICT`.
- [ ] Оставить как есть: `owner_id` CASCADE, индексы type/status/archived_at/properties GIN.

### spatial_layout_snapshots

- [ ] `farm_id` → `owner_id UUID NOT NULL REFERENCES auth_organizations(id) ON DELETE CASCADE`.
- [ ] `idx_spatial_layout_snapshots_farm_id` → `idx_spatial_layout_snapshots_owner_id`.
- [ ] `ux_spatial_layout_snapshots_farm_version` → `ux_spatial_layout_snapshots_owner_version`.
- [ ] GIN на units — пока не нужен (только GetLatest), пометить на будущее.

## Домен ProductionUnit — открытые вопросы (решим позже)

- [ ] Статусы: guard'ы на идемпотентность Occupy/Release/SetPreparation, архивный узел.
- [ ] AddDimensions: должен ли пересчитывать Area (тест ждёт 2.4, код не считает).
- [ ] Capacity/ClimateProfile — сеттеры с валидацией (когда переделаем Properties).
- [ ] Capabilities: валидация известных значений (soft?).
- [ ] Attach: cycle-check где (сервис/БД).

## TopologyRules — открытые вопросы

- [ ] Дети для Container/Storage/Reservoir.
- [ ] Новые типы под животноводство/грибы (PADDOCK, CAGE, SUBSTRATE_BAG) — нужно?
- [ ] CanBeRoot в интерфейс TopologyRules или RootTypes остаётся пакетной переменной.

## LayoutSnapshot — отложено (на будущее)

- [ ] Дополнить ProductionUnitSnapshot: Code, Area, Geometry, Status, Sequence, Dimensions, Position, ArchivedAt.
- [ ] SnapshotID — уточнить назначение (id родительского снапшота? избыточен?).
- [ ] AddUnit: валидация OriginalUnitID != zero, порядок parent→child.
- [ ] События LayoutCreated/UnitCaptured — payload (ownerID, version, unit type).
- [ ] Правим ли FarmID→OwnerID в этом релизе или вместе с задействованием снапшота.

## Catalog — отложено (рефакторинг после spatial)

- [ ] Validate() профилей — инвертированные IsValid() поправлены (сделано).
- [ ] YieldPotential.Validate / EnvironmentTolerance.Validate — дописать или удалить.
- [ ] Дубли BreedProfile/HusbandryProfile, MycologyProfile/StrainProfile.
- [ ] Category: только растения или общая.
- [ ] VariantType ↔ Kind — проверять соответствие.
- [ ] SetGrowingProfile/SetVariantProfile — вызывать Validate() в сеттере.
- [ ] Archive() — идемпотентность (унифицировать).
- [ ] Сериализация профилей — дискриминатор + type-switch.