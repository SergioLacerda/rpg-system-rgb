#!/usr/bin/env bash
# Build the whole RGB site using the pinned Illusionist release kit.
set -euo pipefail

out="${1:?usage: build-illusionist-site.sh <empty-output-directory>}"
script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [ -e "${out}" ] && [ -n "$(ls -A "${out}")" ]; then
  echo "output directory is not empty: ${out}" >&2
  exit 1
fi

work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT

bash "${script_dir}/fetch-illusionist-kit.sh" "${work}/kit"
"${work}/kit/illusionist" validate "${work}/kit/illusionist.yaml"
"${work}/kit/illusionist" build --out "${out}" "${work}/kit/illusionist.yaml"
