#!/usr/bin/env bash
# t23-backup-exit.sh - prove deploy/veylix-backup.sh reports success honestly.
#
# This exists because of a defect measured on a live host: the EXIT trap read a
# `local` variable that no longer existed when it fired, so under `set -u` the
# trap itself failed. The backup had completed ("backup complete: ..." on
# stdout) but the script exited 1 AND never restarted the service - `vey status`
# afterwards said inactive / unreachable. Because `vey update` treats a non-zero
# backup as fatal, EVERY update, downgrade and rollback on EVERY host was
# blocked by a guard that could never pass.
#
# What is asserted:
#   T23.1  a successful backup exits 0                 (the reported bug)
#   T23.2  the service IS restarted                    (the silent outage)
#   T23.3  a restart failure does NOT change the exit code
#   T23.4  a failing verify still exits non-zero       (negative control)
#   T23.5  no `local was_running` remains anywhere     (source gate)
#   T23.6  the trap does not reference a local         (source gate)
#
# Runs entirely in a temp tree with stubbed systemctl: no real service, no real
# database, no root, no network.

set -uo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
SCRIPT="$ROOT/deploy/veylix-backup.sh"
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

fail=0
pass=0
ok() { pass=$((pass + 1)); printf 'PASS  %s\n' "$1"; }
bad() { fail=$((fail + 1)); printf 'FAIL  %s\n' "$1"; [ $# -gt 1 ] && printf '      %s\n' "$2"; }

[ -f "$SCRIPT" ] || { bad "T23 the backup script exists" "missing $SCRIPT"; exit 1; }

# --- stubs ------------------------------------------------------------------
# systemctl answers is-active with $STUB_ACTIVE and records every call, so the
# test can prove `start` was actually invoked rather than assuming it.
STUB="$WORK/bin"
mkdir -p "$STUB"
cat >"$STUB/systemctl" <<'STUBEOF'
#!/usr/bin/env bash
echo "$*" >>"$STUB_CALLS"
case "$1" in
	is-active) [ "${STUB_ACTIVE:-active}" = active ] && exit 0 || exit 1 ;;
	start) exit "${STUB_START_RC:-0}" ;;
	stop) exit 0 ;;
esac
exit 0
STUBEOF
chmod +x "$STUB/systemctl"

# need_root calls `id -u`. Stub it so the harness runs unprivileged: the point
# under test is the trap/exit-code behaviour, not the root gate (which is
# covered by T23.4's negative control running as a normal user... on a host
# where we ARE root, so the stub is what keeps the two cases distinguishable).
cat >"$STUB/id" <<'STUBEOF'
#!/usr/bin/env bash
if [ "$1" = "-u" ]; then echo 0; exit 0; fi
exec /usr/bin/id "$@"
STUBEOF
chmod +x "$STUB/id"

# A minimal VALID SQLite database, so verify_db's real integrity_check passes.
#
# A hand-written header is not enough: this machine has sqlite3 installed, so
# verify_db takes the integrity path, and a fake file fails with "file is not a
# database". Building the fixture with the same tool keeps the test honest -
# it proves the backup of a real database verifies.
mkdb() {
	mkdir -p "$1"
	if command -v sqlite3 >/dev/null 2>&1; then
		sqlite3 "$1/veylix.db" <<'SQL' >"$WORK/mkdb.log" 2>&1
CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT);
INSERT INTO schema_migrations (version, applied_at) VALUES (29, '2026-01-01T00:00:00Z');
SQL
	else
		# No sqlite3 on this host: the script falls back to the header check,
		# so a header is all the fixture needs to be.
		printf 'SQLite format 3\0' >"$1/veylix.db"
		head -c 512 /dev/zero >>"$1/veylix.db"
	fi
	[ -f "$1/veylix.db" ] || { echo "mkdb: could not create a fixture database" >&2; return 1; }
}

