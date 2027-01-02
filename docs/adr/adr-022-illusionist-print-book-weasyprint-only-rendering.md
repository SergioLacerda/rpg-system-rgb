# ADR-022: Assemble The PDF Book With Illusionist And Keep WeasyPrint As The Only Python Step

## Status

Accepted (2026-12-05).

- narrows [ADR-016](adr-016-pdf-external-authoring-exception.md): the external
  authoring exception covers only the WeasyPrint HTML→PDF render, not MkDocs,
  Material, Python-Markdown or any Python source file in this repository;
- withdraws the renderer direction of
  [ADR-017](adr-017-go-native-pdf-authoring-superseding-weasyprint.md) (route
  (a), a Go-native paginated CSS engine) and keeps its regression harness as
  the quality gate;
- amends [ADR-021](adr-021-consume-illusionist-site-kit.md) where it says
  "PDF authoring and publication remain in RGB": book **assembly** moves to
  the pinned Illusionist kit; content, print stylesheet, rendering, gates and
  publication stay in RGB.

[ADR-005](adr-005-zero-external-dependency-posture.md),
[ADR-010](adr-010-go-owned-publication-without-python.md) and
[ADR-001](adr-001-ai-first-documentation-authority.md) are unchanged.

## Context

Measured on 2026-12-05 against `main` at `d19f2f9` and Illusionist at
`c686c73`. Companion Stage 0 design and plan:
[`../superpowers/specs/2026-12-05-pdf-stage0-and-nav-design.md`](../superpowers/specs/2026-12-05-pdf-stage0-and-nav-design.md).

### The PDF path does two different jobs

`tools/pdfbuild/build-pdf.sh` runs two steps of very different kind:

1. **Assembly**, which produces one `book.html` per locale. MkDocs and Material
   render `docs/core/<locale>` with Python-Markdown. The 49-line
   `strip-public-engineering-markdown.py` removes engineering sections. The
   580-line `combine-html.py` then scrapes each page out of Material's
   `md-content__inner` article with regular expressions and adds the editorial
   structure: cover, TOC, chapter openers, epigraphs, callout boxes, text-table
   promotion, reference sheets and index.
2. **Rendering**, done by `weasyprint` with `docs/styles/rgb-pdf.css` and the
   vendored fonts. WeasyPrint provides the paged-media behavior that ADR-017
   could not find in Go: `@page`, running headers, `target-counter` TOC page
   numbers, `break-before: recto` and hyphenation.

The quality of the shipped PDF depends on the second step and on the
stylesheet. The first step is a document compiler. Illusionist already runs
an equivalent compiler over the same `docs/core` tree for the site (ADR-021),
and its `library-v1` contract reserves an output for "the same page order and
locales".

### Assembly duplicated in two engines has produced defects

| Defect in the shipped v2.0 PDFs | Cause |
|---|---|
| 189 (en) and 196 (pt-br) cross-page links are `file:///home/sergio/dev/rpg-system-rgb/.pdfbuild/...` URIs. They are dead for readers and publish a local path | `combine-html.py` rewrites only `href="#..."`; MkDocs' relative `.html` links reach WeasyPrint unchanged and become absolute `file://` URIs. No gate inspects link targets (`check-pdf-links.sh` checks only HTTP size) |
| The five `weapons/categories/*` and `weapons/mechanics/*` pages are printed under "Appendices", not "Weapons" | The book order is a hand-written `nav:` in `mkdocs.pdf.yml`. Unlisted pages fall to an appendix, and MkDocs reports this only at `INFO`, which `--strict` does not fail |
| The pt-br edition prints "Contents" and English colophon labels ("Title", "Version", "Portuguese (Brazil)") | The labels are literals in `combine-html.py` and `cover.html` |
| The reference sheets (vectors, damage flow, defensive procedures) are rules text that lives only in `combine-html.py` | Content authored outside `docs/core`, contrary to ADR-001 |
| Callouts come from prefixes in the paragraph text ("Example:", "See also:", "Do not", "Não", "Nunca"…). They differ between locales: 5 "See also" boxes in en and 6 in pt-br; 26 and 29 promoted text tables | Heuristics on prose, not markup |
| The site's Docs tab and the PDF order the same corpus differently. The site uses auto mode, which sorts groups by path (`combat` before `introduction`); the PDF follows `mkdocs.pdf.yml` | Two sources of order |

