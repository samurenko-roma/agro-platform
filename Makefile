SHELL := /bin/bash
.DEFAULT_GOAL := help

APP_NAME   := agro-platform
CMD_API    := ./cmd/api/main.go
CMD_MIGRATE := ./cmd/migrate/main.go
CMD_SEED   := ./cmd/seed/main.go
COMPOSE    := docker compose -f docker-compose.yml
GO         := go

ifneq (,$(wildcard .env))
include .env
export
endif

# Локальный DSN (порт 5433 — из docker-compose.yml)
DB_DSN ?= postgres://agro:agro123@localhost:5433/agrodb?sslmode=disable

.PHONY: help
help: ## Список команд
	@awk 'BEGIN {FS = ":.*##"; printf "\nИспользование: make \033[36m<target>\033[0m\n\n"} \
	/^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

# ==== Сборка/запуск (локально) ====
.PHONY: build
build: ## Собрать бинарник api
	$(GO) build -o bin/$(APP_NAME)-api $(CMD_API)

.PHONY: run
run: ## Запустить api локально
	$(GO) run $(CMD_API)

# ==== Dev-инфра (только postgres, без traefik/monitoring) ====
.PHONY: up
up: ## Поднять dev-postgres и применить миграции (все модули)
	$(COMPOSE) up -d
	@echo "⏳ ждём postgres..."
	@until $(COMPOSE) exec -T postgres pg_isready -U $${POSTGRES_USER:-agro} -d $${POSTGRES_DB:-agrodb} >/dev/null 2>&1; do sleep 1; done
	@for m in iam catalog spatial cultivation inventory weather; do \
		echo "→ migrate $$m"; \
		$(GO) run $(CMD_MIGRATE) -module=$$m -direction=up -verbose=true || exit 1; \
	done
	@echo "✅ up: готово"

.PHONY: down
down: ## Остановить dev-postgres (данные сохраняются)
	$(COMPOSE) down

.PHONY: down-v
down-v: ## Остановить и удалить volume dev-postgres (ОСТОРОЖНО)
	$(COMPOSE) down -v

.PHONY: logs
logs: ## Логи dev-postgres
	$(COMPOSE) logs -f

# ==== Миграции (через твой cmd/migrate) ====
.PHONY: migrate-up
migrate-up: ## make migrate-up MODULE=catalog
	@if [ -z "$(MODULE)" ]; then echo "Usage: make migrate-up MODULE=catalog"; exit 1; fi
	$(GO) run $(CMD_MIGRATE) -module=$(MODULE) -direction=up -verbose=true

.PHONY: migrate-down
migrate-down: ## make migrate-down MODULE=catalog STEPS=1
	@if [ -z "$(MODULE)" ]; then echo "Usage: make migrate-down MODULE=catalog STEPS=1"; exit 1; fi
	$(GO) run $(CMD_MIGRATE) -module=$(MODULE) -direction=down -steps=$(STEPS) -verbose=true

.PHONY: migrate-force
migrate-force: ## make migrate-force MODULE=catalog VERSION=1
	@if [ -z "$(MODULE)" ] || [ -z "$(VERSION)" ]; then echo "Usage: make migrate-force MODULE=catalog VERSION=1"; exit 1; fi
	$(GO) run $(CMD_MIGRATE) -module=$(MODULE) -force=$(VERSION)

.PHONY: migrate-create
migrate-create: ## make migrate-create MODULE=catalog NAME=add_foo
	@if [ -z "$(MODULE)" ] || [ -z "$(NAME)" ]; then echo "Usage: make migrate-create MODULE=catalog NAME=add_foo"; exit 1; fi
	@mkdir -p ./migrations/$(MODULE)
	@ts=$$(date +%Y%m%d%H%M%S); \
	echo "-- Up: $(NAME)" >  ./migrations/$(MODULE)/$${ts}_$(NAME).up.sql; \
	echo "-- Down: $(NAME)" > ./migrations/$(MODULE)/$${ts}_$(NAME).down.sql; \
	echo "Created: ./migrations/$(MODULE)/$${ts}_$(NAME).up.sql"

.PHONY: migrate-status
migrate-status: ## make migrate-status MODULE=catalog
	@if [ -z "$(MODULE)" ]; then echo "Usage: make migrate-status MODULE=catalog"; exit 1; fi
	psql "$(DB_DSN)" -c "SELECT version, applied_at FROM schema_migrations WHERE module = '$(MODULE)' ORDER BY version;"

# ==== Seed ====
.PHONY: seed
seed: ## Все seed-данные
	$(GO) run $(CMD_SEED) -data=./data -module=all

.PHONY: seed-dry-run
seed-dry-run: ## Проверка seed без записи
	$(GO) run $(CMD_SEED) -data=./data -dry-run -module=all

# ==== Качество ====
.PHONY: test
test: ## Юнит-тесты
	$(GO) test ./...

.PHONY: test-int
test-int: ## Интеграционные (testcontainers, нужен Docker)
	$(GO) test -tags=integration ./...

.PHONY: vet
vet: ## go vet
	$(GO) vet ./...

.PHONY: lint
lint: ## golangci-lint
	golangci-lint run

.PHONY: fmt
fmt: ## go fmt
	$(GO) fmt ./...

.PHONY: tidy
tidy: ## go mod tidy
	$(GO) mod tidy

.PHONY: check
check: vet lint test ## vet + lint + test

# ==== Swagger ====
.PHONY: swagger
swagger: ## Сгенерировать docs/swagger
	swag init \
		-g main.go \
		-d cmd/api,internal/application/commands,internal/application/queries \
		--parseDependency --parseInternal \
		--parseDependencyLevel 3 --parseDepth 3 \
		--output docs/swagger \
		--outputTypes json,yaml

# ==== Docker (прод-образ) ====
.PHONY: docker-build
docker-build: ## Собрать прод-образ api
	docker build -t $(APP_NAME)-api:local -f Dockerfile .

.PHONY: docker-run
docker-run: ## Запустить прод-образ (нужен .env)
	docker run --rm -p 8081:8080 --env-file .env $(APP_NAME)-api:local

.PHONY: check
check:
	go vet ./...
	golangci-lint run --timeout=5m
	go test ./...
