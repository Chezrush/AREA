#!/usr/bin/env bash
# Tests publish-apk.sh with fake ssh and docker commands: the volume is a temporary directory. Run it
# from the repository root.
set -euo pipefail

script=deploy/ssh/publish-apk.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export FAKE_VOLUMES=$work/volumes
mkdir -p "$work/bin"
cat >"$work/bin/ssh" <<'FAKE'
#!/usr/bin/env bash
while [[ $1 == -o || $1 == -i ]]; do shift 2; done
shift
# A lost connection: only the first bytes of the file arrive.
if [[ -n ${FAKE_CUT:-} ]]; then head -c 3 | bash -c "$*"; else bash -c "$*"; fi
FAKE
# "volume inspect <name>" and "run ... -v <name>:/apk ... -c <script>", the script being run here.
cat >"$work/bin/docker" <<'FAKE'
#!/usr/bin/env bash
[[ $1 != volume ]] || { [[ -d $FAKE_VOLUMES/$3 ]]; exit; }
options=" $* "
while [[ $1 != -c ]]; do
  [[ $1 != -v ]] || volume=${2%:/apk}
  shift
done
[[ $options == *" --entrypoint /bin/sh postgres:18-alpine -c "* ]] || exit 125
[[ $options == *" -i "* ]] || exec </dev/null
mkdir -p "$FAKE_VOLUMES/$volume" # as Docker does
exec sh -c "${2//\/apk/$FAKE_VOLUMES/$volume}"
FAKE
command -v sha256sum >/dev/null ||
  printf '#!/bin/sh\nexec shasum -a 256 "$@"\n' >"$work/bin/sha256sum"
chmod +x "$work/bin"/*

failed=0
fail() {
  echo "FAIL $1"
  failed=1
}
reset() {
  rm -rf "$FAKE_VOLUMES"
  mkdir -p "$FAKE_VOLUMES/area-staging_apk" "$FAKE_VOLUMES/area-production_apk"
  echo old >"$FAKE_VOLUMES/area-staging_apk/area.apk"
}
# check <name> <expected exit code> <APK expected on staging> <arguments of publish-apk.sh...>
check() {
  local name=$1 want=$2 content=$3 got=0
  shift 3
  PATH="$work/bin:$PATH" bash "$script" "$@" >/dev/null 2>&1 || got=$?
  [[ $got == "$want" ]] || fail "$name: exit $got, want $want"
  [[ $(cat "$FAKE_VOLUMES/area-staging_apk/area.apk") == "$content" ]] || fail "$name: wrong APK served"
  [[ $(ls "$FAKE_VOLUMES/area-staging_apk") == area.apk ]] || fail "$name: a temporary file is left over"
}

export DEPLOY_HOST=host.example
echo "new release" >"$work/new.apk"
: >"$work/empty.apk"
reset
check "unknown environment" 2 old preview "$work/new.apk"
check "missing file" 2 old staging "$work/none.apk"
check "empty file" 2 old staging "$work/empty.apk"
DEPLOY_HOST='' check "no host" 1 old staging "$work/new.apk"
FAKE_CUT=1 check "connection lost" 1 old staging "$work/new.apk"
check "other environment" 0 old production "$work/new.apk"
check "new APK" 0 "new release" staging "$work/new.apk"
[[ $(cat "$FAKE_VOLUMES/area-production_apk/area.apk") == "new release" ]] || fail "first APK of production"
# nginx does not run as root.
[[ $(ls -l "$FAKE_VOLUMES/area-staging_apk/area.apk") == -rw-r--r--* ]] || fail "new APK: not readable by all"

reset
rm -r "$FAKE_VOLUMES/area-production_apk"
check "missing volume" 1 old production "$work/new.apk"
[[ ! -d $FAKE_VOLUMES/area-production_apk ]] || fail "missing volume: it was created"

[[ $failed == 0 ]] && echo "publish-apk.sh: all cases pass"
exit "$failed"