### The current pipeline is reproducible, and the harness is not yet usable as a gate

The current pipeline was rebuilt at `d19f2f9` with WeasyPrint 62.3, Pango
1.52.1 and HarfBuzz 8.3.0. The result:

- page counts are identical (135 en, 131 pt-br);
- extracted text differs only in stamped lines (commit, date) and in one
  intended source change since v2.0 (the code fence fixed in
  `reference/rgb_system_architecture_notes.md` by `4bf281f`);
- the worst rasterized difference over the first 12 pages is 0.051 %, on the
  cover.

The source commit recorded in the v2.0 PDFs, `6456fdb`, is not reachable from
`main`. The v2.0 assets can therefore be compared, but not rebuilt from their
recorded commit.

`CheckPDFRegression` (`internal/components/tooling/pdf_regression.go`) only
ignores lines that consist entirely of a date or a hash. The cover line
`V2.0 - ENGLISH  6456FDB` and the colophon line `v2.0 (2026-08-29)` are not
ignored. Any rebuild from another commit or on another day therefore fails the
text check. The harness has only ever been exercised in its self-comparison
mode.

### The cost of ADR-017

ADR-017 accepts an "open-ended" effort with a "real risk that the from-scratch
engine never fully reaches parity", in order to remove a step that runs by
hand, once per release. Once assembly leaves Python, all that is left of that
dependency is a single CLI call.

## Decision

### 1. Ownership

| Part | Owner |
|---|---|
| Rules content, including the reference sheets as a `docs/core` page | RGB |
| Book order and group labels, as data in `docs/core` (section 4) | RGB |
| `book.html` assembly: order, anchors, cross-links, cover and colophon from data, TOC, chapter openers, callouts, index (`print` output, contract `illusionist.print/v1`) | Illusionist kit |
| Print stylesheet `docs/styles/rgb-pdf.css` and vendored fonts | RGB |
| HTML→PDF render (WeasyPrint) | RGB, manual, outside the Go module graph and outside CI |
| Regression and editorial gates, publication, manifests, SBOM, provenance | RGB, in Go (ADR-010) |

Illusionist does not receive RGB's stylesheet. `book.html` references no
stylesheet; RGB passes it to WeasyPrint, as today. This keeps Illusionist's
rule that a client supplies data, never styles or code.

### 2. The minimal Python surface

- The only Python program is the `weasyprint` command-line tool, called once
  per locale by `make pdf-author`. No `.py` file remains in this repository.
- `tools/pdfbuild/requirements.txt` keeps only WeasyPrint and its runtime
  dependencies, **at the exact versions pinned today**, with hashes: brotli
  1.2.0, cffi 2.1.1, cssselect2 0.9.0, fonttools[woff] 4.63.0, html5lib 1.1,
  pillow 12.3.0, pycparser 3.0, pydyf 0.10.0, pyphen 0.18.1, six 1.17.0,
  tinycss2 1.5.1, weasyprint 62.3, webencodings 0.6.1 and zopfli 0.4.3. This
  takes the list from 42 packages to 14. MkDocs, Material, pymdown-extensions,
  Python-Markdown, Pygments, Jinja2, PyYAML and the HTTP stack are removed.
- Pins are frozen. Upgrading WeasyPrint, pydyf, fonttools or Pillow is a
  separate change. It must pass the regression gate with an all-pages raster
  comparison against the previous reference build.
