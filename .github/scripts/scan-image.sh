#!/usr/bin/env bash
# Scans a local Docker image with Trivy and fails on a HIGH or CRITICAL finding (code contract,
# section 14). Used by ci.yml on pull requests and by images.yml before an image is published.
# Accepted findings are listed in .trivyignore. Run it from the repository root.
set -euo pipefail

image=${1:?usage: scan-image.sh <image:tag>}
# Pinned by digest: Trivy was the target of a supply chain attack in March 2026 (CVE-2026-33634).
trivy=ghcr.io/aquasecurity/trivy:0.77.0@sha256:6c905f47039ccead7e05e9c452b9a880e02d5a410d7eb6b70fa71fd9f7f54a36

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
# The scanner reads an archive: it never gets the Docker socket.
docker save "$image" -o "$work/image.tar"
cp .trivyignore "$work/"
docker run --rm -v "$work:/scan:ro" "$trivy" \
  image --input /scan/image.tar --ignorefile /scan/.trivyignore --scanners vuln \
  --severity HIGH,CRITICAL --exit-code 1 --no-progress
