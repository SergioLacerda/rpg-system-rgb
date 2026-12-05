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

# Kit pin must match scripts/ci/build-illusionist-site.sh (ADR-022 section 5).
archive="illusionist-rgb-site-v1.1.0.tar.gz"
digest="52e83229d7dfb35f6dfac1dc20c0d835d44ed11bae68662890d9dbdb9fca05bb"
repo="SergioLacerda/illusionist-web"
kit_version="rgb-site-v1.1.0"

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "${script_dir}/../.." && pwd)"
work_dir="${repo_root}/.pdfbuild/${lang_code}/${version}"
out_dir="${script_dir}/out"
venv_dir="${script_dir}/.venv"
stamp="$(date -u +%Y-%m-%d)"
commit_sha="$(git -C "${repo_root}" rev-parse --short HEAD)"

rm -rf "${work_dir}"
mkdir -p "${work_dir}/kit" "${work_dir}/styles" "${out_dir}"

if [ -n "${ILLUSIONIST_KIT_DIR:-}" ]; then
  cp "${ILLUSIONIST_KIT_DIR}/${archive}" "${ILLUSIONIST_KIT_DIR}/${archive}.sha256" "${work_dir}/"
else
  [ -n "${GH_TOKEN:-}" ] || { echo 'GH_TOKEN or ILLUSIONIST_KIT_DIR is required to obtain the Illusionist kit' >&2; exit 1; }
  gh release download "${kit_version}" --repo "${repo}" \
    --pattern "${archive}" --pattern "${archive}.sha256" --dir "${work_dir}"
fi

(cd "${work_dir}" && sha256sum -c "${archive}.sha256")
printf '%s  %s\n' "${digest}" "${work_dir}/${archive}" | sha256sum -c -
tar -xzf "${work_dir}/${archive}" -C "${work_dir}/kit"

mkdir -p "${work_dir}/kit/docs"
cp -R "${repo_root}/docs/core" "${work_dir}/kit/docs/core"
cp "${repo_root}/docs/styles/rgb-pdf.css" "${work_dir}/styles/rgb-pdf.css"
cp -R "${script_dir}/fonts" "${work_dir}/fonts"

if [ -z "${PDFBUILD_USE_VENV:-}" ] && command -v weasyprint >/dev/null 2>&1 && weasyprint --version >/dev/null 2>&1; then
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
