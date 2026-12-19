.DEFAULT_GOAL := help

GO ?= go
GOLANGCI_LINT ?= golangci-lint
GOLAYOUT_TOOL_MODULE ?= tools
GO_LANGUAGE_VERSION := go$(shell awk '$$1 == "go" { print $$2; exit }' go.mod)
export GO GOLANGCI_LINT
override export GOWORK := off
override export GOTOOLCHAIN := local

.PHONY: help setup format check-format test-format license-headers check-license-headers test-license-headers
.PHONY: test race vet lint verify-mod compatibility check build

help:
	@printf '%s\n' 'Usage: make <target>' '' \
	  '  setup                 Resolve and verify pinned golayout tooling' \
	  '  format                Rewrite owned Go files with shared golayout' \
	  '  check-format          Check Go layout without writing' \
	  '  test-format           Test formatter selection and failure handling' \
	  '  license-headers       Refresh owned Go source headers' \
	  '  check-license-headers Check source headers without writes' \
	  '  verify-mod            Check root and tools module tidiness' \
	  '  test                  Run tests with statement coverage' \
	  '  race                  Run shuffled race tests' \
	  '  vet                   Run go vet' \
	  '  lint                  Run golangci-lint' \
	  '  compatibility         Check the minimum Go version' \
	  '  check                 Run the complete quality gate'

setup:
	@GO="$(GO)" bash scripts/format.sh setup "$(CURDIR)" "$(GOLAYOUT_TOOL_MODULE)" "$(GO_LANGUAGE_VERSION)"

format:
	@GO="$(GO)" bash scripts/format.sh write "$(CURDIR)" "$(GOLAYOUT_TOOL_MODULE)" "$(GO_LANGUAGE_VERSION)"

check-format:
	@GO="$(GO)" bash scripts/format.sh check "$(CURDIR)" "$(GOLAYOUT_TOOL_MODULE)" "$(GO_LANGUAGE_VERSION)"

test-format:
	@GO="$(GO)" bash scripts/format_test.sh "$(CURDIR)" "$(GOLAYOUT_TOOL_MODULE)" "$(GO_LANGUAGE_VERSION)"

license-headers:
	@GO="$(GO)" bash scripts/license_headers.sh write "$(CURDIR)" "$(GOLAYOUT_TOOL_MODULE)"

check-license-headers:
	@GO="$(GO)" bash scripts/license_headers.sh check "$(CURDIR)" "$(GOLAYOUT_TOOL_MODULE)"

test-license-headers:
	@GO="$(GO)" bash scripts/license_headers_test.sh "$(abspath $(GOLAYOUT_TOOL_MODULE))"

verify-mod:
	$(GO) mod tidy -diff
	$(GO) -C tools mod tidy -diff

test:
	$(GO) test -cover ./...

race:
	$(GO) test -race -shuffle=on ./...

vet:
	$(GO) vet ./...

lint:
	$(GOLANGCI_LINT) run --timeout=10m

compatibility: verify-mod vet test

check: check-license-headers test-license-headers check-format test-format verify-mod vet test race lint

build:
	$(GO) build ./...

.DEFAULT:
	@printf 'Unknown target: %s. Available targets follow.\n' "$@" >&2
	@$(MAKE) --no-print-directory help
	@exit 2
