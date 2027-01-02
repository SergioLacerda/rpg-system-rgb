#!/usr/bin/env bash
# Fill the public downloads directory with the release PDFs pinned by its
# SHA256SUMS (ADR-023). Only versioned PDFs are release assets; each latest
# alias is copied from its versioned file. Local files are never overwritten.
#
# PDF_RELEASE_DIR    read assets from this directory instead of GitHub.
# PDF_RELEASE_TOKEN  token for gh; default is the ambient gh authentication.
# PDF_RELEASE_REPO   repository that holds the release.
set -euo pipefail

usage='usage: fetch-release-pdfs.sh <public_dir> <basename> <version> <tag>'
public_dir="${1:?${usage}}"
basename="${2:?${usage}}"
version="${3:?${usage}}"
tag="${4:?${usage}}"
repo="${PDF_RELEASE_REPO:-SergioLacerda/rpg-system-rgb}"
sums="${public_dir}/SHA256SUMS"
[ -f "${sums}" ] || { echo "missing checksum file: ${sums}" >&2; exit 1; }

stage="$(mktemp -d)"
trap 'rm -rf "${stage}"' EXIT

verify() { # <file> <name pinned in SHA256SUMS>
  local expected actual
  expected="$(awk -v target="$2" '$2 == target { print $1 }' "${sums}")"
  [ -n "${expected}" ] || { echo "$2 is not pinned in ${sums}" >&2; return 1; }
  actual="$(sha256sum "$1" | awk '{ print $1 }')"
  [ "${actual}" = "${expected}" ] && return 0
  echo "$2: expected sha256 ${expected}, got ${actual} in $1" >&2
  return 1
}

download() { # <asset name>, into the stage directory
  if [ -n "${PDF_RELEASE_DIR:-}" ]; then
    cp "${PDF_RELEASE_DIR}/$1" "${stage}/$1"
    return
  fi
  GH_TOKEN="${PDF_RELEASE_TOKEN:-${GH_TOKEN:-}}" gh release download "${tag}" \
    --repo "${repo}" --pattern "$1" --dir "${stage}" ||
    { echo "cannot download $1 from release ${tag} of ${repo}; check gh auth and that the release exists" >&2; return 1; }
}

ensure() { # <name> <local source, or empty to download>
  local target="${public_dir}/$1" source="$2"
  if [ -f "${target}" ]; then
    verify "${target}" "$1" || { echo "remove ${target} and rerun to fetch the pinned file" >&2; return 1; }
    return 0
  fi
  if [ -z "${source}" ]; then
    download "$1"
    source="${stage}/$1"
  fi
  verify "${source}" "$1"
  cp "${source}" "${target}"
}

locales="${PDF_LOCALES:-en pt-br}"
for locale in ${locales}; do
  versioned="${basename}-${version}-${locale}.pdf"
  ensure "${versioned}" ""
  ensure "${basename}-latest-${locale}.pdf" "${public_dir}/${versioned}"
done
echo "release PDFs present and verified in ${public_dir}"