run_case() { # dir, then env assignments as args
	local data=$1
	shift
	STUB_CALLS="$WORK/calls" \
		PATH="$STUB:$PATH" \
		VEYLIX_DATA_DIR="$data" \
		VEYLIX_KEY_DIR="$data" \
		VEYLIX_BACKUP_DIR="$WORK/backups" \
		"$@" bash "$SCRIPT" backup >"$WORK/out.txt" 2>&1
	echo $?
}

# --- T23.1 / T23.2: the reported bug ----------------------------------------
DATA="$WORK/data1"
mkdb "$DATA"
: >"$WORK/calls"
rc=$(run_case "$DATA" env STUB_ACTIVE=active)
if [ "$rc" -eq 0 ]; then
	ok "T23.1 a successful backup exits 0"
else
	bad "T23.1 a successful backup exits 0" "exit=$rc; output: $(tr '\n' '|' <"$WORK/out.txt")"
fi
if grep -qx 'start veylixd' "$WORK/calls"; then
	ok "T23.2 the service is restarted after a backup"
else
	bad "T23.2 the service is restarted after a backup" "systemctl calls: $(tr '\n' '|' <"$WORK/calls")"
fi
if grep -q 'unbound variable' "$WORK/out.txt"; then
	bad "T23.2 no unbound-variable error from the trap" "$(grep 'unbound' "$WORK/out.txt")"
else
	ok "T23.2 no unbound-variable error from the trap"
fi

# --- T23.3: a restart failure must not rewrite the result -------------------
DATA="$WORK/data2"
mkdb "$DATA"
: >"$WORK/calls"
rc=$(run_case "$DATA" env STUB_ACTIVE=active STUB_START_RC=1)
if [ "$rc" -eq 0 ]; then
	ok "T23.3 a failed restart does not change a successful backup's exit code"
else
	bad "T23.3 a failed restart keeps exit 0" "exit=$rc; output: $(tr '\n' '|' <"$WORK/out.txt")"
fi
if grep -q 'could not restart' "$WORK/out.txt"; then
	ok "T23.3 a failed restart is reported to the operator"
else
	bad "T23.3 a failed restart is reported" "output: $(tr '\n' '|' <"$WORK/out.txt")"
fi

# --- T23.4: negative control - a real failure still fails -------------------
# No database at all: copy_state must die, and the exit code must NOT be 0.
DATA="$WORK/empty"
mkdir -p "$DATA"
: >"$WORK/calls"
rc=$(run_case "$DATA" env STUB_ACTIVE=active)
if [ "$rc" -ne 0 ]; then
	ok "T23.4 a backup with no database still exits non-zero"
else
	bad "T23.4 a backup with no database still exits non-zero" \
		"exit=0; the failure branch is dead: $(tr '\n' '|' <"$WORK/out.txt")"
fi

# --- T23.5 / T23.6: source gates --------------------------------------------
if grep -qE '^[[:space:]]*local was_running' "$SCRIPT"; then
	bad "T23.5 was_running is not function-local" "an EXIT trap cannot read a local"
else
	ok "T23.5 was_running is not function-local"
fi
# No trap may reference a $name that isn't a module-scope variable or a
# builtin. The only trap this script needs is the restart handler.
if grep -nE "trap '.*\\\$\{?[a-z_]+\}?" "$SCRIPT" | grep -vq 'trap restore_service EXIT'; then
	bad "T23.6 no single-quoted trap with variable expansion remains" \
		"$(grep -nE "trap '" "$SCRIPT" | head -n 2)"
else
	ok "T23.6 no single-quoted trap with variable expansion remains"
fi

printf '\n'
if [ "$fail" -eq 0 ]; then
	printf 'veylix-backup.sh: %d checks passed\n' "$pass"
	exit 0
fi
printf 'veylix-backup.sh: %d check(s) FAILED (%d passed)\n' "$fail" "$pass"
exit 1
