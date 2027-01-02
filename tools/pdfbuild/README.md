# RGB PDF Authoring Toolchain

This directory contains the manual, external PDF rendering surface narrowed by
ADR-022. It is not part of the Go module graph, the default test gate, or CI,
and contains no Python source files.

Book assembly (`book.html` + `print.json`) is performed by the pinned
Illusionist kit (`illusionist build --output print`, matching the pin in
`scripts/ci/build-illusionist-site.sh`). WeasyPrint renders that `book.html`
with `docs/styles/rgb-pdf.css` and the vendored fonts under `fonts/`:

```bash
GH_TOKEN="$(gh auth token)" tools/pdfbuild/build-pdf.sh en v2.0
GH_TOKEN="$(gh auth token)" tools/pdfbuild/build-pdf.sh pt-br v2.0

make docs-pdf \
  PDF_SRC_EN=tools/pdfbuild/out/rgb-system-core-v2.0-en.pdf \
  PDF_SRC_PT_BR=tools/pdfbuild/out/rgb-system-core-v2.0-pt-br.pdf
```

For reproducible rendering (pinned Python, WeasyPrint 70.0 + 13 hashed
packages, Pango, HarfBuzz, fontconfig, and Poppler on `linux/amd64`), use
`tools/pdfbuild/Containerfile`.

After `pyproject.toml` or `uv.lock` changes, remove `tools/pdfbuild/.venv`: the build
script reuses an existing virtualenv.
