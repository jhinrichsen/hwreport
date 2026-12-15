.DEFAULT_GOAL := help

GO ?= CGO_ENABLED=0 go
LINTER ?= $(GO) run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
BIN := $(shell grep -m1 '^module ' go.mod | awk '{print $$2}' | xargs basename)
DISTFLAGS := -trimpath

.PHONY: help
help: ## Show this help
	@awk 'BEGIN { FS = ":[^#]*##[[:space:]]*" } /^[a-zA-Z0-9_.-]+:.*##/ { printf "  %-12s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

.PHONY: build
build: ## Build the binary for the current platform
	$(GO) build $(DISTFLAGS) -o $(BIN) .

.PHONY: dist
dist: ## Build a distribution binary for GOOS and GOARCH
	mkdir -p dists/$(GOOS)/$(GOARCH)
	$(GO) build $(DISTFLAGS) -o dists/$(GOOS)/$(GOARCH)/$(BIN) .

.PHONY: dists
dists: ## Build distribution binaries for all configured platforms
	GOOS=linux GOARCH=amd64 $(MAKE) dist
	GOOS=linux GOARCH=arm64 $(MAKE) dist
	GOOS=linux GOARCH=386 $(MAKE) dist
	GOOS=linux GOARCH=arm $(MAKE) dist
	GOOS=darwin GOARCH=amd64 $(MAKE) dist
	GOOS=darwin GOARCH=arm64 $(MAKE) dist
	GOOS=windows GOARCH=amd64 $(MAKE) dist
	GOOS=windows GOARCH=arm64 $(MAKE) dist

.PHONY: tidy
tidy: ## Check Go modules, formatting, vet, and lint
	$(GO) mod tidy -diff
	@files=$$(gofmt -l .) && if [ -n "$$files" ]; then printf '%s\n' "$$files"; exit 1; fi
	$(GO) vet ./...
	$(LINTER) run

.PHONY: install
install: ## Install the binary and grant access to DMI tables
	$(GO) install .
	sudo setcap cap_dac_read_search+ep $${GOBIN:-$$(go env GOPATH)/bin}/$(BIN)
