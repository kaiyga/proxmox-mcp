VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build test lint tidy clean catalog

build:
	CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)' -o bin/proxmox-mcp ./cmd/proxmox-mcp

test:
	go test -race ./...

lint:
	go vet ./...
	golangci-lint run

tidy:
	go mod tidy

clean:
	rm -rf bin

# Regenerate the embedded route catalog from an apidoc.js file, e.g.
#   make catalog PRODUCT=pve APIDOC=apidoc.js
# (apidoc.js: https://pve.proxmox.com/pve-docs/api-viewer/apidoc.js)
PRODUCT ?= pve
catalog:
	go run ./tools/genapidoc -product $(PRODUCT) -in $(APIDOC)
