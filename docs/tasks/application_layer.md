# Application — чеклист правок

## 0. Блокеры (не собирается / падает)

### 0.1. eventhandlers: Occupy/Release без обработки error
- [ ] `internal/application/eventhandlers/allocation_allocated.go`
    - [ ] `unit.Occupy()` → `if err := unit.Occupy(); err != nil { return nil, err }`
    - [ ] `unit.Release()` → `if err := unit.Release(); err != nil { return nil, err }`

### 0.2. AreaCalculator не внедрён
- [ ] `productionunit.Handler` — добавить поле `areaCalc service.AreaCalculator`
- [ ] `NewProductionUnitHandler(uow, areaCalc)` — новый параметр
- [ ] `MakeSpatialModule` — создать `areaCalc` один раз (нужен `GeometryAreaProvider` из репозитория — пока заглушка/интерфейс)
- [ ] `Create`: после `SetGeometry`/`AddDimensions` вызвать `areaCalc.Calculate(ctx, unit)` и `unit.SetArea(area)` при `ok`
- [ ] `Create` (Children): то же для дочерних (если у них есть geometry/dimensions)
- [ ] `Configure`: после `Generate` — пересчитать площадь для созданных узлов (или внутри `generator.Generate` — обсудить)
- [ ] `Update`: если меняется geometry/dimensions — пересчёт (сейчас `Update` только schema, ок)

### 0.3. spatial.update: nil unit → паника
- [ ] `internal/application/commands/spatial/production_unit/update.go`
    - [ ] после `GetByID` — `if unit == nil { return nil, ErrProductionUnitNotFound }`

### 0.4. spatial.create: Children жёстко pu.Bed
- [ ] `dto.go` — в `Children` добавить `Type pu.ProductionUnitType` (обязательный)
- [ ] `create.go` — использовать `child.Type`, а не `pu.Bed`
- [ ] `create.go` — проверять `topologyRules.CanAttach(unit.Type, child.Type)` до создания
- [ ] `create.go` — `GetNextSequence` внутри цикла по `child.Type` (разные типы → разные счётчики), не один `seq` на всех
- [ ] `create.go` — `BuildCode(unit.Code, child.Type, seq)`

### 0.5. SQL без схемы spatial.*
- [ ] `infrastructure/repository/postgres/spatial/production_unit/*.go` — везде `spatial.production_units`
- [ ] `infrastructure/repository/postgres/spatial/layout_snapshot/repository.go` — `spatial.spatial_layout_snapshots`, `owner_id` (не `farm_id`)
- [ ] `infrastructure/projection/postgres/spatial/production_unit/projection.go` — `spatial.production_units`
- [ ] `infrastructure/projection/postgres/spatial/layout_snapshot/projection.go` — `spatial.spatial_layout_snapshots`, `owner_id`

### 0.6. catalog SQL без схемы catalog.*
- [ ] `infrastructure/repository/postgres/catalog/cultivated_item_repository.go` — `catalog.cultivated_items` (уже есть), ок
- [ ] `infrastructure/repository/postgres/catalog/cultivated_variant_repository.go` — `catalog.cultivated_variants` (уже есть), ок
- [ ] `infrastructure/projection/postgres/catalog/*` — `catalog.*` (уже есть), ок
- [ ] Проверить `search_path` (если схемы не в поиске — все SQL должны быть с префиксом)

### 0.7. account SQL без схемы auth.*
- [ ] `infrastructure/repository/postgres/account/organization_repo.go` — везде `auth.auth_organizations`
- [ ] `infrastructure/repository/postgres/account/membership_repo.go` — везде `auth.auth_memberships`
- [ ] `infrastructure/repository/postgres/account/user_repo.go` — везде `auth.auth_users`
- [ ] `organization_repo.List` — `FROM organizations o` → `FROM auth.auth_organizations o`
- [ ] `user_repo.List` — `FROM memberships m` → `FROM auth.auth_memberships m`

### 0.8. layout_snapshot repo: farm_id → owner_id
- [ ] `layout_snapshot_repository.go` Save/Get/GetLatest — `owner_id` вместо `farm_id`
- [ ] `projection.go` Get/GetLatest — `owner_id` вместо `farm_id`

### 0.9. production_units Save: NULL area при пустой geometry
- [ ] `repository/postgres/spatial/production_unit/save.go` — `COALESCE($6, ST_Area(...), 0)` (fallback 0) или обрабатывать `areaArg == nil && geomArg == nil` в коде

---

## 1. Важное (логика)

### 1.1. catalog: Exists игнорирует err
- [ ] `commands/catalog/cultivated_item/create.go` — `exist, err := ...Exists(...); if err != nil { return nil, err }`
- [ ] `commands/catalog/cultivated_variant/create.go` — то же

