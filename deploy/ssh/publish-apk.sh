#!/usr/bin/env bash
# Puts an Android APK in the volume that the web client of one environment serves on
# /download/area.apk, over SSH (ADR 0008). The file replaces the previous one only once it has
# arrived whole, and nothing restarts.
#
#   deploy/ssh/publish-apk.sh <staging|production> <APK file>
#
# Environment: that of deploy.sh.
set -euo pipefail

usage="usage: publish-apk.sh <staging|production> <APK file>"
environment=${1:?$usage}
apk=${2:?$usage}
[[ $environment == staging || $environment == production ]] || { echo "$usage" >&2; exit 2; }
[[ -s $apk ]] || { echo "$apk is missing or empty" >&2; exit 2; }
: "${DEPLOY_HOST:?set DEPLOY_HOST}"
# shellcheck source=deploy/ssh/connection.sh
source "$(dirname "${BASH_SOURCE[0]}")/connection.sh"

volume=area-${environment}_apk
sum=$(shasum -a 256 "$apk" | cut -d ' ' -f 1)
# The volume belongs to root: a container writes it, from an image that the stack already uses.
# Without the inspection, Docker would create a missing volume that no service reads.
# The temporary name is unique: two workflows may send an APK at the same time.
ssh "${options[@]}" "$target" "docker volume inspect $volume >/dev/null &&
  docker run --rm -i --network none -v $volume:/apk --entrypoint /bin/sh postgres:18-alpine -c '
    next=\$(mktemp /apk/next.XXXXXX) && cat >\$next && chmod 644 \$next &&
      [ \"\$(sha256sum <\$next)\" = \"$sum  -\" ] && mv \$next /apk/area.apk && exit
    rm -f \$next
    echo \"the APK did not arrive whole: the previous one stays\" >&2
    exit 1
  '" <"$apk"
echo "$environment serves the APK $sum"
