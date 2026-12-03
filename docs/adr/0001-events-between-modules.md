# ADR 0001: События между модулями

## Статус
Принято (Ф2.1)

## Контекст
Модули (`cultivation`, `operations`, `inventory`, `spatial`, ...) — DDD-домены
в отдельных Postgres-схемах. Прямые вызовы чужих репозиториев создают
циклические зависимости и связывают модули.

## Решение
1. Модули общаются **только через события** (domain events).
2. Событие публикуется в **outbox** (в той же транзакции с агрегатом),
   relay доставляет в **RabbitMQ** (topic exchange `agro.events`).
3. **Payload** — минимальный: только то, что нужно подписчику.
   Никаких «на всякий случай» полей.
4. **Обработчики идемпотентны** по `event_id` (at-least-once доставка).
5. **Порядок** handler'ов на одно событие — как в слайсе (`event.Handlers`).
6. **Routing key** = `event_type` (`cultivation.batch.started`).
7. **События — указатели** (`*TaskCreated`), не значения. Registry
   (`event.Register`) — `func() DomainEvent { return &TaskCreated{} }`.
8. **Единый стиль** имён: `<module>.<aggregate>.<action>`
   (`operations.task.completed`, `cultivation.batch.harvested`).

## Последствия
- (+) Модули слабо связаны, легко добавлять подписчиков.
- (+) Outbox гарантирует, что событие не потеряется.
- (−) At-least-once → нужна идемпотентность (таблица `processed_events` —
  когда перейдём на несколько consumer'ов, в 2.4).
- (−) Сложнее отлаживать (событие идёт через брокер) — но у нас Loki +
  structured logs с `event_id`.