# Changelog

All notable project-level changes should be recorded here.

## Unreleased

- Release binaries left git. **Breaking:** release PDFs are fetched from the
  GitHub Release `pdf-core-<version>` (`make pdf-fetch`), skill packages are
  built into `build/downloads` (also the new default of `rgb docs skill --out`),
  and the v0.1 and v0.2 downloads and `rgb-system-core-v2-manifest.json` were
  removed from the site. Skill packages are now `v1.1.0`. See ADR-023.
- Reduced the release tooling (#64). **Breaking:** removed `rgb release
  manifest|check|supply-chain|supply-chain-check|pdf-regression-check`, the
  matching make targets, and the SBOM and provenance files of v2.0. `release
  publish` and `release verify` cover the manifest and checksums; commit, kit
  and renderer are in each PDF's colophon. See the ADR-022 amendment.
- Toolchain refresh: Go 1.27.5, golangci-lint 2.16.0, govulncheck 1.11.0,
  ShellCheck 0.12.0, `setup-go` 7.1.0 and `codeql-action` 4.39.6.
- PDF authoring: WeasyPrint 70.0 on a Debian trixie base image, with
  `libharfbuzz-subset0`. Published PDFs are unchanged until the next reviewed
  PDF release. See the ADR-022 amendment.
- Removed the in-repository Astro landing page (`web/`) after its migration to an
  external surface; publication staging now lives under `build/`
  (`build/library`, `build/downloads`). **Breaking:** default output paths of
  `cmd/rgb docs library|pdf|skill|check` and `cmd/rgb release` changed, and the
  `landing-*`, `lint-web`, `test-web`, `audit-web`, `preview` and `web.*` make
  targets were removed. See ADR-018.
- Split output by lifecycle: the tracked release baseline moved to
  `generated/downloads`, and the disposable HTML Library is written to
  `build/site/library` (`build/` is fully ignored). **Breaking:** default output
  paths of `cmd/rgb docs library|pdf|skill|check` and `cmd/rgb release` changed
  again. See ADR-020.
- Recorded ADR-019: the landing is consumed as a pinned external ILUSIONISTA
  surface; the `landing` consumer contract and projection surface were retired
  from the semantic vocabulary.
- Added public status taxonomy for implemented, experimental, planned, and
  deferred surfaces.
- Added minimal OSS governance files and templates.
- Added release and PDF quality gates for public downloads.
- Clarified that Maker and Specialist are planned surfaces, not available
  products.

## 2026-08-01

- Documented RGB Core V2 publication, landing, PDF, and release-gate handoffs.
