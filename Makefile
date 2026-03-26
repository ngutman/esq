SHELL := /bin/bash

.DEFAULT_GOAL := build

.PHONY: build esq fmt fmt-check test lint ci clean

BIN_DIR := $(CURDIR)/bin
BIN := $(BIN_DIR)/esq
CMD := ./cmd/esq
PKGS := ./...

VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT := $(shell git rev-parse --short=12 HEAD 2>/dev/null || echo "")
DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X github.com/ngutman/esq/internal/cmd.version=$(VERSION) -X github.com/ngutman/esq/internal/cmd.commit=$(COMMIT) -X github.com/ngutman/esq/internal/cmd.date=$(DATE)

build:
	@mkdir -p $(BIN_DIR)
	@go build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) $(CMD)

esq: build
	@$(BIN) $(ARGS)

fmt:
	@files=$$(find . -name '*.go' -not -path './.git/*'); \
	if [ -n "$$files" ]; then gofmt -w $$files; fi

fmt-check:
	@test -z "$$(find . -name '*.go' -not -path './.git/*' -print0 | xargs -0 gofmt -l)"

test:
	@go test $(PKGS)

lint:
	@go vet $(PKGS)

ci: fmt-check test lint build

clean:
	@rm -rf $(BIN_DIR) dist coverage.out esq
