-include .env

LOCAL_BIN := $(CURDIR)/bin
GOLANGCI_LINT_VERSION := v2.12.2
GOCACHE ?= /tmp/go-build-cache
GOMODCACHE ?= /tmp/go-mod-cache
GOLANGCI_LINT_CACHE ?= /tmp/golangci-lint-cache

MIGRATION_DIR ?= migrations
DB_HOST ?= localhost
DB_PORT ?= 5432
DB_EXTERNAL_PORT ?= 5432
DB_DATABASE ?= subscriptions
DB_USER ?= postgres
DB_PASSWORD ?= postgres
DB_SSL_MODE ?= disable

LOCAL_MIGRATION_DSN := "host=$(DB_HOST) port=$(DB_EXTERNAL_PORT) dbname=$(DB_DATABASE) user=$(DB_USER) password=$(DB_PASSWORD) sslmode=$(DB_SSL_MODE)"

.PHONY: install-deps
install-deps:
	mkdir -p $(LOCAL_BIN)
	curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $(LOCAL_BIN) $(GOLANGCI_LINT_VERSION)
	GOCACHE=$(GOCACHE) GOMODCACHE=$(GOMODCACHE) GOBIN=$(LOCAL_BIN) go install github.com/pressly/goose/v3/cmd/goose@latest
	GOCACHE=$(GOCACHE) GOMODCACHE=$(GOMODCACHE) GOBIN=$(LOCAL_BIN) go install golang.org/x/tools/cmd/goimports@latest

.PHONY: lint
lint:
	GOCACHE=$(GOCACHE) GOMODCACHE=$(GOMODCACHE) GOLANGCI_LINT_CACHE=$(GOLANGCI_LINT_CACHE) $(LOCAL_BIN)/golangci-lint run ./...

.PHONY: fix-check
fix-check:
	GOCACHE=$(GOCACHE) GOMODCACHE=$(GOMODCACHE) go fix -diff ./...

.PHONY: test
test:
	GOCACHE=$(GOCACHE) GOMODCACHE=$(GOMODCACHE) go test ./...

.PHONY: check
check: fix-check test lint

.PHONY: build
build:
	GOCACHE=$(GOCACHE) GOMODCACHE=$(GOMODCACHE) go build -o $(LOCAL_BIN)/subscription_service ./cmd/api

.PHONY: migration-create
migration-create:
	$(LOCAL_BIN)/goose -dir $(MIGRATION_DIR) create $(name) sql

.PHONY: migration-status
migration-status:
	$(LOCAL_BIN)/goose -dir $(MIGRATION_DIR) postgres $(LOCAL_MIGRATION_DSN) status -v

.PHONY: migration-up
migration-up:
	$(LOCAL_BIN)/goose -dir $(MIGRATION_DIR) postgres $(LOCAL_MIGRATION_DSN) up -v

.PHONY: migration-down
migration-down:
	$(LOCAL_BIN)/goose -dir $(MIGRATION_DIR) postgres $(LOCAL_MIGRATION_DSN) down -v
