# RGB PDF Print-Book Migration (Stage 0, ADR-022 & `book.nav.yml`) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Lock the PDF parity target (**R0**) in the existing authoring pipeline, harden the Go regression harness (`--all-pages`, `--full-report`, inline stamp normalization, `file://` link-target gate), record `ADR-022`, and author `docs/core/book.nav.yml` so the Stage 1 Illusionist kit swap is purely mechanical once published.

**Architecture:** All Go changes stay inside `internal/components/tooling` (domain logic), `internal/app` (orchestration), and `cmd/rgb` (CLI flags), preserving ≥ 90% coverage and clean `golangci-lint`. All content and assembly changes stay inside `docs/core/{en,PT-br}`, `docs/adr/`, and `tools/pdfbuild/`, without touching `generated/downloads/` or breaking CI against the currently shipped `v2.0` PDFs.

**Tech Stack:** Go `1.27.4`, GNU Make, Poppler (`pdfinfo`, `pdftotext`, `pdftohtml`, `pdftoppm`), Python 3 (`tools/pdfbuild/combine-html.py`, `test-combine-html`), YAML (`docs/core/book.nav.yml`, `tools/pdfbuild/mkdocs.pdf.yml`).

**Spec:** `docs/superpowers/specs/2026-12-05-pdf-stage0-and-nav-design.md`

## Global Constraints

- Keep `make check-go`, `make check-generated-drift`, `make check-hygiene`, `make release-skill-check`, `make lint-yaml`, and `make lint-shell` green at every task boundary.
- Keep every Go function within 4–20 lines and every Go package at ≥ 90% statement coverage.
- Do not modify `generated/downloads/rgb-system-core-v2-v2.0-*.pdf` or break `make public-artifact-check` on the shipped `v2.0` PDFs.
- Do not reference internal/runtime directories inside `docs/`.
- Position `reference_sheets.md` as a page inside the **Reference / Referência** chapter (7 chapters total, no standalone chapter).
- Never run git state-modifying commands (`git add`, `git commit`, `git push`) autonomously; suggest commit blocks for the user.

## Review Focus

1. **Inline stamps with mixed case and spacing:** `V2.0 - ENGLISH                6456FDB` and ` v2.0 (2026-08-29)` must normalize identically across commits/dates without masking real version or prose diffs (pinned in Task 2).
2. **Relative and `file://` link targets in `pdfinfo -url`:** Both `file:///...` and bare relative targets (e.g. `combat/damage_model.html`) must fail the link-target check, while `#anchor` and `https://...` pass (pinned in Task 3).
3. **`--full-report` with differing line counts:** Must list every differing line plus trailing extra lines instead of stopping at the first mismatch (pinned in Task 2).
4. **Cross-page links with and without fragments in `combine-html.py`:** `../combat/damage_model.html#armor` must rewrite to `#page-combat-damage_model-armor`, while `https://...` and `mailto:...` remain untouched (pinned in Task 5).
5. **`docs/core/book.nav.yml` non-interference with semantic validation:** Adding `book.nav.yml` and `docs/core/{en,PT-br}/reference/reference_sheets.md` must pass `make validate` and `l10n-manifest.v0.1.json` validation cleanly (pinned in Task 4 and Task 6).

---

### Task 1: Record `ADR-022` in `docs/adr/`

**Files:**
- Create: `docs/adr/adr-022-illusionist-print-book-weasyprint-only-rendering.md`
- Modify: `docs/adr/README.md`

**Interfaces:**
- Produces: `docs/adr/adr-022-illusionist-print-book-weasyprint-only-rendering.md` registered in `docs/adr/README.md` (with `Status: Accepted` or `Proposed` matching repo conventions and zero internal path markers).

- [ ] **Step 1: Inspect `docs/adr/README.md` formatting**
  Read `docs/adr/README.md` to match the existing ADR index table/list style.
