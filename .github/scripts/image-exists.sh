#!/usr/bin/env bash
# Prints "exists=true" or "exists=false" for an image reference of a registry, as a GitHub Actions
# output. Used by .github/workflows/images.yml to build each commit only once.
set -euo pipefail

reference=${1:?usage: image-exists.sh <image:tag>}

if error=$(docker buildx imagetools inspect "$reference" 2>&1 >/dev/null); then
  echo "exists=true"
# A package never published yet answers "403 Forbidden" or "denied" instead of "not found". If access
# is really missing, the push fails.
elif grep -qiE 'not found|manifest unknown|name unknown|denied|403 forbidden' <<<"$error"; then
  echo "exists=false"
else
  # Unknown failure (network, registry): rebuilding could overwrite the published image.
  echo "$error" >&2
  exit 1
fi
