#!/usr/bin/env bash
# Fetch, verify (release checksum + pinned SHA-256), and unpack the Illusionist
# release kit with docs/core staged into a caller-supplied directory.
set -euo pipefail

kit_dir="${1:?usage: fetch-illusionist-kit.sh <kit-dir>}"
script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "${script_dir}/../.." && pwd)"
pin_file="${repo_root}/tools/illusionist-kit.env"

[ -f "${pin_file}" ] || { echo "missing kit pin file: ${pin_file}" >&2; exit 1; }
# shellcheck source=tools/illusionist-kit.env
source "${pin_file}"

stage_dir="$(mktemp -d)"
trap 'rm -rf "${stage_dir}"' EXIT

if [ -n "${ILLUSIONIST_KIT_DIR:-}" ]; then
  cp "${ILLUSIONIST_KIT_DIR}/${ILLUSIONIST_KIT_ARCHIVE}" \
     "${ILLUSIONIST_KIT_DIR}/${ILLUSIONIST_KIT_ARCHIVE}.sha256" \
     "${stage_dir}/"
else
  [ -n "${GH_TOKEN:-}" ] || { echo 'GH_TOKEN or ILLUSIONIST_KIT_DIR is required to obtain the Illusionist kit' >&2; exit 1; }
  gh release download "${ILLUSIONIST_KIT_VERSION}" --repo "${ILLUSIONIST_KIT_REPO}" \
    --pattern "${ILLUSIONIST_KIT_ARCHIVE}" \
    --pattern "${ILLUSIONIST_KIT_ARCHIVE}.sha256" \
    --dir "${stage_dir}"
fi

(cd "${stage_dir}" && sha256sum -c "${ILLUSIONIST_KIT_ARCHIVE}.sha256")
printf '%s  %s\n' "${ILLUSIONIST_KIT_DIGEST}" "${stage_dir}/${ILLUSIONIST_KIT_ARCHIVE}" | sha256sum -c -

mkdir -p "${kit_dir}/docs"
tar -xzf "${stage_dir}/${ILLUSIONIST_KIT_ARCHIVE}" -C "${kit_dir}"
cp -R "${repo_root}/docs/core" "${kit_dir}/docs/core"