- [ ] **Step 2: Create `docs/adr/adr-022-illusionist-print-book-weasyprint-only-rendering.md` and update `docs/adr/README.md`**
  Copy the ADR-022 text into `docs/adr/`, ensure all relative links resolve to valid files inside `docs/` (remove/adjust any broken plan link if `docs/plans/2026-12-05-pdf-print-book-migration.md` is not committed, pointing instead to `../superpowers/specs/2026-12-05-pdf-stage0-and-nav-design.md`), and add the ADR-022 entry to `docs/adr/README.md`.
- [ ] **Step 3: Verify `make validate` passes**
  Run: `make validate`
  Expected: `semantic docs validation passed`

---

### Task 2: Harden `pdf_regression.go` (`0.1` inline stamp normalization, `--full-report`, `0.2` `--all-pages`)

**Files:**
- Modify: `internal/components/tooling/pdf_regression.go`
- Modify: `internal/components/tooling/pdf_regression_test.go`
- Modify: `internal/app/pdf_regression.go`
- Modify: `internal/app/wrappers_test.go`
- Modify: `cmd/rgb/main.go`
- Modify: `cmd/rgb/main_test.go`
- Modify: `make/release.mk`

**Interfaces:**
- Produces:
  - `type PDFRegressionOptions struct { AllPages bool; FullReport bool; CheckLinkTargets bool }` in `internal/components/tooling`
  - `func CheckPDFRegressionWithOptions(baseline, candidate string, opts PDFRegressionOptions) error`
  - `func CheckPDFRegressionForReleaseWithOptions(baselineDir, candidateDir, basename, version string, opts PDFRegressionOptions) error`
  - Preserves existing `CheckPDFRegression` and `CheckPDFRegressionForRelease` signatures for backward compatibility.
  - CLI flags on `rgb release pdf-regression-check`: `--all-pages`, `--full-report`, `--check-link-targets` (also exposed via `PDF_REGRESSION_FLAGS` in `make/release.mk`).

- [ ] **Step 1: Write failing tests in `internal/components/tooling/pdf_regression_test.go`**
  Add tests:
  - `TestCheckPDFRegressionTextNormalizesInlineStamps`: baseline contains `"V2.0 - ENGLISH                6456FDB"` and `" v2.0 (2026-08-29)"`, candidate contains `"V2.0 - ENGLISH                deadbeef"` and `" v2.0 (2026-12-05)"` -> passes; real prose change on another line still fails.
  - `TestCheckPDFRegressionFullReportListsAllDiffs`: two differing lines plus an extra line -> error message includes all differing line numbers when `FullReport: true`.
  - `TestCheckPDFRegressionAllPagesComparesBeyondDefaultCap`: 15-page fake PDF with a raster diff on page 14 -> passes with `AllPages: false`, fails on page 14 with `AllPages: true`.
- [ ] **Step 2: Run targeted tests to verify they fail**
  Run: `go test ./internal/components/tooling -run "TestCheckPDFRegression(TextNormalizesInlineStamps|FullReportListsAllDiffs|AllPagesComparesBeyondDefaultCap)" -v`
  Expected: FAIL (compile error / assertion failure).
- [ ] **Step 3: Implement `PDFRegressionOptions`, inline stamp normalization, full-report diffing, and `--all-pages` across `tooling`, `app`, `cmd/rgb`, and `make/release.mk`**
  - Normalize inline tokens in `normalizePDFRegressionLine(line string) string`: replace hex SHAs (`7–40` hex chars) adjacent to a version marker / trailing column and ISO dates inside parentheses `(YYYY-MM-DD)` with canonical placeholders (`<SHA>`, `(<DATE>)`).
  - Keep functions ≤ 20 lines each.
  - Wire `--all-pages`, `--full-report`, `--check-link-targets` in `cmd/rgb/main.go` and `internal/app/pdf_regression.go`, and add CLI flag tests in `cmd/rgb/main_test.go`.
- [ ] **Step 4: Run Go tests and coverage**
  Run: `go test -race ./internal/components/tooling/... ./internal/app/... ./cmd/rgb/...`
  Expected: PASS.

---

### Task 3: Add `pdfinfo -url` link-target gate (`0.3`)

