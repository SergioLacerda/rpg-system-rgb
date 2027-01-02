SHELL := bash
.SHELLFLAGS := -eu -o pipefail -c
.DELETE_ON_ERROR:
MAKEFLAGS += --no-print-directory
export MSYS_NO_PATHCONV := 1
export MSYS2_ARG_CONV_EXCL := *

GO ?= go
GO_VERSION ?= 1.27.5
export GOTOOLCHAIN ?= go$(GO_VERSION)

ifeq ($(OS),Windows_NT)
BIN_EXT := .exe
else
BIN_EXT :=
endif
export BIN_EXT

ifeq ($(origin GOCACHE), undefined)
GOCACHE := $(CURDIR)/tmp/rpg-system-rgb/go-build
export GOCACHE
endif
ifeq ($(origin GOLANGCI_LINT_CACHE), undefined)
GOLANGCI_LINT_CACHE := $(CURDIR)/tmp/rpg-system-rgb/golangci-lint
export GOLANGCI_LINT_CACHE
endif
GOENV := GOCACHE=$(GOCACHE) GOLANGCI_LINT_CACHE=$(GOLANGCI_LINT_CACHE)

ifeq ($(origin GOPATH_BIN), undefined)
GOPATH_BIN := $(subst \,/,$(shell GOTOOLCHAIN=local $(GO) env GOPATH 2>/dev/null))/bin
export GOPATH_BIN
endif

GOLANGCI_VERSION ?= v2.16.0
GO_FILE_SIZE_LIMIT ?= 200
ifeq ($(origin GOLANGCI), undefined)
GOLANGCI := $(shell command -v golangci-lint 2>/dev/null || printf '%s' "$(GOPATH_BIN)/golangci-lint$(BIN_EXT)")
export GOLANGCI
endif

GOVULNCHECK_VERSION ?= v1.11.0
ACTIONLINT_VERSION ?= 1.7.12
SHELLCHECK_VERSION ?= 0.12.0
TOOLS_DIR ?= $(CURDIR)/tmp/rpg-system-rgb/tools
TOOLS_BIN_DIR := $(TOOLS_DIR)/bin
ACTIONLINT ?= $(TOOLS_BIN_DIR)/actionlint$(BIN_EXT)
SHELLCHECK ?= $(TOOLS_BIN_DIR)/shellcheck$(BIN_EXT)
BUILD_DIR ?= build
GENERATED_DIR ?= generated
LIBRARY_DIR ?= $(BUILD_DIR)/site
PDF_BASENAME ?= rgb-system-core-v2
PDF_LOCALE ?= pt-br
PDF_PUBLIC_DIR ?= $(GENERATED_DIR)/downloads
PDF_SRC ?=
PDF_SRC_EN ?=
PDF_SRC_PT_BR ?=
PDF_VERSION ?= v2.0
PDF_RELEASE_TAG ?= pdf-core-$(PDF_VERSION)
# Skill packages are rebuilt from source, so they are disposable (ADR-023).
SKILL_PUBLIC_DIR ?= $(BUILD_DIR)/downloads
SKILL_SOURCE_DIR ?= skills/specialist
SKILL_NAME ?= rgb-specialist
SKILL_VERSION ?= v1.1.0
SKILL_MANIFEST ?= $(SKILL_PUBLIC_DIR)/$(SKILL_NAME)-skill-manifest.json
SKILL_CHECKSUMS ?= $(SKILL_PUBLIC_DIR)/$(SKILL_NAME)-SHA256SUMS
MAKER_SKILL_SOURCE_DIR ?= skills/maker
MAKER_SKILL_NAME ?= rgb-maker
MAKER_SKILL_VERSION ?= v1.1.0
MAKER_SKILL_MANIFEST ?= $(SKILL_PUBLIC_DIR)/$(MAKER_SKILL_NAME)-skill-manifest.json
MAKER_SKILL_CHECKSUMS ?= $(SKILL_PUBLIC_DIR)/$(MAKER_SKILL_NAME)-SHA256SUMS
COMPONENTS_COVER_THRESHOLD ?= 90
BUNDLES_COVER_THRESHOLD ?= 90
CORE_COVER_THRESHOLD ?= 90
FIXTURES_COVER_THRESHOLD ?= 90
MAKER_COVER_THRESHOLD ?= 90
SPECIALIST_COVER_THRESHOLD ?= 90
TOOLING_COVER_THRESHOLD ?= 90
PUBLICATION_COVER_THRESHOLD ?= 90
APP_COVER_THRESHOLD ?= 90
CLI_COVER_THRESHOLD ?= 90
TOOLING_CLI_COVER_THRESHOLD ?= 90
SKILLPKG_COVER_THRESHOLD ?= 90

.PHONY: help install install-tools doctor clean-cache review-structure public-artifact-check check-go check-hygiene check-fast check release-check FORCE

.DEFAULT_GOAL := help

FORCE:

##@ Meta & Composite Gates

help: FORCE ## List available targets
	@awk 'BEGIN {FS = ":.*?## "} \
	  /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } \
	  /^[a-zA-Z0-9_.-]+:.*?## / { printf "  \033[36m%-28s\033[0m %s\n", $$1, $$2 }' \
	  $(MAKEFILE_LIST)

install: FORCE ## Build all Go packages and download module dependencies
	$(GOENV) $(GO) build ./...

install-tools: tools-install FORCE ## Install pinned local validation tools

doctor: FORCE ## Check required local tools and caches
	@echo "doctor: checking rpg-system-rgb environment (Go $(GO_VERSION))"
	@$(GO) version
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint version || echo "WARN: golangci-lint not on PATH (fallback: $(GOLANGCI))"
	@test -x "$(ACTIONLINT)" && "$(ACTIONLINT)" -version || echo "info: actionlint not installed yet (run 'make install-tools')"
	@test -x "$(SHELLCHECK)" && "$(SHELLCHECK)" --version | head -n 2 || echo "info: shellcheck not installed yet (run 'make install-tools')"

clean-cache: FORCE ## Remove local execution caches for this project
	rm -rf tmp/rpg-system-rgb

include make/go.mk
include make/docs.mk
include make/release.mk
include make/governance.mk

# Full base-structure review gate. See:
# docs/engineering/base-structure-review-workflow.md
review-structure: vet lint test test-arch validate cover-check FORCE ## Run the full base-structure review gate
	@echo "review-structure: all gates passed"

public-artifact-check: docs-check pdf-editorial-check release-skill-check FORCE ## Validate generated public HTML, PDF, and skill artifacts
	@echo "public-artifact-check: all gates passed"

# Gate groups, split by affinity. Each group is self-sufficient and runnable in
# isolation (CI runs one job per group, with no overlap). check-fast is their union.
check-go: fmt-check vet lint mod-verify test test-arch validate cover-check mutation-core coverage-inventory FORCE ## Run Go gates: format, vet, lint, mod-verify, race tests, architecture, coverage
	@echo "check-go: all gates passed"

check-hygiene: check-publication-runtime check-governance-files FORCE ## Run repository hygiene gates
	@echo "check-hygiene: all gates passed"

check-fast: check-go public-artifact-check check-generated-drift check-hygiene FORCE ## Run the fast local and PR gate (union of all gate groups)
	@echo "check-fast: all gates passed"

check: check-fast lint-yaml lint-shell FORCE ## Run the full development and main gate
	@echo "check: all gates passed"

release-check: check docs-pdf pdf-editorial-check skill-package release-skill-check FORCE ## Run the full release gate
	@echo "release-check: all gates passed"
