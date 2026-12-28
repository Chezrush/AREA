#!/usr/bin/env bash
# Tests restore.sh with fake ssh and docker commands: what it refuses, and what it runs on the host.
# Run it from the repository root.
set -euo pipefail

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export FAKE_ROOT=$work/area FAKE_LOG=$work/log
mkdir -p "$work/bin" "$FAKE_ROOT/staging/deploy/compose"
cat >"$work/bin/ssh" <<'FAKE'
#!/usr/bin/env bash
while [[ $1 == -o || $1 == -i ]]; do shift 2; done
shift
sed "s#/opt/area#$FAKE_ROOT#g" | "$@"
FAKE
cat >"$work/bin/docker" <<'FAKE'
#!/usr/bin/env bash
echo "$COMPOSE_PROJECT_NAME $COMPOSE_FILE $COMPOSE_ENV_FILES docker $*" >>"$FAKE_LOG"
FAKE
printf '#!/usr/bin/env bash\n[[ -z ${FAKE_LOCKED:-} ]]\n' >"$work/bin/flock"
printf '#!/usr/bin/env bash\nexec "$@"\n' >"$work/bin/setsid"
echo 'echo "$COMPOSE_PROJECT_NAME $COMPOSE_FILE $COMPOSE_ENV_FILES restore $*" >>"$FAKE_LOG"; echo output; exit "${FAKE_RESULT:-0}"' \
  >"$FAKE_ROOT/staging/deploy/compose/restore.sh"
chmod +x "$work/bin"/*

failed=0
# check <name> <expected exit code> <expected log> <arguments of restore.sh...>
check() {
  local name=$1 want=$2 log=$3 got=0
  shift 3
  : >"$FAKE_LOG"
  PATH="$work/bin:$PATH" bash deploy/ssh/restore.sh "$@" >"$work/output" 2>&1 || got=$?
  [[ $got == "$want" && $(cat "$FAKE_LOG") == "$log" ]] && return
  echo "FAIL $name: exit $got, want $want: $(cat "$FAKE_LOG")"
  failed=1
}

export DEPLOY_HOST=host.example
compose="area-staging compose.yaml:compose.prod.yaml .env,release.env"
copy=area-20261227T000000Z.dump
check "unknown environment" 2 "" preview latest
check "no copy" 1 "" staging
check "shell text as copy" 2 "" staging "\$(id)"
check "path as copy" 2 "" staging "../$copy"
DEPLOY_HOST='' check "no host" 1 "" staging latest
check "list" 0 "$compose docker compose run --rm --no-deps -T --entrypoint /bin/sh backup /backup.sh list" staging list
check "latest" 0 "$compose restore latest" staging latest
check "named copy" 0 "$compose restore $copy" staging "$copy"
grep -qx output "$work/output" || { echo "FAIL named copy: the output of the host is not shown"; failed=1; }
FAKE_RESULT=3 check "failed restore" 3 "$compose restore latest" staging latest
FAKE_LOCKED=1 check "during a deployment" 1 "" staging latest
# Left by a release that broke the database: this is when a restore is needed.
touch "$FAKE_ROOT/staging/deploying"
check "after a broken deployment" 0 "$compose restore latest" staging latest

[[ $failed == 0 ]] && echo "restore.sh: all cases pass"
exit "$failed"
