#!/usr/bin/env bash
# Tests restore.sh with a fake docker command: whatever stops the restore, the product starts again. Run
# it from the repository root.
set -euo pipefail

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export FAKE_LOG=$work/log
mkdir "$work/bin"
cat >"$work/bin/docker" <<'FAKE'
#!/usr/bin/env bash
case " $* " in
  *" up --detach --wait postgres "*) echo postgres ;;
  *" check "*) echo check ;;
  *" stop "*) echo stop ;;
  *" restore "*) echo restore ;;
  *" up "*) echo up ;;
esac >>"$FAKE_LOG"
[[ " $* " != *" check "* ]] || echo area-20261227T000000Z.dump
[[ -z ${FAKE_FAILS:-} || " $* " != *" $FAKE_FAILS "* ]] || exit 3
[[ -z ${FAKE_SIGNAL:-} || " $* " != *" restore "* ]] || kill "-$FAKE_SIGNAL" "$PPID"
FAKE
chmod +x "$work/bin/docker"

failed=0
# check <name> <expected exit code> <expected steps>
check() {
  local got=0 steps
  : >"$FAKE_LOG"
  PATH="$work/bin:$PATH" bash deploy/compose/restore.sh latest >"$work/output" 2>&1 || got=$?
  steps=$(tr '\n' ' ' <"$FAKE_LOG")
  [[ $got == "$2" && $steps == "$3 " ]] && return
  echo "FAIL $1: exit $got, want $2; steps: $steps, want $3; $(cat "$work/output")"
  failed=1
}

check "restore" 0 "postgres check stop restore up"
FAKE_FAILS=check check "bad copy" 3 "postgres check"
FAKE_FAILS=stop check "failed stop" 3 "postgres check stop up"
FAKE_FAILS=restore check "failed restore" 3 "postgres check stop restore up"
grep -q FAILED "$work/output" || { echo "FAIL failed restore: not reported"; failed=1; }
# Not INT, which a shell started in the background ignores, nor PIPE, which the runners of CI ignore: a
# script cannot trap a signal that its caller ignores.
for signal in HUP TERM; do
  FAKE_SIGNAL=$signal check "$signal" 1 "postgres check stop restore up"
done

[[ $failed == 0 ]] && echo "restore.sh (compose): all cases pass"
exit "$failed"
