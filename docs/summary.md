# Саммари проекта agro-platform (для переезда в новый чат)

## 0. Контекст

- **Стек:** Go (backend), React 18 + Vite + TypeScript (frontend), PostgreSQL + PostGIS, pgx/v5, TanStack Query, Zustand, MapLibre, Turf, react-hook-form + zod.
- **Архитектура:** DDD + CQRS-lite. Домен = Postgres-схема (`spatial.*`, `catalog.*`, `cultivation.*`, `inventory.*`, `weather.*`, `iam.*`, `accounting.*` — когда будет).
- **Внешние ключи между схемами** — оставлены (не изолируем на уровне БД).
- **События** — через `uow` (best-effort после commit; outbox — потом).
- **`WorkHours`** — не в `GrowingPlan`/`Batch` — будет в домене `operations`.
- **`Spacing`** — на `Batch` (не в `VarietyProfile`).
- **`Maturity`** — только на `CultivatedVariant`.
- **Площадь** — в `AreaCalculator` (сервис), не в агрегате.
- **`ProductionUnit.Status`** — вычисляется из `Batch` через события.
- **`Batch` не хранит `lat/lon`** — координаты из `Organization` (или `ProductionUnit.location` — потом).
- **`catalog`** — наддомен: `cultivated` (item/variant) + `material` + `asset` (+ `service` — потом).

## 1. Что сделано

### `spatial`

- `ProductionUnit` — 22 типа: `FIELD`/`PLOT`/`BLOCK`/`BED`/`ROW`/`GREENHOUSE`/`GREENHOUSE_ZONE`/`CONTAINER`/`RACK`/`SHELF`/`VERTICAL_TOWER`/`SLOT`/`POT`/`TRAY`/`NFT_CHANNEL`/`DWC_TANK`/`AEROPONIC_CHAMBER`/`PADDOCK`/`CAGE`/`SUBSTRATE_BAG`/`RESERVOIR`/`STORAGE`.
- `Status` — `growing`/`preparation`/`empty` + `archived_at`.
- `Attach` (с `TopologyRules`), `Occupy`/`Release`/`SetPreparation` (идемпотентны), `Archive`.
- `AreaCalculator` (сервис) — площадь из geometry (PostGIS) или dimensions; `GeometryAreaProvider` (интерфейс).
- `LayoutSchema{Elements}` (было `Beds`).
- `TopologyRules` — `CanAttach` + `CanBeRoot`; `Container → Pot/Slot/Tray/SubstrateBag`; `Paddock → Cage`.
- Миграции: `spatial.production_units` (partial unique для sequence root/child, `parent_id` `ON DELETE RESTRICT`), `spatial.spatial_layout_snapshots` (`owner_id`, `ux_owner_version`).
- **НЕ доделано:** `ProductionUnit.location` (Point) — добавлено в БД, не в домен `ProductionUnit`.

### `catalog`

- `CultivatedItem` (PLANT/MUSHROOM/ANIMAL) + `CultivatedVariant` (VARIETY/BREED/STRAIN) — оставлены как есть.
- `Category` расширена (CATTLE/POULTRY/RABBIT/SHEEP/PIG/BEE/FISH/EDIBLE/MEDICINAL), `IsValidFor(kind)`.
- `AgronomyProfile` (item) — только `ThermalRequirements`.
- `VarietyProfile` (variant) — `Maturity`/`Yield`/`Tolerance` (без `Spacing`).
- `EnvironmentTolerance` — только `Temperature`/`Humidity` (`*vo.Range`).
- **Новое:** `catalog.materials` (`FERTILIZER`/`PESTICIDE`/`SUBSTRATE`/`SOIL_AMENDMENT`/`SEED_LOT`/`FEED`/`MEDICINE`/`PACKAGING`/`BIOLOGICAL`/`OTHER`) + `catalog.assets` (`EQUIPMENT`/`MACHINERY`/`CONSUMABLE`/`SPARE_PART`/`TOOL`).
- `CatalogRef{Type, ID}` (shared).
- Миграции + application (commands/queries) + API + projections — готовы.
- **НЕ доделано:** фронт `catalog/materials` + `catalog/assets`.

### `cultivation`