**Files:**
- Modify: `internal/components/tooling/release_artifacts.go` (or a small sibling `internal/components/tooling/pdf_links.go` to stay under file-size bounds)
- Modify: `internal/components/tooling/pdf_regression.go`
- Test: `internal/components/tooling/pdf_regression_test.go`

**Interfaces:**
- Consumes: `runCommand("pdfinfo", "-url", pdf)`
- Produces: `func CheckPDFLinkTargets(pdf string) error` — fails if any extracted URL target is not internal (`#...`) and not `https://...` (specifically rejecting `file://` and relative paths). Wired into `CheckPDFRegressionWithOptions` when `opts.CheckLinkTargets` is true (and available for `CheckReleaseArtifacts` once `v2.0` PDFs are republished in Stage 1).

- [ ] **Step 1: Write failing tests in `internal/components/tooling/pdf_regression_test.go`**
  Add tests:
  - `TestCheckPDFLinkTargetsAllowsInternalAndHTTPS`: `pdfinfo -url` outputs `#page-core-index` and `https://github.com/SergioLacerda/rpg-system-rgb` -> returns `nil`.
  - `TestCheckPDFLinkTargetsRejectsFileAndRelativeURIs`: `pdfinfo -url` outputs `file:///home/sergio/...` and `combat/damage_model.html` -> returns error naming the offending targets.
  - `TestCheckPDFRegressionWithLinkTargetsGateFailsOnFileURI`: `CheckPDFRegressionWithOptions` with `CheckLinkTargets: true` fails when candidate contains `file://`.
- [ ] **Step 2: Run targeted tests to verify they fail**
  Run: `go test ./internal/components/tooling -run "TestCheckPDF.*LinkTargets" -v`
  Expected: FAIL.
- [ ] **Step 3: Implement `CheckPDFLinkTargets(pdf string) error` and wire into `CheckPDFRegressionWithOptions`**
  Parse `pdfinfo -url` output lines (ignoring header lines), check every URI against `#` or `https://` prefixes, and collect/report offending targets cleanly.
- [ ] **Step 4: Run Go tests**
  Run: `go test -race ./internal/components/tooling/...`
  Expected: PASS.

---

### Task 4: Migrate `docs/core` content (`0.7` `reference_sheets.md`, `0.8` `{: .table-caption}`, `0.9` Architecture Decisions)

**Files:**
- Create: `docs/core/en/reference/reference_sheets.md`
- Create: `docs/core/PT-br/reference/reference_sheets.md`
- Modify: `docs/core/semantic/l10n-manifest.v0.1.json`
- Modify: `docs/core/en/weapons/mechanics/weapon_ranges.md:12`
- Modify: `docs/core/PT-br/weapons/mechanics/weapon_ranges.md:12`
- Modify: `docs/core/en/README.md:87-end`
- Modify: `docs/core/PT-br/README.md:88-end`

**Interfaces:**
- Produces:
  - `docs/core/{en,PT-br}/reference/reference_sheets.md` containing the exact rules content currently emitted by `emit_reference_sheets` in `tools/pdfbuild/combine-html.py`, written as clean GFM tables + ordered list.
  - Registered entry in `docs/core/semantic/l10n-manifest.v0.1.json`.
  - Zero `{: .table-caption}` and zero `## Architecture Decisions` / `## Decisões de Arquitetura` in `docs/core/`.

- [ ] **Step 1: Extract exact content of `emit_reference_sheets` from `tools/pdfbuild/combine-html.py`**
  Read `emit_reference_sheets` in `tools/pdfbuild/combine-html.py` so zero rules facts are lost.
- [ ] **Step 2: Author `docs/core/en/reference/reference_sheets.md` and `docs/core/PT-br/reference/reference_sheets.md` and register in `l10n-manifest.v0.1.json`**
- [ ] **Step 3: Remove `{: .table-caption}` from both `weapon_ranges.md` files (`0.8`) and remove `## Architecture Decisions` / `## Decisões de Arquitetura` from both `docs/core/{en,PT-br}/README.md` files (`0.9`)**
- [ ] **Step 4: Verify `make validate` and `make check-generated-drift`**
  Run: `make validate && make check-generated-drift`
  Expected: Both PASS.

