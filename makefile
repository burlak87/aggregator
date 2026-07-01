# DSN для миграций; переопределяется: make migrate-up DATABASE_URL=...
DATABASE_URL ?= postgres://postgres:postgres@localhost:5434/aggregator?sslmode=disable
MIGRATE = $(shell go env GOPATH)/bin/migrate

.PHONY: migrate-install migrate-up migrate-down migrate-version build run

migrate-install:
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.19.1

migrate-up:
	$(MIGRATE) -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	$(MIGRATE) -path migrations -database "$(DATABASE_URL)" down -all

migrate-version:
	$(MIGRATE) -path migrations -database "$(DATABASE_URL)" version

build:
	go build ./...

run:
	go run ./cmd