- `GrowingPlan` (было `Cycle`) — полностью (домен, миграции `cultivation.growing_plans`, репозиторий, application, API, фронт: создание/детали/редактор этапов/операций/ресурсов).
- `Batch` (было `Planting`) — бэкенд: домен (`planned`/`growing`/`fruiting`/`harvesting`/`completed`/`failed`/`archived`), миграции (`cultivation.batches`, `ux_batches_unit_active`), репозиторий, application (create/start/fruiting/harvesting/complete/fail/archive), queries (get/list), event handlers (`started` → `unit.Occupy()`, `completed`/`failed` → `unit.Release()`, `planned` → `unit.SetPreparation()`).
- **НЕ доделано:** фронт `Batch` (страницы, модалка создания — частично).

### `inventory`

- `StockItem` — домен (`Add`/`WriteOff`/`Adjust`/`Archive`), миграция (`inventory.stock_items`), репозиторий, application (create/add/write_off/adjust/archive + get/list), API, projections.
- `Unit` — enum (`KG`/`L`/`PCS`/`PACK`/`M`/`TON`).
- **НЕ доделано:** фронт (мок → API), `StockMovement` (журнал движений), `CatalogRef` (ссылка на каталог).

### `weather`

- `Location` (ячейка 0.1°, B-tree `UNIQUE` + generated `cell_lat`/`cell_lon`), `Record` (CURRENT/FORECAST/HISTORICAL).
- `WeatherProvider` (Open-Meteo), `WeatherService` (`GetCurrent`/`GetForecast`/`GetHistorical`), `GDDService` (`Calculate` + `predictHarvest`).
- `iam.organizations.location` (Point) + `location_id` (FK на `weather.locations`), `EventOrganizationCreated` → `FindOrCreateCell` → `SetLocationID`.
- **НЕ доделано:** `weather.get_current_for_org` / `get_forecast_for_org` (queries для организации), фронт `WeatherPage`, `GDDService` — `lat/lon` пока в запросе (не из `Organization`).

### `accounting`

- **Только фронт** (мок): `PurchaseBill`, `BillItem`, `Supplier`, `BillStatus`, `BillCategory`, `BillAttachment`; `bills-page` (список + сводка месяц/год), `bill-page` (деталь), `create-bill-modal` (с загрузкой файлов, live-суммами).
- **Бэкенда нет.**

### `iam`

- `Organization.Location` (`*vo.Geometry`), `LocationID` (`*vo.ID`), `SetLocation` (snap до `CellSize`), `SetLocationID`.
- `OrganizationRepository` — `Save`/`Update`/`FindByID`/... с `location`/`location_id`.
- `OrganizationDTO` — `Location *vo.Geometry`.
- `useCreateOrganization` — упрощён (без оптимистичного обновления).
- `CreateOrganizationModal` — карта + маркер + GeoJSON импорт + редактирование имён полей + автоцентр.

### `shared`

- `vo.CellSize` (0.1°) + `vo.SnapToCell` (в `shared/valueobject`).
- `vo.Geometry` — `NewPoint`/`PointCoords`.
- `ctxkeys.OrgIDFromCtx` (типизированные ключи).
- `LoggingTracer` (pgx `QueryTracer`), `NewPool` через `ParseConfig` + `NewWithConfig`.
- `commands.ErrMissingOrganizationID` / `queries.ErrMissingOrganizationID` / `ErrMissingUserID`.

## 2. Ключевые архитектурные решения

- Домен = Postgres-схема.
- Внешние ключи между схемами — оставлены.
- CQRS-lite (`commands`/`queries` + `uow.Execute`).
- События — через `uow` (best-effort после commit; outbox — потом).
- `WorkHours` — не в `GrowingPlan`/`Batch`, будет в `operations`.
- `Spacing` — на `Batch`.
- `Maturity` — только на `CultivatedVariant`.
- Площадь — в `AreaCalculator` (сервис).
- `ProductionUnit.Status` — вычисляется из `Batch` через события.
- `Batch` не хранит `lat/lon` — из `Organization`.
- `catalog` — наддомен: `cultivated` + `material` + `asset` (+ `service` — потом).

## 3. Что НЕ доделано (открытые задачи)

### 🔴 Критично (долги)

**Ф0 (фундамент):**
- [ ] Перевыпустить `SECRET_JWT`, `KEY`, пароль БД; удалить `.env` из git (`git filter-repo`); `.env.example`.
- [ ] `SECRET_JWT` обязателен (падать на старте); сроки токенов (access 15–60 мин, refresh 7–30 дней); исправить имя `ACCESS_EXPIRY_JWT`.
- [ ] `return` после ошибок в `/auth/register` и `/auth/login`; тест.
- [ ] `planted_at` → `started_at` в `batchRepository.List`; переименовать `planting_repository.go` и миграцию под `batch`; интеграционный тест на `List`.
- [ ] UoW: `defer` с rollback и `recover`; тест с паникой.
- [ ] Типизированные ошибки (`errors.Is/As`); клиенту — общее сообщение, детали в лог.
- [ ] Makefile (`cmd/api`, `migrate-force`, `seed`), `docker-compose.yml` (Postgres+PostGIS), Dockerfile (версия Go, swagger, миграции, non-root).
- [ ] CI: `go vet`, `golangci-lint`, сборка, юнит-тесты.