- Rendering depends on Pango, HarfBuzz and fontconfig as well as on Python.
  The PDF provenance records the WeasyPrint version, the Pango, HarfBuzz and
  fontconfig versions, `print.json`, and the kit tag and digest.
- The kit binary is built for linux-amd64 only. `pdf-author` therefore has one
  supported runner: a linux-amd64 container image pinned by digest, which also
  pins the system rendering libraries. A local virtual environment remains
  allowed on a linux-amd64 host.

### 3. Quality: lock the target in the old engine, then swap the engine

The reference for parity is a **fresh build of the current pipeline at the
same commit** (named R0 below). It is not the shipped v2.0 asset, because the
documents have changed since v2.0 and its source commit is unreachable.

1. **Stage 0, still in Python. Lock the target.** Every change that alters
   output and that the new engine will need is made first in the current
   pipeline, where the result is known to be good:
   - fix the harness normalization (stamped tokens inside a line);
   - add a link gate that fails on any non-internal, non-`https` link target
     (`file://` in particular);
   - rewrite cross-page links to in-book anchors;
   - list the weapons subpages under "Weapons";
   - localize the pt-br frame labels (TOC heading, colophon labels, language
     name);
   - move the reference sheets into `docs/core/{en,PT-br}/reference/reference_sheets.md`
     as a page inside Reference and delete `emit_reference_sheets`;
   - remove the `{: .table-caption}` attribute list, which the Illusionist
     subset does not support (one occurrence per locale);
   - remove the "Architecture Decisions" sections from the public `docs/core`
     READMEs, which leaves the strip step with nothing to do.

   The owner reviews the visual differences against v2.0 once. The accepted
   build is **R0**, a reference build that is not published.
2. **Stage 1. Swap the engine.** `pdf-author` runs the pinned kit's `print`
   output, then WeasyPrint. The selectors of `rgb-pdf.css` are renamed to the
   class names of the `illusionist.print/v1` DOM, mechanically, using the map
   in the Illusionist spec. Gate, candidate against R0 at the same commit:
   - equal page count;
   - extracted text identical after stamp normalization, except for one
     declared line, the colophon "Generator";
   - first-three-page link count at least equal, and no `file://` target;
   - rasterized difference ≤ 1 % on **every** page, not only the first 12.

   A difference caused by the change of Markdown engine (Python-Markdown to
   goldmark) is fixed in the source document, or recorded as an accepted
   difference that the owner reviews. Illusionist never emulates
   Python-Markdown.
3. **Stage 2. Remove.** Delete `mkdocs.pdf.yml`, `combine-html.py`,
   `strip-public-engineering-markdown.py`, `test-combine-html` (its goldens are
   ported to Illusionist), `cover.html` (the cover data moves to the print
   configuration) and the `.venv` bootstrap of MkDocs. Trim `requirements.in`
   and `requirements.txt` as in section 2.
4. **Stage 3. Improve.** Each step is a separate change with a reviewed diff
   and a new reference build:
   - explicit callout markers instead of prose prefixes, when the Illusionist
     contract offers them;
   - text tables written as GFM tables, which also fixes the site, where they
     are code blocks today;
   - removal of the site-era dead selectors from `rgb-pdf.css`.

### 4. One order for the site and the book

The book order and group labels become one RGB-owned navigation file under
`docs/core/book.nav.yml`. It is read by both the Library output and the `print`
output of the kit. Stage 1 requires it to reproduce R0's order exactly.

### 5. One pin

`pdf-author` uses the same kit tag and digest as `docs-build`
(`scripts/ci/build-illusionist-site.sh`). The site and the PDF of a release
are assembled by the same compiler version, and the two pins are updated
together.

### 6. Unchanged

`make docs-pdf` (copy and validate), the release manifest, checksums, SBOM,
provenance, the Poppler editorial checks and the manual, non-blocking nature
of PDF authoring are unchanged.

## Consequences

Positive:

