SHELL := /usr/bin/env bash
.DEFAULT_GOAL := help

APP_NAME ?= aggregator
WEB_DIR ?= web
COMPOSE ?= docker compose

APP_PORT ?= 8081
WEB_PORT ?= 5173
POSTGRES_PORT ?= 5434
REDIS_PORT ?= 6379

POSTGRES_USER ?= postgres
POSTGRES_PASSWORD ?= postgres
POSTGRES_DB ?= aggregator
DATABASE_URL ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable
POSTGRES_DSN ?= $(DATABASE_URL)
REDIS_ADDR ?= localhost:$(REDIS_PORT)
MIGRATE ?= $(shell go env GOPATH)/bin/migrate
SITE_URL ?= https://job-aggregator.local

DEV_BACKEND_ENV = \
	ENV=development \
	HTTP_PORT=:$(APP_PORT) \
	POSTGRES_DSN="$(POSTGRES_DSN)" \
	REDIS_ADDR="$(REDIS_ADDR)" \
	CORS_ORIGINS=http://localhost:$(WEB_PORT),http://127.0.0.1:$(WEB_PORT) \
	OAUTH_REDIRECT_BASE=http://localhost:$(APP_PORT) \
	FRONTEND_URL=http://localhost:$(WEB_PORT) \
	APP_URL=http://localhost:$(APP_PORT)

COMPOSE_ENV = \
	APP_PORT=$(APP_PORT) \
	POSTGRES_PORT=$(POSTGRES_PORT) \
	REDIS_PORT=$(REDIS_PORT) \
	POSTGRES_USER=$(POSTGRES_USER) \
	POSTGRES_PASSWORD=$(POSTGRES_PASSWORD) \
	POSTGRES_DB=$(POSTGRES_DB) \
	CORS_ORIGINS=http://localhost:$(WEB_PORT),http://127.0.0.1:$(WEB_PORT) \
	OAUTH_REDIRECT_BASE=http://localhost:$(APP_PORT) \
	FRONTEND_URL=http://localhost:$(WEB_PORT) \
	APP_URL=http://localhost:$(APP_PORT)

.PHONY: help doctor deps web-deps migrate-install migrate-up migrate-down migrate-version migrate-force \
	infra-up infra-down infra-restart compose-up compose-down compose-build compose-logs compose-ps \
	dev dev-backend dev-web run build test test-unit test-integration vet fmt lint \
	web-dev web-build web-build-prerender web-build-ssr web-preview \
	prod-build prod-prerender prod-ssr prod-package clean health

help:
	@printf "\n$(APP_NAME) Makefile\n\n"
	@printf "Локальная разработка:\n"
	@printf "  make deps                 установить Go/Web зависимости\n"
	@printf "  make infra-up             поднять postgres/redis через docker compose\n"
	@printf "  make migrate-up           применить миграции к DATABASE_URL\n"
	@printf "  make dev                  запустить backend :$(APP_PORT) и frontend :$(WEB_PORT)\n"
	@printf "  make dev-backend          только backend на :$(APP_PORT)\n"
	@printf "  make dev-web              только Vite на :$(WEB_PORT)\n"
	@printf "  make health               проверить backend /health\n\n"
	@printf "Проверки:\n"
	@printf "  make test                 go test ./...\n"
	@printf "  make web-build            production build frontend\n"
	@printf "  make web-build-prerender  build + SEO prerender + sitemap\n"
	@printf "  make web-build-ssr        SSR bundle в web/dist/server\n"
	@printf "  make prod-build           backend build + frontend prerender + SSR bundle\n\n"
	@printf "Docker/production:\n"
	@printf "  make compose-up           собрать и поднять app/postgres/redis\n"
	@printf "  make compose-logs         логи compose\n"
	@printf "  make prod-package         собрать Docker image $(APP_NAME):local\n\n"
	@printf "Переменные: APP_PORT=$(APP_PORT), WEB_PORT=$(WEB_PORT), POSTGRES_PORT=$(POSTGRES_PORT), DATABASE_URL=...\n\n"

doctor:
	@command -v go >/dev/null && go version
	@command -v npm >/dev/null && npm --version
	@command -v docker >/dev/null && docker --version
	@$(COMPOSE) version

deps: web-deps
	go mod download

web-deps:
	cd $(WEB_DIR) && npm ci

migrate-install:
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.19.1

migrate-up:
	$(MIGRATE) -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	$(MIGRATE) -path migrations -database "$(DATABASE_URL)" down -all

migrate-version:
	$(MIGRATE) -path migrations -database "$(DATABASE_URL)" version

migrate-force:
	@test -n "$(VERSION)" || (echo "Usage: make migrate-force VERSION=23" && exit 1)
	$(MIGRATE) -path migrations -database "$(DATABASE_URL)" force $(VERSION)

infra-up:
	$(COMPOSE_ENV) $(COMPOSE) up -d postgres redis

infra-down:
	$(COMPOSE) down

infra-restart: infra-down infra-up

compose-build:
	$(COMPOSE_ENV) $(COMPOSE) build

compose-up:
	$(COMPOSE_ENV) $(COMPOSE) up -d --build

compose-down:
	$(COMPOSE) down

compose-logs:
	$(COMPOSE) logs -f --tail=200

compose-ps:
	$(COMPOSE) ps

dev:
	$(MAKE) -j2 dev-backend dev-web

dev-backend:
	$(DEV_BACKEND_ENV) go run ./cmd

dev-web:
	cd $(WEB_DIR) && VITE_API_TARGET=http://localhost:$(APP_PORT) npm run dev -- --host 127.0.0.1 --port $(WEB_PORT)

run: dev-backend

build:
	go build ./...

test:
	go test ./...

test-unit:
	go test ./internal/handler ./internal/service ./internal/parser ./internal/bot ./pkg/config

test-integration:
	TEST_DATABASE_URL="$(DATABASE_URL)" go test ./internal/repository/ -count=1

vet:
	go vet ./...

fmt:
	gofmt -w cmd internal pkg

lint: vet

web-dev: dev-web

web-build:
	cd $(WEB_DIR) && npm run build

web-build-prerender:
	cd $(WEB_DIR) && SITE_URL=$(SITE_URL) npm run build:prerender

web-build-ssr:
	cd $(WEB_DIR) && npm run build:ssr

web-preview:
	cd $(WEB_DIR) && npm run preview -- --host 127.0.0.1 --port 4173

prod-build: build web-build-prerender web-build-ssr

prod-prerender: web-build-prerender

prod-ssr: web-build-ssr

prod-package:
	docker build -t $(APP_NAME):local .

clean:
	rm -rf $(WEB_DIR)/dist
	go clean

health:
	curl -fsS http://localhost:$(APP_PORT)/health
