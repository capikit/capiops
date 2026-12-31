VERSION ?= $(shell git describe --tags --match 'v*' --always --dirty 2>/dev/null || echo dev)
# The day is of the commit, and not of the build, so whoever builds it again has the same file.
COMMIT := $(shell git rev-parse HEAD 2>/dev/null)
DAY := $(shell TZ=UTC git log -1 --format=%cd --date=format-local:%Y-%m-%d 2>/dev/null)
IN := github.com/capikit/capiops/internal/cli
LDFLAGS := -s -w -X $(IN).version=$(VERSION) -X $(IN).commit=$(COMMIT) -X $(IN).day=$(DAY)
GO := $(shell sed -n 's/^go //p' go.mod)
BUNDLE := internal/bundle/bin

WEB := internal/ui/web
UI := internal/ui/dist/app/index.html

.PHONY: help build helpers ui image release sign-release modules check-modules raise-modules try-modules sign-modules test test-quick test-root check fmt

help: ## Show the commands
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-13s %s\n", $$1, $$2}'

build: helpers ui ## Build capiops in dist/cops
	CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)' -o dist/cops ./cmd/cops

helpers: ## Build the program that goes to the hosts
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags '-s -w' -o $(BUNDLE)/helper-linux-amd64 ./cmd/helper
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -buildvcs=false -ldflags '-s -w' -o $(BUNDLE)/helper-linux-arm64 ./cmd/helper

ui: $(UI) ## Build the web interface, with Bun

# Only when something of it changed.
$(UI): $(shell find $(WEB)/src $(WEB)/static -type f) $(WEB)/package.json $(WEB)/bun.lock $(WEB)/vite.config.ts
	cd $(WEB) && bun install --frozen-lockfile && bun --bun run build
	@touch $@

image: ## Build the Docker image, as capiops:VERSION
	docker build --build-arg VERSION=$(VERSION) -t capiops:$(VERSION) .

# The same source gives the same files anywhere, so that who signs can compare.
release: helpers ui ## Build the files of a release, in dist/release
	mkdir -p dist/release
	: > dist/release/SHA256SUMS
	for arch in amd64 arm64; do \
		CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build -trimpath -buildvcs=false -ldflags '$(LDFLAGS)' -o dist/release/capiops_linux_$$arch ./cmd/cops || exit 1; \
		(cd dist/release && sha256sum capiops_linux_$$arch >> SHA256SUMS); \
	done

sign-release: ## Sign a published release: make sign-release VERSION=v1.2.3 (only who has the key)
	scripts/sign-release.sh $(VERSION)

modules: ## Build the official modules, in dist/modules
	GOTOOLCHAIN=go$(GO) go run ./scripts/modules build dist/modules

check-modules: ## Check that each official module that changed since main has a new version
	scripts/check-modules.sh check

raise-modules: ## Give a new version to each official module that changed since main
	scripts/check-modules.sh raise

try-modules: helpers ui ## Try the official modules of this source, before they are published
	go run ./scripts/modules try

sign-modules: ## Sign the list of the official modules and send it (only who has the key)
	scripts/sign-modules.sh

test: helpers ## Run the tests
	go test -race $$(go list ./... | grep -v /release-sign)
	go test ./scripts/release-sign # opening a key is slow on purpose, and with -race takes minutes

test-quick: helpers ## Run the tests without looking for races, which is much faster
	go test ./...

test-root: helpers ## Run the tests that need root, in a container
	docker run --rm -v "$(CURDIR)":/src:ro -w /src golang:$(GO)-alpine sh -c 'apk add -q --no-cache git bash && go test ./internal/helper ./internal/core ./internal/remote -run "Root|Resolve|Place|Git"'

check: test ## Tests, vet and formatting
	go vet ./...
	@test -z "$$(gofmt -l cmd internal pkg modules templates scripts deploy)" || { gofmt -l cmd internal pkg modules templates scripts deploy; exit 1; }
	cd $(WEB) && bun install --frozen-lockfile && bun --bun run check && bun test

fmt: ## Format the code
	gofmt -w cmd internal pkg modules templates scripts deploy
	cd $(WEB) && bun --bun run format