**Ф1 (надёжность):**
- [ ] Роли (owner/admin/agronom/worker/viewer), декоратор над командами, таблица тестов.
- [ ] Refresh-токены в БД (хеш + `jti`), ротация, logout, перепроверка активности.
- [ ] `http.MaxBytesReader`, rate limit на `/auth/login`, CORS-origin из конфига.
- [ ] Версии агрегатов (`version` + `WHERE version = $n`, 409; `ON CONFLICT` с `owner_id`).
- [ ] Outbox (таблица + relay + retry + dead-letter; идемпотентные обработчики).
- [ ] Фоновые задания (`pg_advisory_lock`).
- [ ] `/healthz`/`/readyz`, метрики Prometheus, OpenTelemetry.
- [ ] Курсорная пагинация (единый формат).
- [ ] `decimal` вместо `float64` (inventory/cultivation).
- [ ] Idempotency-Key для команд (таблица + TTL).
- [ ] Тесты application-слоя (in-memory UoW, фейковые репозитории).

**Ф2 (ядро):**
- [ ] **`operations`** — модуль задач (миграции `operations.tasks`/`operation_events`/`timeline_items`, команды, запросы, таймлайн-проекция, права).
- [ ] **Склад** — журнал движений, нормы расхода из `Resources`, автосписание, приход урожая, минимальный остаток, себестоимость.
- [ ] **Интеграция** — `BatchStarted` → задачи, `TaskCompleted` → `OperationEvent`, `Harvested` → склад; e2e-тест (testcontainers).

### 🟡 Средне (начатое)

- [ ] Фронт `catalog` — `materials`/`assets` (entities + pages).
- [ ] Фронт `inventory` — мок → API.
- [ ] Фронт `Batch` — страницы + модалка.
- [ ] `weather` — `get_current_for_org`/`get_forecast_for_org`, `WeatherPage`, GDD из `Organization.location`.
- [ ] `accounting` — бэкенд.
- [ ] `StockMovement` — журнал движений `inventory`.
- [ ] `CatalogRef` — ссылка `inventory.StockItem` → `catalog`.

### 🟢 Потом

- [ ] Ф3: `farming` (протоколы, BBCH, диагностика), `analytics` (урожайность, себестоимость).
- [ ] Ф4: PWA, веб-кабинет.
- [ ] Ф5: `environment`/`automation` (датчики, правила).
- [ ] `catalog/service` — услуги.
- [ ] `ProductionUnit.location` — в домен.

## 4. Что взять в новый чат

**Обязательно:**
1. Этот саммари.
2. `Дорожная карта развития agro-platform.md` (целиком).
3. `tree -L 3 internal/` (структура).
4. `go.mod`.
5. Ключевые файлы:
   - `internal/domain/shared/valueobject/geometry.go`.
   - `internal/domain/shared/ctxkeys/ctxkeys.go`.
   - `internal/application/uow/uow.go`.
   - `internal/shared/repository/*` (`RepositoryProvider`, `ErrInvalidProviderType`).
   - `internal/infrastructure/postgres/uow.go`.
   - `internal/application/commands/commands.go` / `queries/queries.go` (Router, Handler, DecoderFunc).
   - `internal/modules/*.go` (все модули — текущие routes).
   - `internal/infrastructure/repository/providers/*.go`.

**Опционально** (если работаем по конкретному домену):
- Домен, над которым работаем.
- Последние миграции.

## 5. С чего начинать в новом чате

**Мой голос — Ф0 (фундамент)**, потому что:
- Критично (секреты, UoW rollback — реальные баги).
- Быстро (1–2 недели).
- Разблокирует Ф1/Ф2.

**Потом** — Ф2 (`operations` + склад + интеграция) — ядро продукта.

**Или** — доделать фронт `catalog`/`inventory`/`Batch`.

## 6. Что сделать прямо сейчас

1. Скопируй этот саммари + дорожную карту + `tree -L 3 internal/` + `go.mod` в новый чат.
2. Скажи, с чего начинаем (Ф0 / фронт / Ф2).
3. Я дам детальный план по выбранной фазе (чеклист, файлы, порядок).