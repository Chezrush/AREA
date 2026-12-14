#!/usr/bin/env bash
# Tests image-exists.sh with a fake docker command. Run it from the repository root.
set -euo pipefail

script=.github/scripts/image-exists.sh
bin=$(mktemp -d)
trap 'rm -rf "$bin"' EXIT
cat >"$bin/docker" <<'FAKE'
#!/usr/bin/env bash
echo "manifest of the image"
[[ -z $FAKE_ERROR ]] && exit 0
echo "$FAKE_ERROR" >&2
exit 1
FAKE
chmod +x "$bin/docker"

failed=0
check() {
  local name=$1 error=$2 want=$3 got
  got=$(FAKE_ERROR=$error PATH="$bin:$PATH" bash "$script" ghcr.io/o/i:sha 2>/dev/null) || got="exit $?"
  if [[ $got != "$want" ]]; then
    echo "FAIL $name: got '$got', want '$want'"
    failed=1
  fi
}

check "published image" "" "exists=true"
check "unknown tag" "ERROR: ghcr.io/o/i:sha: not found" "exists=false"
check "unknown manifest" "manifest unknown" "exists=false"
check "package never published" \
  "ERROR: failed to authorize: unexpected status from GET request to https://ghcr.io/token: 403 Forbidden" \
  "exists=false"
check "access denied" "denied: permission_denied" "exists=false"
check "registry failure" "unexpected status: 502 Bad Gateway" "exit 1"
check "network failure" "dial tcp: i/o timeout" "exit 1"

[[ $failed == 0 ]] && echo "image-exists.sh: all cases pass"
exit "$failed"