---

### Task 5: Update Stage 0 Python combiner, cover, nav, and unit tests (`0.4`, `0.5`, `0.6`, `0.7`)

**Files:**
- Modify: `tools/pdfbuild/combine-html.py`
- Modify: `tools/pdfbuild/cover.html`
- Modify: `tools/pdfbuild/build-pdf.sh`
- Modify: `tools/pdfbuild/mkdocs.pdf.yml`
- Modify: `tools/pdfbuild/test-combine-html` (and `tools/pdfbuild/testdata/` if needed)

**Interfaces:**
- Produces:
  - `combine-html.py` rewrites cross-page `href="<path>.html[#id]"` to `#page-<anchor>[-id]` (`0.4`), localizes all `pt-br` frame labels to match `illusionist.print/v1` (*Sumário*, *Capítulo*, *Nesta seção*, *Índice remissivo*, *Ficha técnica*, *Título*, *Versão*, *Idioma*, *Autores*, *Licença*, *Fonte*, *Gerador*, *Português (Brasil)*) (`0.6`), and removes `emit_reference_sheets` (`0.7`).
  - `mkdocs.pdf.yml` promotes `Weapons` to a full group (`Overview: weapons/README.md`, `categories/*`, `mechanics/*`) (`0.5`) and lists `Reference Sheets: reference/reference_sheets.md` inside `Reference` (`0.7`), resulting in 7 chapters with no `Appendices`.

- [ ] **Step 1: Read `tools/pdfbuild/combine-html.py`, `cover.html`, `build-pdf.sh`, and `test-combine-html`**
- [ ] **Step 2: Add failing unit tests in `tools/pdfbuild/test-combine-html`**
  Cover: cross-page `.html` + `#fragment` link rewriting (and preserving `https://`), `pt-br` localized frame labels, and absence of auto-injected `emit_reference_sheets`.
- [ ] **Step 3: Implement `0.4`, `0.5`, `0.6`, `0.7` in `combine-html.py`, `cover.html`, `build-pdf.sh`, and `mkdocs.pdf.yml`**
- [ ] **Step 4: Run `tools/pdfbuild/test-combine-html` (if `pyyaml`/venv available) and `make lint-shell`**
  Run: `make lint-shell` (plus `tools/pdfbuild/.venv/bin/python tools/pdfbuild/test-combine-html` if `.venv` exists).
  Expected: PASS.

---

### Task 6: Author `docs/core/book.nav.yml` (`1.1`) and run full verification gate

**Files:**
- Create: `docs/core/book.nav.yml`

**Interfaces:**
- Produces: `docs/core/book.nav.yml` in Illusionist explicit-nav schema matching R0's exact 7 chapters, group `id`s (for epigraphs), localized `en`/`pt-br` labels, `README.md` as *Overview / Visão Geral* leaf in each group, and `reference/reference_sheets.md` inside `reference`.

- [ ] **Step 1: Author `docs/core/book.nav.yml`**
  Include all 7 chapters (`foundations` / introduction, `core`, `combat`, `equipment`, `weapons`, `reference` including `reference_sheets.md`, and `glossary.md`) with exact `en` and `pt-br` labels.
- [ ] **Step 2: Run full project verification suite**
  Run: `make check-go && make check-generated-drift && make check-hygiene && make release-skill-check && make lint-yaml && make lint-shell`
  Expected: All gates PASS (0 lint issues, ≥ 90% coverage, 19/19 mutation checks, clean `validate`).
- [ ] **Step 3: Check R0 build availability (`0.10`)**
  If `tools/pdfbuild/.venv` or WeasyPrint is available locally, build R0 for `en` and `pt-br` into a temporary directory and run `rgb release pdf-regression-check --full-report --check-link-targets` against `v2.0` to verify 0 `file://` links and inspect the exact R0 diff. Otherwise report the exact command to run in the WeasyPrint environment.
