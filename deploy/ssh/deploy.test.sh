#!/usr/bin/env bash
# Tests deploy.sh with fake git, ssh and docker commands: what it refuses, and what it does on a host
# whose /opt/area is a temporary directory. Run it from the repository root.
set -euo pipefail

script=deploy/ssh/deploy.sh
sha=0123456789012345678901234567890123456789
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
bin=$work/bin
export FAKE_ROOT=$work/area FAKE_LOG=$work/log FAKE_FILES=$work/files
mkdir -p "$bin" "$FAKE_FILES/deploy/traefik"
echo new >"$FAKE_FILES/compose.yaml"

cat >"$bin/git" <<'FAKE'
#!/usr/bin/env bash
[[ $1 == rev-parse ]] && echo tree-of-the-proxy-config
[[ $1 == archive ]] && tar -c -C "$FAKE_FILES" .
exit 0
FAKE
# Runs the remote command here, with FAKE_ROOT in place of /opt/area.
cat >"$bin/ssh" <<'FAKE'
#!/usr/bin/env bash
while [[ $1 == -o || $1 == -i ]]; do shift 2; done
shift
[[ -z ${FAKE_SSH_EXIT:-} ]] || exit "$FAKE_SSH_EXIT"
if [[ $1 == bash ]]; then
  sed "s#/opt/area#$FAKE_ROOT#g" | "$@"
else
  bash -c "${*//\/opt\/area/$FAKE_ROOT}"
fi
FAKE
# Logs each call and fails the one whose command is FAKE_DOCKER_FAILS.
cat >"$bin/docker" <<'FAKE'
#!/usr/bin/env bash
echo "docker $*" >>"$FAKE_LOG"
[[ -n ${FAKE_DOCKER_FAILS:-} && " $* " == *" $FAKE_DOCKER_FAILS "* ]] && exit 1
# The health check, the only exec, fails its first FAKE_HEALTH_FAILURES calls.
if [[ " $* " == *" exec "* ]] && (($(grep -c " exec " "$FAKE_LOG") <= ${FAKE_HEALTH_FAILURES:-0})); then
  exit 1
fi
exit 0
FAKE
# The pauses between two health checks take no time here.
printf '#!/usr/bin/env bash\n' >"$bin/sleep"
chmod +x "$bin"/*

failed=0
fail() {
  echo "FAIL $1"
  failed=1
}
reset() {
  rm -rf "$FAKE_ROOT"
  mkdir -p "$FAKE_ROOT/staging"
  echo secrets >"$FAKE_ROOT/staging/.env"
  echo old >"$FAKE_ROOT/staging/compose.yaml"
  : >"$FAKE_LOG"
}
# check <name> <expected exit code> <arguments of deploy.sh...>
check() {
  local name=$1 want=$2 got=0
  shift 2
  PATH="$bin:$PATH" bash "$script" "$@" >/dev/null 2>&1 || got=$?
  [[ $got == "$want" ]] || fail "$name: exit $got, want $want"
}
live() { cat "$FAKE_ROOT/staging/compose.yaml"; }
health_checks() { grep -c " exec " "$FAKE_LOG"; }

export DEPLOY_HOST=host.example
reset
check "unknown environment" 2 preview "$sha"
check "short SHA" 2 staging 0123456
check "shell text as SHA" 2 staging '$(id)'
DEPLOY_HOST='' check "no host" 1 staging "$sha"
FAKE_SSH_EXIT=255 check "unreachable host" 255 staging "$sha"

reset
check "deployment" 0 staging "$sha"
[[ $(live) == new ]] || fail "deployment: the files of the commit are not in place"
[[ ! -e $FAKE_ROOT/staging/next ]] || fail "deployment: next/ is left over"
grep -qx "AREA_SHA=$sha" "$FAKE_ROOT/staging/release.env" || fail "deployment: release not recorded"
grep -q -- "--project-name area-staging .* up " "$FAKE_LOG" || fail "deployment: stack not started"

reset
FAKE_DOCKER_FAILS=pull check "failed pull" 1 staging "$sha"
[[ $(live) == old ]] || fail "failed pull: the running files were replaced"
[[ ! -e $FAKE_ROOT/staging/release.env ]] || fail "failed pull: release recorded"
! grep -q " up " "$FAKE_LOG" || fail "failed pull: stack started"

reset
FAKE_DOCKER_FAILS=up check "unhealthy service" 1 staging "$sha"
reset
FAKE_HEALTH_FAILURES=1 check "health endpoint answers late" 0 staging "$sha"
[[ $(health_checks) == 2 ]] || fail "health endpoint answers late: $(health_checks) checks, want 2"

reset
FAKE_DOCKER_FAILS=exec check "health endpoint down" 1 staging "$sha"
[[ $(health_checks) == 5 ]] || fail "health endpoint down: $(health_checks) checks, want 5"

reset
rm "$FAKE_ROOT/staging/.env"
check "no .env on the host" 1 staging "$sha"

[[ $failed == 0 ]] && echo "deploy.sh: all cases pass"
exit "$failed"
