# ADR-023: Keep Release Binaries Out Of Git

## Status

Accepted.

Amends decisions 1, 3 and 5 of
[ADR-020](adr-020-separate-generated-and-build-outputs.md) and settles the
question its Consequences left open.

## Context

`generated/downloads/` tracked skill packages, release PDFs and frozen earlier
releases.

- The skill `.zip` files rebuild byte for byte from `skills/`. The tracked copies
  were compared only with their own manifest, never with the source, so a stale
  package could pass every gate.
- The release PDFs are authored by hand ([ADR-022](adr-022-illusionist-print-book-weasyprint-only-rendering.md))
  and cannot be rebuilt in CI. Each revision added about 1.4 MB to history.
- The v0.1 and v0.2 files and `rgb-system-core-v2-manifest.json` had no producer
  and no gate. The published site links only the `latest` PDFs and
  `rgb-specialist-latest.zip`.

## Decision

1. Skill packages, their manifests and checksums are build output under
   `build/downloads/`. `release-skill-check` rebuilds them before checking.
2. Release PDFs are assets of the GitHub Release `pdf-core-<version>`. Git keeps
   the release manifest and the checksum files in `generated/downloads/`.
3. `scripts/ci/fetch-release-pdfs.sh` (`make pdf-fetch`) fills
   `generated/downloads/` with the PDFs pinned by `SHA256SUMS`. Only versioned
   PDFs are uploaded; each `latest` alias is copied from its versioned file. The
   script never overwrites a local file. The gates that read PDFs depend on it.
4. The v0.2 files are archived in the GitHub Release `v0.2-archive`. The v0.1
   Specialist package is already the asset of release `v1.0.0`.
5. Skill packages move to `v1.1.0`: their content changed after release `v1.0.0`.

## Publishing A New PDF Version

1. `make docs-pdf PDF_VERSION=<version> PDF_SRC_EN=... PDF_SRC_PT_BR=...`
2. `gh release create pdf-core-<version> --latest=false` with the two versioned
   PDFs, before pushing.
3. Set `PDF_VERSION` in the `Makefile`, then commit the manifest and checksums.

## Consequences

- The gates that read PDFs need network access and an authenticated `gh` on a
  fresh clone. Files already present and verified need neither.
- A push that pins PDFs whose release does not exist fails CI.
- A replaced release asset fails the fetch instead of being published.
- The `/downloads/` URLs of the v0.1 and v0.2 files stop resolving on the site.
- Earlier blobs stay in git history. Rewriting history is not part of this
  decision.

## Rejected Alternatives

- **Keep tracking the skill packages and add a staleness check.** It keeps a
  second copy of something the build already produces.
- **Git LFS.** It keeps binaries tied to every clone and adds a client dependency.
