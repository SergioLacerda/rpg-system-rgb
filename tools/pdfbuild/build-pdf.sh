#!/usr/bin/env bash
# Author a reviewed RGB System PDF candidate using the pinned Illusionist kit
# (print output, illusionist.print/v1) and WeasyPrint (ADR-022).
set -euo pipefail

usage() {
  echo "usage: tools/pdfbuild/build-pdf.sh <en|pt-br|all> <version>" >&2
}

lang_code="${1:-}"
version="${2:-}"
if [ -z "${lang_code}" ] || [ -z "${version}" ]; then
  usage
  exit 2
fi

case "${lang_code}" in
  en|pt-br) locales="${lang_code}" ;;
  all) locales="en pt-br" ;;
  *)
    usage
    echo "unsupported language: ${lang_code}" >&2
    exit 2
    ;;
esac

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "${script_dir}/../.." && pwd)"
out_dir="${PDFBUILD_OUT_DIR:-${script_dir}/out}"
venv_dir="${script_dir}/.venv"
stamp="$(date -u +%Y-%m-%d)"
commit_sha="$(git -C "${repo_root}" rev-parse --short HEAD)"

if [ -n "${PDFBUILD_WORK_DIR:-}" ]; then
  work_dir="${PDFBUILD_WORK_DIR}"
  rm -rf "${work_dir}"
else
  work_dir="$(mktemp -d)"
  trap 'rm -rf "${work_dir}"' EXIT
fi

mkdir -p "${work_dir}/kit" "${work_dir}/styles" "${out_dir}"

resolve_weasyprint() {
  if [ "${PDFBUILD_USE_SYSTEM_WEASYPRINT:-0}" = "1" ]; then
    if ! command -v weasyprint >/dev/null 2>&1 || ! weasyprint --version >/dev/null 2>&1; then
      echo "::error::PDFBUILD_USE_SYSTEM_WEASYPRINT=1 requires a working weasyprint on PATH" >&2
      exit 1
    fi
    command -v weasyprint
    return
  fi

  local lock_sha stamp_file
  lock_sha="$(sha256sum "${script_dir}/uv.lock" | awk '{print $1}')"
  stamp_file="${venv_dir}/.uv-lock.sha256"
  if [ ! -x "${venv_dir}/bin/weasyprint" ] || [ "$(cat "${stamp_file}" 2>/dev/null || true)" != "${lock_sha}" ]; then
    UV_PROJECT_ENVIRONMENT="${venv_dir}" uv sync --project "${script_dir}" --frozen --no-dev --no-install-project --quiet
    printf '%s\n' "${lock_sha}" > "${stamp_file}"
  fi
  printf '%s\n' "${venv_dir}/bin/weasyprint"
}

if [ "${PDFBUILD_ASSEMBLE_ONLY:-0}" = "1" ]; then
  weasyprint_bin=""
  weasyprint_version="${PDFBUILD_RENDERER_LABEL:-WeasyPrint (assemble-only)}"
else
  weasyprint_bin="$(resolve_weasyprint)"
  weasyprint_version="$("${weasyprint_bin}" --version | head -n 1)"
fi

if [ -n "${PDFBUILD_KIT_DIR:-}" ]; then
  cp -R "${PDFBUILD_KIT_DIR}/." "${work_dir}/kit/"
else
  bash "${repo_root}/scripts/ci/fetch-illusionist-kit.sh" "${work_dir}/kit"
fi
cp "${repo_root}/docs/styles/rgb-pdf.css" "${work_dir}/styles/rgb-pdf.css"
cp -R "${repo_root}/docs/styles/assets" "${work_dir}/styles/assets"
cp -R "${script_dir}/fonts" "${work_dir}/fonts"

"${work_dir}/kit/illusionist" validate "${work_dir}/kit/illusionist.yaml"
"${work_dir}/kit/illusionist" build \
  --out "${work_dir}/dist" \
  --output print \
  --print-version "${version}" \
  --print-date "${stamp}" \
  --print-revision "${commit_sha}" \
  --print-renderer "${weasyprint_version}" \
  "${work_dir}/kit/illusionist.yaml"

cp "${work_dir}/dist/print/print.json" "${out_dir}/print.json"

for lc in ${locales}; do
  book_html="${work_dir}/dist/print/${lc}/book.html"
  [ -f "${book_html}" ] || { echo "::error::missing assembled print HTML: ${book_html}" >&2; exit 1; }
  if [ "${PDFBUILD_ASSEMBLE_ONLY:-0}" = "1" ]; then
    echo "assembled: ${book_html}"
    continue
  fi
  pdf="${out_dir}/rgb-system-core-${version}-${lc}.pdf"
  "${weasyprint_bin}" \
    --encoding utf-8 \
    --stylesheet "${work_dir}/styles/rgb-pdf.css" \
    --pdf-identifier "rgb-system-core-${version}-${lc}" \
    --pdf-variant pdf/ua-1 \
    --custom-metadata \
    "${book_html}" \
    "${pdf}"
  pdfinfo "${pdf}"
  pdftotext -f 1 -l 3 -layout "${pdf}" - | sed -n '1,40p'
  echo "generated: ${pdf}"
done
