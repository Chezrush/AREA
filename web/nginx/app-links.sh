#!/bin/sh
# Writes the files that tie the mobile app to this host, so that its passkeys work:
# assetlinks.json (Android) from AREA_ANDROID_CERT_SHA256 and apple-app-site-association (iOS) from
# AREA_APPLE_TEAM_ID. The nginx entrypoint runs it at each start (docker-entrypoint.d). A variable
# that is empty or malformed gives no file, so nginx answers 404. See docs/en/mobile/passkeys.md.
set -eu

# The identifier of the app: android.package and ios.bundleIdentifier of mobile/app.json.
app_id=com.area.mobile
out=${APP_LINKS_DIR:-/tmp/app-links}/.well-known
mkdir -p "$out"
rm -f "$out/assetlinks.json" "$out/apple-app-site-association"

# Certificates as keytool and apksigner print them, with or without colons, separated by commas.
prints=
for print in $(printf '%s' "${AREA_ANDROID_CERT_SHA256:-}" | tr -d ': \t\r\n' | tr 'a-f,' 'A-F '); do
  if ! printf '%s\n' "$print" | grep -Eqx '[0-9A-F]{64}'; then
    echo "app-links: AREA_ANDROID_CERT_SHA256 is not a list of SHA-256 fingerprints: no assetlinks.json" >&2
    prints=
    break
  fi
  colons=$(printf '%s' "$print" | sed 's/../&:/g; s/:$//')
  prints="${prints:+$prints,}\"$colons\""
done
if [ -n "$prints" ]; then
  cat >"$out/assetlinks.json" <<JSON
[{"relation":["delegate_permission/common.handle_all_urls","delegate_permission/common.get_login_creds"],
"target":{"namespace":"android_app","package_name":"$app_id","sha256_cert_fingerprints":[$prints]}}]
JSON
  echo "app-links: assetlinks.json written"
fi

team=${AREA_APPLE_TEAM_ID:-}
if [ -n "$team" ]; then
  if printf '%s' "$team" | tr '\n' ' ' | grep -Eqx '[0-9A-Z]{10}'; then
    printf '{"webcredentials":{"apps":["%s.%s"]}}\n' "$team" "$app_id" >"$out/apple-app-site-association"
    echo "app-links: apple-app-site-association written"
  else
    echo "app-links: AREA_APPLE_TEAM_ID is not a team identifier: no apple-app-site-association" >&2
  fi
fi