- MkDocs leaves the last place it is used in the clients.
- The six defects in the Context table are fixed by construction, not by
  further heuristics: links resolved by the compiler, one order, localized
  labels, rules content in `docs/core`.
- The Python surface becomes a pinned CLI with 14 packages and no source code,
  which a reviewer can audit in minutes.
- ADR-017's open-ended engine work is no longer needed. Its harness, once
  fixed, protects both the engine swap and future WeasyPrint upgrades.

Accepted costs:

- Illusionist is on the critical path of each PDF release, as it already is
  for the site. Building locally requires `GH_TOKEN` or `ILLUSIONIST_KIT_DIR`.
- The print stylesheet targets a provider DOM contract. A breaking change in
  that DOM requires a new contract version and a kit release; the digest pin
  prevents silent drift.
- Stage 0 changes the published content (links, structure, labels, reference
  sheets). The changes are intended and reviewed once, but they are not
  invisible.
- WeasyPrint 62.3 ages. The pinned container is what keeps it reproducible, so
  building that container is part of Stage 1, not an option.

## Rejected Alternatives

- **Keep the current pipeline.** Leaves the six defects in place, keeps two
  engines that disagree on order, and keeps a 580-line regex scraper bound to
  Material's markup.
- **Ship WeasyPrint inside the kit.** Breaks the kit's definition as a static,
  signed executable with no runtime toolchain, and moves the Python dependency
  instead of reducing it.
- **A Go-native paginated renderer (ADR-017 route (a)).** Effort and parity
  risk are out of proportion with a manual step that runs once per release.
- **Headless Chromium or wkhtmltopdf.** Already rejected by ADR-005 and
  ADR-017.
- **An RGB-side Go assembler reading `library.json`.** Would be a third
  Markdown and navigation engine next to Illusionist's.
- **Pandoc, Typst or LaTeX.** Different layout model; cover, callouts and
  typography would have to be redone and parity could not be measured.

## Amendment (2026-12-12): Authoring Toolchain Upgrade

Supersedes the exact versions listed in section 2; the pinning policy stands.

- WeasyPrint 62.3 to 70.0, with its runtime dependencies re-locked (13
  packages: `html5lib` and `six` are replaced by `tinyhtml5`).
- Container base moves to `python:3.15.3-slim-trixie` (digest-pinned) and adds
  `libharfbuzz-subset0`.
- All-pages raster comparison against the published v2.0 PDFs: 107 pages in
  both locales before and after; minor line and page-break reflow on a few
  pages.

## Amendment (2027-01-01): Release Metadata And Regression Harness Retired

Supersedes the provenance sentence of section 2, the automated regression gate
of sections 2 and 3, and the SBOM and provenance items of section 6 (issue #64).

- **SBOM removed.** It listed only release files and their hashes, which the
  release manifest, `SHA256SUMS` and the `.sha256` files already carry.
- **Provenance JSON removed.** `release publish` re-stamped it from the current
  machine even when the PDFs had not been rebuilt, and `release verify` accepted
  altered values. The PDF itself is the record: its colophon and metadata, set
  at render time, name the source commit, date, kit and WeasyPrint version.
  The kit digest stays in `tools/illusionist-kit.env` at that commit. Pango,
  HarfBuzz and fontconfig versions are no longer recorded.
- **Regression command removed.** Its text check failed on the cover line that
  joins date and commit, so it could not compare builds of different commits,
  and its default invocation compared a directory with itself. A renderer
  upgrade is now accepted by an all-pages visual comparison reviewed by the
  owner and recorded in an amendment here.
- **CLI.** `release` keeps `publish`, `verify`, `skill-manifest` and
  `skill-check`. `manifest` and `check` were steps of `publish` and `verify`.
- **Published files.** The v2.0 SBOM and provenance are deleted: the provenance
  recorded a dirty worktree and a tag that did not exist. The v0.2 files stay
  as history.
