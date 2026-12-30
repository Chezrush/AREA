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
mkdir -p "$bin" "$FAKE_FILES/deploy/traefik" "$FAKE_FILES/deploy/compose" "$FAKE_FILES/prompts"
echo new >"$FAKE_FILES/prompts/v2.yaml"
echo new >"$FAKE_FILES/compose.yaml"
echo new >"$FAKE_FILES/compose.prod.yaml"
echo new >"$FAKE_FILES/deploy/traefik/dynamic.yml"

cat >"$bin/git" <<'FAKE'
#!/usr/bin/env bash
[[ $1 == rev-parse ]] && echo tree-of-the-proxy-config
# Like the real one, refuses a path that the commit does not have.
[[ $1 == cat-file ]] && { [[ -e $FAKE_FILES/${3#*:} ]]; exit; }
[[ $1 == archive ]] && { tar -c -C "$FAKE_FILES" "${@:3}"; exit; }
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
# Logs each call and fails the one whose command is FAKE_DOCKER_FAILS, for the release FAKE_BROKEN_SHA
# only when it is set.
cat >"$bin/docker" <<'FAKE'
#!/usr/bin/env bash
echo "docker $*" >>"$FAKE_LOG"
# A lost connection: the remote script dies while the stack starts.
[[ -n ${FAKE_INTERRUPTED:-} && " $* " == *" up "* ]] && kill -9 "$PPID" && exit 1
if [[ -n ${FAKE_DOCKER_FAILS:-} && " $* " == *" $FAKE_DOCKER_FAILS "* ]]; then
  [[ -z ${FAKE_BROKEN_SHA:-} ]] && exit 1
  grep -qx "AREA_SHA=$FAKE_BROKEN_SHA" release.env && exit 1
fi
# The requests to the product, the only exec, fail their first FAKE_HEALTH_FAILURES calls.
if [[ " $* " == *" exec "* ]] && (($(grep -c " exec " "$FAKE_LOG") <= ${FAKE_HEALTH_FAILURES:-0})); then
  exit 1
fi
exit 0
FAKE
printf '#!/usr/bin/env bash\n[[ -z ${FAKE_LOCKED:-} ]]\n' >"$bin/flock"
# The pauses between two health checks take no time here.
printf '#!/usr/bin/env bash\n' >"$bin/sleep"
chmod +x "$bin"/*

failed=0
fail() {
  echo "FAIL $1"
  failed=1
}
old=9999999999999999999999999999999999999999
# A host that runs the release $old, or a new one with "reset first".
reset() {
  rm -rf "$FAKE_ROOT"
  mkdir -p "$FAKE_ROOT/staging"
  echo secrets >"$FAKE_ROOT/staging/.env"
  : >"$FAKE_LOG"
  [[ ${1:-} != first ]] || return 0
  mkdir -p "$FAKE_ROOT/staging/deploy/traefik"
  echo old >"$FAKE_ROOT/staging/compose.yaml"
  echo old >"$FAKE_ROOT/staging/compose.prod.yaml"
  echo old >"$FAKE_ROOT/staging/deploy/traefik/dynamic.yml"
  echo "AREA_SHA=$old" >"$FAKE_ROOT/staging/release.env"
}
# check <name> <expected exit code> <arguments of deploy.sh...>
check() {
  local name=$1 want=$2 got=0
  shift 2
  PATH="$bin:$PATH" bash "$script" "$@" >/dev/null 2>&1 || got=$?
  [[ $got == "$want" ]] || fail "$name: exit $got, want $want"
}
live() { cat "$FAKE_ROOT/staging/compose.yaml"; }
running() { sed -n 's/^AREA_SHA=//p' "$FAKE_ROOT/staging/release.env"; }
requests() { grep -c " exec " "$FAKE_LOG"; }
starts() { grep -c " up " "$FAKE_LOG"; }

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
[[ $(running) == "$sha" ]] || fail "deployment: release not recorded"
grep -q -- "--project-name area-staging .* up " "$FAKE_LOG" || fail "deployment: stack not started"
for path in / /api/about.json /api/health; do
  grep -q "http://edge$path\$" "$FAKE_LOG" || fail "deployment: $path not requested"
done

# The host runs a release from before the prompts.
[[ -f $FAKE_ROOT/staging/prompts/v2.yaml ]] || fail "deployment: the prompts are not in place"
[[ $(sed -n 's/^AREA_SHA=//p' "$FAKE_ROOT/staging/previous/release.env") == "$old" ]] ||
  fail "deployment: the previous release is not kept"
[[ ! -e $FAKE_ROOT/staging/previous/prompts ]] || fail "deployment: the previous release has prompts"
check "next deployment" 0 staging "$sha"
[[ -f $FAKE_ROOT/staging/previous/prompts/v2.yaml ]] || fail "next deployment: the previous prompts are not kept"

# Back to a commit from before the prompts.
reset
mv "$FAKE_FILES/prompts" "$work/prompts"
check "commit without prompts" 0 staging "$sha"
[[ $(live) == new && $(running) == "$sha" ]] || fail "commit without prompts: not deployed"
mv "$work/prompts" "$FAKE_FILES/prompts"

reset
FAKE_LOCKED=1 check "during a restore" 1 staging "$sha"
[[ $(live) == old && ! -s $FAKE_LOG ]] || fail "during a restore: the deployment started"

reset first
check "first deployment" 0 staging "$sha"
[[ $(running) == "$sha" ]] || fail "first deployment: release not recorded"

reset
FAKE_DOCKER_FAILS=pull check "failed pull" 1 staging "$sha"
[[ $(live) == old ]] || fail "failed pull: the running files were replaced"
[[ $(running) == "$old" ]] || fail "failed pull: release recorded"
! grep -q " up " "$FAKE_LOG" || fail "failed pull: stack started"

reset
FAKE_HEALTH_FAILURES=1 check "product answers late" 0 staging "$sha"
[[ $(requests) == 4 ]] || fail "product answers late: $(requests) requests, want 4"
[[ $(running) == "$sha" ]] || fail "product answers late: release put back"

# A broken release: the previous one is started again, with its own files.
for command in up exec; do
  reset
  FAKE_DOCKER_FAILS=$command FAKE_BROKEN_SHA=$sha check "broken release ($command)" 1 staging "$sha"
  [[ $(running) == "$old" ]] || fail "broken release ($command): $(running) is recorded"
  [[ $(live) == old ]] || fail "broken release ($command): its files are still in place"
  [[ $(cat "$FAKE_ROOT/staging/deploy/traefik/dynamic.yml") == old ]] ||
    fail "broken release ($command): its proxy configuration is still in place"
  [[ $(starts) == 2 ]] || fail "broken release ($command): $(starts) starts, want 2"
done

reset
FAKE_DOCKER_FAILS=exec check "previous release broken too" 1 staging "$sha"
[[ $(requests) == 10 ]] || fail "previous release broken too: $(requests) requests, want 10"
[[ $(running) == "$old" ]] || fail "previous release broken too: $(running) is recorded"

# The interrupted release was never checked: a later failure must not put it back.
reset
FAKE_INTERRUPTED=1 check "interrupted deployment" 137 staging "$sha"
[[ $(running) == "$sha" ]] || fail "interrupted deployment: $(running) is recorded"
FAKE_DOCKER_FAILS=up FAKE_BROKEN_SHA=$sha check "deployment after an interrupted one" 1 staging "$sha"
[[ $(running) == "$old" && $(live) == old ]] || fail "deployment after an interrupted one: $(running) is back"
check "deployment after a rollback" 0 staging "$sha"
[[ $(sed -n 's/^AREA_SHA=//p' "$FAKE_ROOT/staging/previous/release.env") == "$old" ]] ||
  fail "deployment after a rollback: the previous release is not kept"

reset first
FAKE_DOCKER_FAILS=up check "first deployment broken" 1 staging "$sha"
[[ $(starts) == 1 ]] || fail "first deployment broken: $(starts) starts, want 1"

reset
rm "$FAKE_ROOT/staging/.env"
check "no .env on the host" 1 staging "$sha"

[[ $failed == 0 ]] && echo "deploy.sh: all cases pass"
exit "$failed"