### 1.2. spatial.archive: не проверяет внуков
- [ ] `commands/spatial/production_unit/archive.go` — для каждого неархивного ребёнка проверить, что у него нет неархивных детей (или рекурсивно). Решить: каскадная архивация или запрет.
- [ ] (обсудить) `Archive` в агрегате — стоит ли `ErrHasActiveChildren` проверять в домене (через `GetChildren` — нет доступа), или в сервисе (как сейчас). Оставить в сервисе.

### 1.3. Account: строковые ошибки
- [ ] `switch.go` — `errors.New("you don't have access to this organization")` → доменная `ErrNoAccessToOrganization` (в `domain/account/repository` или `aggregate/organization`)
- [ ] `switch.go` — `errors.New("membership is not active")` → `ErrMembershipInactive`

### 1.4. catalog: Category для animals/mushrooms
- [ ] Обсудить: `CreateItemCommand.Category` обязателен для всех `Kind`. Если Category только для растений — `validate:"required_if=Kind PLANT"` или проверка в `New`.
- [ ] Пока оставить как есть (общая Category), но пометить.

### 1.5. catalog: Archive без идемпотентности
- [ ] `CultivatedItem.Archive()` / `CultivatedVariant.Archive()` — вернуть `error`, `ErrAlreadyArchived` (унифицировать с `ProductionUnit`). Сейчас в domain — `void`, в application — без проверки.
- [ ] `commands/catalog/*/archive.go` — обработать `ErrAlreadyArchived`

### 1.6. spatial.configure: AreaCalculator для созданных узлов
- [ ] `application/services/spatial/unit_layout.go` — `generator.Generate` не считает площадь. После `Generate` в `Configure` — пройтись по созданным узлам и вызвать `areaCalc.Calculate`. Или внедрить `areaCalc` в `generator`.

### 1.7. topologyRules — глобал в create.go
- [ ] `create.go` — `var topologyRules pu.TopologyRules = topology.DefaultTopology{}` → поле в `Handler` (`topology pu.TopologyRules`), внедрять через `NewProductionUnitHandler(uow, areaCalc, topology)`.
- [ ] `unit_layout.go` — `generator.topology` жёстко `DefaultTopology{}` → внедрять через `NewUnitLayoutGenerator(repo, exec, topology)`.

### 1.8. event bus после commit (dual-write)
- [ ] Обсудить: outbox-таблица или «события — best-effort, ошибки логируем, не возвращаем из Execute».
- [ ] Пока оставить, пометить.

### 1.9. spatial.create: GetNextSequence race
- [ ] Обсудить: `SELECT ... FOR UPDATE` / advisory lock / retry на unique violation. Сейчас — `COALESCE(MAX(sequence),0)+1`, race-prone.
- [ ] Пока оставить, пометить (для MVP один пользователь — ок).

### 1.10. spatial.create: Children seq не консистентен с БД
- [ ] Если `Children` содержит разные типы (после 0.4) — `GetNextSequence` для каждого типа, `seq` локально инкрементится, в БД пишется `seq`. Следующий `GetNextSequence` увидит сохранённые. Ок после 0.4.

### 1.11. layouts napshot.Create: production_unit_snapshot неполный
- [ ] Обсудить: добавить `Code`, `Area`, `Geometry`, `Status`, `Sequence`, `Dimensions`, `Position`, `ArchivedAt` (когда снапшот задействован). Пока — оставить.

### 1.12. layouts napshot.Create: AddUnit без валидации
- [ ] `entity/layout_snapshot/aggregate.go` `AddUnit` — проверять `OriginalUnitID != zero`, `Type` валиден, `ParentID` уже добавлен (порядок). Пока — оставить, пометить.

---

## 2. Согласованность слоёв

### 2.1. spatial.create: AreaCalculator для Create/Children
- [ ] См. 0.2.

### 2.2. spatial.create: Position не задаётся
- [ ] `dto.go` `CreateCommand` — добавить `Position *vo.Position` (если фронт захочет)
- [ ] `create.go` — `unit.Properties.Position = cmd.Position` (если задано)

### 2.3. spatial.get_one: orgId без проверки
- [ ] `queries/spatial/production_unit/get_one.go` — `orgId, ok := ...; if !ok { return nil, errors.New("organization_id is required") }`

### 2.4. list_roots: N+1 запросов
- [ ] `projection/production_unit/projection.go` — `ListRoots` вызывает `Tree` для каждого корня. Обсудить: один запрос с рекурсивным CTE от всех корней.
- [ ] Пока оставить, пометить (MVP).

### 2.5. production_unit ListByOwner: нет geometry
- [ ] `repository/postgres/spatial/production_unit/repository.go` — `ListByOwner` не выбирает `geometry` (в `GetByID` — выбирает). Добавить `ST_AsGeoJSON(geometry)` и `GeometryFromJSON`. Или пометить: `ListByOwner` — для снапшотов, geometry не нужна.

