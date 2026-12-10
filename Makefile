BINARY  := particulars
MODULE  := github.com/nodelogicau/particulars-cli
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X $(MODULE)/internal/cli.version=$(VERSION)
DIST    := dist

export CGO_ENABLED := 0

.PHONY: all build test lint fmt vet cross clean tidy skill bundle plugin bench-scale

all: build

build:
	go build -trimpath -ldflags '$(LDFLAGS)' -o $(DIST)/$(BINARY) ./cmd/particulars

test:
	go test ./... -count=1

# Scale benchmarks over generated workspaces (100–20,000 claims). Never part
# of `test`; the largest sizes take a few minutes. BENCHTIME=1x for a quick look.
BENCHTIME ?= 5x
bench-scale:
	go test ./internal/query -run '^$$' -bench . -benchtime=$(BENCHTIME) -count=1 -timeout 60m

fmt:
	gofmt -l -w .

vet:
	go vet ./...

lint: vet
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint run ./... || echo "golangci-lint not installed; ran go vet only"

tidy:
	go mod tidy

# Cross-compile matrix matching the release targets.
PLATFORMS := darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64 windows/arm64
cross:
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; ext=""; \
		[ "$$os" = "windows" ] && ext=".exe"; \
		out=$(DIST)/$(BINARY)_$${os}_$${arch}$$ext; \
		echo "  $$out"; \
		GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags '$(LDFLAGS)' -o $$out ./cmd/particulars || exit 1; \
	done

# Regenerate the repo's own installed skill copies from the embedded set. Built
# as VERSION=dev so the committed stamp never churns.
skill:
	$(MAKE) build VERSION=dev
	$(DIST)/$(BINARY) skill install --force

# Claude Desktop extension (.mcpb) from the cross-compiled binaries.
bundle: cross
	sh scripts/build-bundle.sh $(VERSION) $(DIST)

# ChatGPT desktop / Codex plugin (skills only; no binaries inside).
plugin:
	sh scripts/build-plugin.sh $(VERSION) $(DIST)

clean:
	rm -rf $(DIST)
