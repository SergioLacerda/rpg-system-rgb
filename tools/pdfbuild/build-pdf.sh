#!/usr/bin/env bash
# Author a reviewed RGB System PDF candidate using the pinned Illusionist kit
# (print output, illusionist.print/v1) and WeasyPrint (ADR-022).
set -euo pipefail

usage() {
  echo "usage: tools/pdfbuild/build-pdf.sh <en|pt-br> <version>" >&2
}

lang_code="${1:-}"
version="${2:-}"
if [ -z "${lang_code}" ] || [ -z "${version}" ]; then
  usage
  exit 2
fi

case "${lang_code}" in
  en|pt-br) ;;
  *)
    usage
    echo "unsupported language: ${lang_code}" >&2
    exit 2
    ;;
esac

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "${script_dir}/../.." && pwd)"
work_dir="${repo_root}/.pdfbuild/${lang_code}/${version}"
out_dir="${script_dir}/out"
venv_dir="${script_dir}/.venv"
stamp="$(date -u +%Y-%m-%d)"
commit_sha="$(git -C "${repo_root}" rev-parse --short HEAD)"

rm -rf "${work_dir}"
mkdir -p "${work_dir}/kit" "${work_dir}/styles" "${out_dir}"

bash "${repo_root}/scripts/ci/fetch-illusionist-kit.sh" "${work_dir}/kit"
cp "${repo_root}/docs/styles/rgb-pdf.css" "${work_dir}/styles/rgb-pdf.css"
cp -R "${repo_root}/docs/styles/assets" "${work_dir}/styles/assets"
cp -R "${script_dir}/fonts" "${work_dir}/fonts"

# Default to the hash-verified local .venv; only use system weasyprint when
# explicitly opted in (e.g. inside the digest-pinned Containerfile).
if [ "${PDFBUILD_USE_SYSTEM_WEASYPRINT:-0}" = "1" ] && command -v weasyprint >/dev/null 2>&1 && weasyprint --version >/dev/null 2>&1; then
  weasyprint_bin="$(command -v weasyprint)"
else
  if [ ! -x "${venv_dir}/bin/weasyprint" ]; then
    python3 -m venv "${venv_dir}"
    "${venv_dir}/bin/python" -m pip install --quiet --require-hashes -r "${script_dir}/requirements.txt"
  fi
  weasyprint_bin="${venv_dir}/bin/weasyprint"
fi

weasyprint_version="$("${weasyprint_bin}" --version | head -n 1)"

"${work_dir}/kit/illusionist" validate "${work_dir}/kit/illusionist.yaml"
"${work_dir}/kit/illusionist" build \
  --out "${work_dir}/dist" \
  --output print \
  --print-version "${version}" \
  --print-date "${stamp}" \
  --print-revision "${commit_sha}" \
  --print-renderer "${weasyprint_version}" \
  "${work_dir}/kit/illusionist.yaml"

book_html="${work_dir}/dist/print/${lang_code}/book.html"
cp "${work_dir}/dist/print/print.json" "${out_dir}/print.json"

pdf="${out_dir}/rgb-system-core-${version}-${lang_code}.pdf"
"${weasyprint_bin}" \
  --encoding utf-8 \
  --stylesheet "${work_dir}/styles/rgb-pdf.css" \
  --pdf-identifier "rgb-system-core-${version}-${lang_code}" \
  --pdf-variant pdf/ua-1 \
  --custom-metadata \
  "${book_html}" \
  "${pdf}"

pdfinfo "${pdf}"
pdftotext -f 1 -l 3 -layout "${pdf}" - | sed -n '1,40p'
echo "generated: ${pdf}"
