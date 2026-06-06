BINARY     := termplay
PKG        := ./cmd/termplay
VERSION    := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS    := -s -w -X main.version=$(VERSION)
DIST_DIR   := dist

GO         := go
GOOS_LIST  := linux darwin windows
GOARCH_LIST := amd64 arm64

.PHONY: all build build-all test test-race lint vet run clean tidy fmt help

all: build

## build: build for the host platform
build:
	$(GO) build -trimpath -ldflags '$(LDFLAGS)' -o $(BINARY) $(PKG)

## build-all: cross-compile for linux/darwin/windows on amd64+arm64
build-all:
	@rm -rf $(DIST_DIR)
	@mkdir -p $(DIST_DIR)
	@for os in $(GOOS_LIST); do \
	  for arch in $(GOARCH_LIST); do \
	    ext=""; \
	    if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
	    echo "==> $$os/$$arch"; \
	    GOOS=$$os GOARCH=$$arch $(GO) build -trimpath -ldflags '$(LDFLAGS)' \
	      -o $(DIST_DIR)/$(BINARY)-$$os-$$arch$$ext $(PKG) || exit 1; \
	  done; \
	done

## test: run unit tests
test:
	$(GO) test ./...

## test-race: run unit tests with -race
test-race:
	$(GO) test -race ./...

## vet: go vet
vet:
	$(GO) vet ./...

## lint: golangci-lint (optional, ignored if not installed)
lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
	  golangci-lint run; \
	else \
	  echo "golangci-lint not installed, skipping (run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)"; \
	fi

## run: run the player
run: build
	./$(BINARY)

## tidy: go mod tidy
tidy:
	$(GO) mod tidy

## fmt: gofmt
fmt:
	$(GO) fmt ./...

## clean: remove build artifacts
clean:
	rm -f $(BINARY)
	rm -rf $(DIST_DIR)

help:
	@echo "Targets:"
	@grep -E '^## ' Makefile | sed 's/## /  /'
