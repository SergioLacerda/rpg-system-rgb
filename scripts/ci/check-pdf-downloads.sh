#!/usr/bin/env bash
# Post-deploy smoke test: verify deployed PDFs exist, start with %PDF-, and
# match the deployed downloads/SHA256SUMS manifest.
set -euo pipefail

base="${1:?usage: check-pdf-downloads.sh <base_url> [basename]}"
basename="${2:-rgb-system-core-v2}"
locales="${PDF_LOCALES:-en pt-br}"
base="${base%/}/"

work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT

sums_url="${base}downloads/SHA256SUMS"
echo "checking ${sums_url}"
curl -sSfL -o "${work}/SHA256SUMS" "${sums_url}"

for locale in ${locales}; do
  file="${basename}-latest-${locale}.pdf"
  url="${base}downloads/${file}"
  dest="${work}/${file}"
  echo "checking ${url}"
  size="$(curl -sSfL -o "${dest}" -w '%{size_download}' "${url}")"
  if [ "${size}" -lt 1000 ]; then
    echo "::error::${url} returned suspiciously small content (${size} bytes)" >&2
    exit 1
  fi
  if [ "$(head -c 5 "${dest}")" != "%PDF-" ]; then
    echo "::error::${url} does not start with %PDF- magic header" >&2
    exit 1
  fi
  expected="$(awk -v target="${file}" '$2 == target { print $1 }' "${work}/SHA256SUMS")"
  if [ -z "${expected}" ]; then
    echo "::error::${file} missing from deployed SHA256SUMS" >&2
    exit 1
  fi
  actual="$(sha256sum "${dest}" | awk '{ print $1 }')"
  if [ "${actual}" != "${expected}" ]; then
    echo "::error::${file} SHA-256 mismatch (expected ${expected}, got ${actual})" >&2
    exit 1
  fi
  echo "OK: ${url} (${size} bytes, sha256 verified)"
done
