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

.PHONY: help build helpers ui image release new-key sign-release modules check-modules raise-modules try-modules sign-modules test test-quick test-root conformance check-private check fmt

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
	go run github.com/capikit/checks/cmd/licenses ./cmd/cops > dist/release/THIRD_PARTY_NOTICES.txt
	for arch in amd64 arm64; do \
		CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build -trimpath -buildvcs=false -ldflags '$(LDFLAGS)' -o dist/release/capiops_linux_$$arch ./cmd/cops || exit 1; \
	done
	cd dist/release && sha256sum capiops_linux_amd64 capiops_linux_arm64 THIRD_PARTY_NOTICES.txt > SHA256SUMS

new-key: ## Make the key that signs the releases, only once
	@go run ./tools/release new-key

# The version is said by who signs, and never the one that git describes.
sign-release: ## Sign a published release: make sign-release VERSION=v1.2.3 (only who has the key)
ifeq ($(origin VERSION),file)
	@echo 'Say which version to sign: make sign-release VERSION=v1.2.3' >&2; exit 1
else
	@go run ./tools/release sign '$(VERSION)'
endif

modules: ## Build the official modules, in dist/modules
	GOTOOLCHAIN=go$(GO) go run ./tools/modules build dist/modules

check-modules: ## Check that each official module that changed since main has a new version
	GOTOOLCHAIN=go$(GO) go run ./tools/modules check

raise-modules: ## Give a new version to each official module that changed since main
	GOTOOLCHAIN=go$(GO) go run ./tools/modules raise

try-modules: helpers ui ## Try the official modules of this source, before they are published
	go run ./tools/modules try

sign-modules: ## Sign the list of the official modules and send it (only who has the key)
	@go run ./tools/release modules

test: helpers ## Run the tests
	go test -race ./...

test-quick: helpers ## Run the tests without looking for races, which is much faster
	go test ./...

test-root: helpers ## Run the tests that need root, in a container
	docker run --rm -v "$(CURDIR)":/src:ro -w /src golang:$(GO)-alpine sh -c 'apk add -q --no-cache git bash && go test ./internal/helper ./internal/core ./internal/remote ./internal/service -run "Root|Resolve|Place|Git"'

conformance: ## Try an SDK of any language: make conformance PROGRAM='python3 my_example.py'
	@go run ./tools/conformance $(PROGRAM)

BASE ?= origin/main
check-private: ## Look for private data in the commits since main, or in all of them: make check-private BASE=all
	@go run ./tools/private $(BASE) HEAD

check: test ## Tests, vet and formatting
	go vet ./...
	@test -z "$$(gofmt -l cmd internal pkg modules templates tools deploy)" || { gofmt -l cmd internal pkg modules templates tools deploy; exit 1; }
	cd $(WEB) && bun install --frozen-lockfile && bun --bun run check && bun test

fmt: ## Format the code
	gofmt -w cmd internal pkg modules templates tools deploy
	cd $(WEB) && bun --bun run format
