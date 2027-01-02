#!/usr/bin/env bash
# Tests what the web image answers to crawlers, in production and elsewhere. Needs Docker:
#
#   bash web/nginx/site-image.test.sh <image>
set -euo pipefail

image=${1:?usage: site-image.test.sh <image>}
origin=https://area.example
containers=()
trap 'docker rm -f "${containers[@]}" >/dev/null 2>&1' EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }

# Starts the image with the given variables, and sets "base" to its address.
start() {
  local id
  id=$(docker run -d -p 127.0.0.1::8080 "$@" "$image")
  containers+=("$id")
  base=http://$(docker port "$id" 8080/tcp | head -n 1)
  for _ in $(seq 50); do
    curl -fso /dev/null "$base/" && return
    sleep 0.2
  done
  docker logs "$id" >&2
  fail "the image does not start with: $*"
}
head_of() { curl -sS -o /dev/null -D - "$@" | tr -d '\r'; }
body_of() { curl -sS "$@"; }
# Answers are read before they are searched, never piped into "grep -q": it stops at the first match, and
# with "pipefail" the command that still writes then turns a match into a failure.
has_header() {
  local found
  found=$(head_of "$2") || fail "$2 does not answer"
  grep -Eiq "$1" <<<"$found" || fail "$2 has no header $1"
}
no_header() {
  local found
  found=$(head_of --path-as-is "$2") || fail "$2 does not answer"
  ! grep -Eiq "$1" <<<"$found" || fail "$2 has a header $1"
}
status_is() {
  local found
  found=$(curl -sS -o /dev/null -w '%{http_code}' "$2")
  [[ $found == "$1" ]] || fail "$2 answers $found, not $1"
}

start -e SITE_ORIGIN=$origin -e SITE_ENVIRONMENT=production

for file in robots.txt:text/plain llms.txt:text/plain llms-full.txt:text/plain sitemap.xml:text/xml favicon.ico:image/ \
  favicon.svg:image/svg site.webmanifest:application/manifest apple-touch-icon.png:image/png; do
  status_is 200 "$base/${file%%:*}"
  has_header "^content-type: ${file#*:}" "$base/${file%%:*}"
done
for missing in nothing.txt wp-login.php assets/nothing.js brand/nothing.png; do
  status_is 404 "$base/$missing"
done
no_header '^cache-control: .*max-age' "$base/nothing.txt"
no_header '^x-robots-tag' "$base/llms.txt"
home=$(body_of "$base/")
for text in GitHub 'An issue is opened in a repository' 'Tell everyone'; do
  grep -qF "$text" <<<"$home" || fail "the home page does not say: $text"
done
robots=$(body_of "$base/robots.txt")
grep -qx "Sitemap: $origin/sitemap.xml" <<<"$robots" || fail "sitemap not announced"

# Every address of the sitemap: indexable, its own canonical, and linked with its translations.
addresses=$(body_of "$base/sitemap.xml" | sed -n 's|.*<loc>\(.*\)</loc>.*|\1|p')
[[ $(wc -l <<<"$addresses") -ge 2 ]] || fail "sitemap: $addresses"
while read -r address; do
  page=$base${address#"$origin"}
  status_is 200 "$page"
  no_header '^x-robots-tag' "$page"
  has_header "^content-security-policy: .*script-src 'self';" "$page"
  html=$(body_of "$page")
  grep -qF "<link rel=\"canonical\" href=\"$address\">" <<<"$html" || fail "$address: canonical"
  for language in en fr x-default; do
    grep -qF "hreflang=\"$language\" href=\"$origin/" <<<"$html" || fail "$address: $language"
  done
  grep -q '<h1[^>]*>[^<]' <<<"$html" || fail "$address: no heading without JavaScript"
  grep -q '<p[^>]*>[^<]' <<<"$html" || fail "$address: no text without JavaScript"
  while read -r asset; do
    status_is 200 "$base$asset"
  done < <(grep -oE '/assets/[^"]+' <<<"$html" | sort -u)
  ! grep -q 'area\.invalid' <<<"$html" || fail "$address: placeholder left"
done <<<"$addresses"

# The application: never indexed, and opened by "/" for a browser that holds a session.
for path in /login /workflows/1 /does-not-exist; do
  status_is 200 "$base$path"
  has_header '^x-robots-tag: noindex' "$base$path"
done
html=$(body_of "$base/login")
grep -q 'id="root"' <<<"$html" || fail "/login is not the application"
html=$(body_of -H 'Cookie: a=b; __Host-area_session=x' "$base/")
grep -q 'id="root"' <<<"$html" || fail "home of a user"
has_header '^vary: .*cookie' "$base/"

# One address per page, and a redirect that never leaves the host.
has_header '^location: /fr$' "$base/fr/"
has_header '^location: /$' "$base/index.html"
has_header '^location: /$' "$base/index"
for path in //example.com/ /%5Cexample.com/ //example.com%5C/ //example/; do
  no_header '^location: *(//|/\\|http)' "$base$path"
done

# Anywhere else, or without a good origin, nothing is indexed.
for settings in "staging $origin" 'production https://a.example/"><script>' 'production '; do
  start -e "SITE_ENVIRONMENT=${settings%% *}" -e "SITE_ORIGIN=${settings#* }"
  for path in / /fr /login /llms.txt /favicon.svg /licenses/inter-OFL.txt; do
    status_is 200 "$base$path"
    has_header '^x-robots-tag: noindex' "$base$path"
  done
  html=$(body_of "$base/")
  ! grep -q '"><script>' <<<"$html" || fail "origin written as HTML"
done

echo "web image: public pages passed"
