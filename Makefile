SHELL := /bin/bash
VERSION ?= dev
GIT_HASH := $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
BUILD_DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
OUTPUT ?= bin/hanabi
LDFLAGS := -X github.com/felrfn/hanabi/internal/build.Version=$(VERSION) -X github.com/felrfn/hanabi/internal/build.GitHash=$(GIT_HASH) -X github.com/felrfn/hanabi/internal/build.BuildDate=$(BUILD_DATE)
GO_BUILD_TAGS ?= embedui

.PHONY: pre-ui ui ui-start build test it e2e e2e-docker lint fmt hooks dev validate validate-ui clean

pre-ui:
	pnpm --dir ui install --frozen-lockfile

ui:
	pnpm --dir ui build

ui-start:
	pnpm --dir ui dev

build: ui
	mkdir -p $(dir $(OUTPUT))
	CGO_ENABLED=1 go build -tags "$(GO_BUILD_TAGS)" -ldflags "$(LDFLAGS)" -o $(OUTPUT) ./cmd/hanabi

validate-ui:
	pnpm --dir ui validate

validate: validate-ui lint

lint:
	go vet ./...

fmt:
	gofmt -w cmd internal pkg
	pnpm --dir ui exec biome check --write .

test:
	CGO_ENABLED=1 go test ./...
	pnpm --dir ui test

it:
	CGO_ENABLED=1 go test ./...

e2e:
	@echo "E2E tests are introduced with the publishing workflow."

e2e-docker:
	docker build -f docker/build/Dockerfile -t hanabi:test .
	@echo "Container smoke test requires Docker Compose or a running daemon."

hooks:
	git config core.hooksPath .githooks

dev:
	docker compose -f docker/dev/compose.yaml up -d --build

clean:
	rm -rf bin internal/web/dist ui/dist ui/build