### 2.6. production_unit Save: upsert geometry
- [ ] `save.go` — `geometry=excluded.geometry` при `geomArg = nil` → `NULL` (удалит существующую). Обсудить: если geometry не передана — не трогать (`COALESCE`).

### 2.7. layouts napshot projection: farm_id
- [ ] См. 0.8.

### 2.8. queries/projection: ListRoots — ParentID root
- [ ] `projection.go` `ListRoots` — `WHERE parent_id IS NULL AND archived_at IS NULL`. Но `ListRoots` вызывается для owner'а. Ок.
- [ ] `Tree` — `rootID` всегда `!= nil` из `Get`/`ListRoots`. Ветка `$1 IS NULL` не используется. Ок, но помечено.

### 2.9. catalog projection: daysToHarvest
- [ ] `catalog/cultivated_item.go` `Get` — `variant_profile #>> '{variety,Maturity,DaysToHarvest}'` — но `VarietyProfile.Maturity vo.Maturity` (без json-тега `Maturity` → в БД ключ `Maturity`, а не `maturity`). Проверить сериализацию: `marshalVariantProfile` оборачивает в `{"variety": ...}`, поля без json-тегов → `Maturity`, `Spacing`, ... Судя по SQL — `#>> '{variety,Maturity,DaysToHarvest}'` — ок, если `vo.Maturity.DaysToHarvest` (без тега).
- [ ] Проверить на реальных данных (интеграционный тест).

---

## 3. Мелочи

### 3.1. commands/queries Router: несогласованность Dispatch
- [ ] `commands/router_impl.go` `Dispatch` не декодирует (декодер снаружи), `queries/router_impl.go` `Dispatch` декодирует. Унифицировать.
- [ ] `commands/errors.go` — добавить `ErrCommandNotFound` (сейчас `errors.New("command handler not found")`)

### 3.2. Module: создание хендлеров несколько раз
- [ ] `MakeSpatialModule` — `productionunitCmd.NewProductionUnitHandler(uow)` создаётся 4 раза. Создать один раз.

### 3.3. account.me: N+1
- [ ] `queries/account/me.go` — для каждой org `membershipRepo.FindByUserAndOrganization`. Обсудить: один JOIN-запрос.

### 3.4. auth.login: Update без проверки err
- [ ] `login.go` — `userRepo.Update(ctx, user)` — `err` не проверяется. Добавить.

### 3.5. auth.register: FindByEmail/FindByUsername без обработки err
- [ ] `register.go` — `if existing, _ := ...` — `_` игнорируется. Если БД упала — `existing == nil`. Обработать `err != nil && !errors.Is(err, ErrUserNotFound)`.

### 3.6. Дублирование decode-профилей
- [ ] `commands/catalog/cultivated_item/create.go` — `decodeGrowingProfile` + `update_profile.go` — тот же. Вынести в общий пакет/функцию.

### 3.7. Context keys — строки
- [ ] Все `ctx.Value("organization_id")` / `ctx.Value("user_id")` — заменить на типизированные ключи (`type ctxKey int; const ctxOrgID ctxKey = iota; ...`). Обсудить: где определять (`internal/shared/ctxkeys` или `internal/interfaces/http/middleware`).

### 3.8. Errors в application — доменные vs application
- [ ] `ErrInvalidCommandType` — ок. `errors.New("organization_id is required")` — строка, повсюду. Вынести в `ErrMissingOrganizationID` / `ErrMissingUserID`.

### 3.9. inmemory catalog — panic("implement me")
- [ ] `infrastructure/repository/inmemory/catalog/*` — все методы `panic`. Либо реализовать (для тестов), либо удалить пакет (не используется — `catalogProvider.inMemory = false`).
- [ ] `catalogProvider.inMemory` — поле есть, но `NewCatalogProvider` всегда `false`. Либо флаг в конструкторе, либо убрать.

### 3.10. catalog.create_item: Description
- [ ] `cmd.Description *string` — задаётся после `New` (`root.Description = *cmd.Description`). Ок, но `New` не принимает `description`. Обсудить: добавить в `New` или оставить сеттер.

### 3.11. auth.login: `if !ok { if !ok {} }` — артефакт
- [ ] `login.go` — убрать пустой `if !ok {}`.

### 3.12. organization_repo.List / user_repo.List — не используются
- [ ] Проверить, используются ли. Если нет — удалить или пометить (сейчас — с багом `FROM organizations`).

---

## 4. Отложено (обсудить после связки с фронтом)

- [ ] Архивация с каскадом (1.2)
- [ ] Dual-write events (1.8)
- [ ] GetNextSequence race (1.9)
- [ ] production_unit_snapshot поля (1.11)
- [ ] AddUnit валидация (1.12)
- [ ] Category для animals (1.4)
- [ ] Catalog Archive идемпотентность (1.5)
- [ ] Typed context keys (3.7)
- [ ] N+1 в ListRoots / account.me (2.4, 3.3)