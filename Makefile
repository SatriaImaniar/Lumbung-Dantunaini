# ==============================================================================
# Lumbung — Makefile
# ==============================================================================

PATH := /usr/local/go/bin:/usr/local/bin:$(PATH)
export PATH

PYTHON ?= python3
GOOSE_DIR := db/migrations
MIGRATOR_DATABASE_URL ?= postgres://lumbung_migrator:dev_migrator_pass@localhost:5432/lumbung?sslmode=disable

.PHONY: help tidy dev build test migrate-up migrate-down sqlc templ css contrast-check lint vuln sec create-admin create-setup-token

tidy:
	go mod tidy

help:
	@echo "Target tersedia: dev, build, test, migrate-up, migrate-down, sqlc, templ, css, contrast-check, lint, vuln, sec, create-admin, create-setup-token"

templ:
	templ generate

sqlc:
	sqlc generate

css:
	tailwindcss -c tailwind.config.js -i web/static/css/input.css -o web/static/css/tailwind.css --minify

migrate-up:
	goose -dir $(GOOSE_DIR) postgres "$(MIGRATOR_DATABASE_URL)" up

migrate-down:
	goose -dir $(GOOSE_DIR) postgres "$(MIGRATOR_DATABASE_URL)" down

build: templ sqlc css
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/lumbung ./cmd/lumbung

dev: templ css
	DEV_MODE=true DATABASE_URL="postgres://lumbung_app:dev_app_pass@localhost:5432/lumbung?sslmode=disable" MIGRATOR_DATABASE_URL="$(MIGRATOR_DATABASE_URL)" go run ./cmd/lumbung

test:
	CGO_ENABLED=1 go test -race -v ./...

contrast-check:
	$(PYTHON) scripts/contrast_check.py

lint:
	golangci-lint run ./...

vuln:
	govulncheck ./...

sec:
	gosec -exclude-generated -exclude-dir=cmd/contrast-check ./...

yaml-check:
	$(PYTHON) -c "import yaml; yaml.safe_load(open('deploy/docker-compose.yml')); print('docker-compose.yml YAML: OK')"

create-admin:
	go run ./cmd/lumbung create-admin

create-setup-token:
	go run ./cmd/lumbung create-setup-token
