#!/usr/bin/env bash
# Tests app-links.sh: what it writes, and that a bad value writes nothing.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
assets=$work/.well-known/assetlinks.json
apple=$work/.well-known/apple-app-site-association
pairs=$(printf '0a:%.0s' {1..31})0b

run() { env -i PATH="$PATH" APP_LINKS_DIR="$work" "$@" sh "$here/app-links.sh" >/dev/null 2>&1; }
fail() { echo "FAIL: $*" >&2; exit 1; }

run
[[ ! -e $assets && ! -e $apple ]] || fail "files written without configuration"

run AREA_ANDROID_CERT_SHA256="$pairs" AREA_APPLE_TEAM_ID=ABCDE12345
upper=$(printf '%s' "$pairs" | tr 'a-f' 'A-F')
grep -q "\"sha256_cert_fingerprints\":\[\"$upper\"\]" "$assets" || fail "fingerprint missing"
grep -q '"package_name":"com.area.mobile"' "$assets" || fail "package missing"
grep -q 'delegate_permission/common.get_login_creds' "$assets" || fail "relation missing"
[[ $(cat "$apple") == '{"webcredentials":{"apps":["ABCDE12345.com.area.mobile"]}}' ]] || fail "apple file: $(cat "$apple")"

run AREA_ANDROID_CERT_SHA256="$pairs, ${pairs//:/}"
grep -q "\[\"$upper\",\"$upper\"\]" "$assets" || fail "two fingerprints"
[[ ! -e $apple ]] || fail "a former apple file stayed"

for bad in abc "$pairs,zz" '*' '"]}}'; do
  run AREA_ANDROID_CERT_SHA256="$bad" AREA_APPLE_TEAM_ID="$bad" || fail "$bad stopped the start"
  [[ ! -e $assets && ! -e $apple ]] || fail "files written for $bad"
done
echo "app-links: ok"
