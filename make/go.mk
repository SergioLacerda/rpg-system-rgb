##@ Go

.PHONY: fmt fmt-check test test-race test-arch mod-verify cover cover-check vet lint lint-fix vuln-go validate generate bundle go-file-size-report mutation-core coverage-inventory

fmt: FORCE ## Format Go code
	$(GOENV) $(GO) fmt ./...

fmt-check: FORCE ## Check Go formatting without modifying files
	@go_files=$$(git ls-files '*.go' 2>/dev/null | while IFS= read -r f; do [ -f "$$f" ] && printf '%s\n' "$$f"; done || find . -path './.git' -prune -o -type f -name '*.go' -print); \
	if [ -z "$$go_files" ]; then exit 0; fi; \
	unformatted=$$(printf '%s\n' "$$go_files" | xargs gofmt -l); \
	if [ -n "$$unformatted" ]; then \
		echo "Go files need formatting:"; \
		printf '%s\n' "$$unformatted"; \
		exit 1; \
	fi

test: FORCE ## Run all Go tests with race detector
	$(GOENV) $(GO) test -race ./...

test-race: test FORCE ## Alias for running all Go tests with race detector

mod-verify: FORCE ## Verify Go module checksums and go.mod tidiness
	$(GOENV) $(GO) mod verify
	$(GOENV) $(GO) mod tidy -diff

test-arch: FORCE ## Run architecture tests
	$(GOENV) $(GO) test ./tests/architecture/ -v

cover: FORCE ## Generate and print Go coverage summary
	@mkdir -p tmp/rpg-system-rgb
	$(GOENV) $(GO) test ./... -coverprofile=$(CURDIR)/tmp/rpg-system-rgb/coverage.out
	$(GOENV) $(GO) tool cover -func=$(CURDIR)/tmp/rpg-system-rgb/coverage.out | tail -5

cover-check: FORCE ## Enforce per-package Go coverage floors
	COMPONENTS_COVER_THRESHOLD="$(COMPONENTS_COVER_THRESHOLD)" \
	BUNDLES_COVER_THRESHOLD="$(BUNDLES_COVER_THRESHOLD)" \
	CORE_COVER_THRESHOLD="$(CORE_COVER_THRESHOLD)" \
	FIXTURES_COVER_THRESHOLD="$(FIXTURES_COVER_THRESHOLD)" \
	MAKER_COVER_THRESHOLD="$(MAKER_COVER_THRESHOLD)" \
	SPECIALIST_COVER_THRESHOLD="$(SPECIALIST_COVER_THRESHOLD)" \
	TOOLING_COVER_THRESHOLD="$(TOOLING_COVER_THRESHOLD)" \
	PUBLICATION_COVER_THRESHOLD="$(PUBLICATION_COVER_THRESHOLD)" \
	APP_COVER_THRESHOLD="$(APP_COVER_THRESHOLD)" \
	CLI_COVER_THRESHOLD="$(CLI_COVER_THRESHOLD)" \
	TOOLING_CLI_COVER_THRESHOLD="$(TOOLING_CLI_COVER_THRESHOLD)" \
	SKILLPKG_COVER_THRESHOLD="$(SKILLPKG_COVER_THRESHOLD)" \
	GO="$(GO)" GOCACHE="$(GOCACHE)" scripts/ci/check-go-coverage.sh

mutation-core: FORCE ## Run mutation smoke checks for internal/components/core
	GO="$(GO)" GOCACHE="$(GOCACHE)" scripts/ci/mutation-core.sh

coverage-inventory: FORCE ## Report advanced coverage counts (mutation, golden, BDD, mirrors)
	scripts/ci/coverage-inventory.sh

vet: FORCE ## Run go vet
	$(GOENV) $(GO) vet ./...

lint: FORCE ## Run golangci-lint
	@if [ -x "$(GOLANGCI)" ]; then \
		$(GOENV) "$(GOLANGCI)" run ./...; \
	else \
		echo "golangci-lint not found at $(GOLANGCI); install: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)" >&2; \
		exit 1; \
	fi

lint-fix: FORCE ## Auto-fix Go lint issues (golangci-lint --fix)
	@if [ -x "$(GOLANGCI)" ]; then \
		$(GOENV) "$(GOLANGCI)" run --fix ./...; \
	else \
		echo "golangci-lint not found; install: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)"; \
		exit 1; \
	fi

vuln-go: FORCE ## Scan Go modules for known vulnerabilities (govulncheck)
	$(GOENV) $(GO) run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

validate: FORCE ## Validate generated RGB content
	$(GOENV) $(GO) run ./cmd/rgb validate

generate: FORCE ## Generate RGB content artifacts
	$(GOENV) $(GO) run ./cmd/rgb generate

bundle: FORCE ## Bundle RGB content artifacts
	$(GOENV) $(GO) run ./cmd/rgb bundle

# Informational report; execution and input errors still fail the target.
go-file-size-report: FORCE ## Report non-test Go files over GO_FILE_SIZE_LIMIT lines
	@bash scripts/ci/go-file-size-report.sh "$(GO_FILE_SIZE_LIMIT)"

# --- Namespaced aliases (additive, non-breaking) ---
.PHONY: go.fmt go.fmt-check go.test go.test-race go.test-arch go.mod-verify go.cover go.cover-check \
  go.vet go.lint go.lint-fix go.vuln go.validate go.generate go.bundle \
  go.file-size-report go.mutation go.coverage-inventory
go.fmt: fmt
go.fmt-check: fmt-check
go.test: test
go.test-race: test-race
go.test-arch: test-arch
go.mod-verify: mod-verify
go.cover: cover
go.cover-check: cover-check
go.vet: vet
go.lint: lint
go.lint-fix: lint-fix
go.vuln: vuln-go
go.validate: validate
go.generate: generate
go.bundle: bundle
go.file-size-report: go-file-size-report
go.mutation: mutation-core
go.coverage-inventory: coverage-inventory
