GO ?= CGO_ENABLED=0 go
BIN := $(shell grep -m1 '^module ' go.mod | awk '{print $$2}' | xargs basename)
DISTFLAGS := -trimpath

.PHONY: build
build:
	$(GO) build $(DISTFLAGS) -o $(BIN) .

.PHONY: dist
dist:
	mkdir -p dists/$(GOOS)/$(GOARCH)
	$(GO) build $(DISTFLAGS) -o dists/$(GOOS)/$(GOARCH)/$(BIN) .

.PHONY: dists
dists:
	GOOS=linux GOARCH=amd64 $(MAKE) dist
	GOOS=linux GOARCH=arm64 $(MAKE) dist
	GOOS=linux GOARCH=386 $(MAKE) dist
	GOOS=linux GOARCH=arm $(MAKE) dist
	GOOS=darwin GOARCH=amd64 $(MAKE) dist
	GOOS=darwin GOARCH=arm64 $(MAKE) dist
	GOOS=windows GOARCH=amd64 $(MAKE) dist
	GOOS=windows GOARCH=arm64 $(MAKE) dist

.PHONY: install
install:
	$(GO) install .
	sudo setcap cap_dac_read_search+ep $${GOBIN:-$$(go env GOPATH)/bin}/$(BIN)
