# VEYLIX - ACTIVE CONTEXT

**Updated:** 2026-12-05 | **Mode:** Act | **Shipped:** v1.0.2 (tag `v1.0.2`) | **Next:** v1.0.3

**Install status:** live on `dnj-vm-3` (Ubuntu 24.04, 3X-UI running). **v1.0.2**, upgraded
by `vey update` itself. `veylixd` + `caddy` + `x-ui` active, `readiness=200`. Staff sign in
at **`/staff/login`**.

**Gate status:** selftest **188 PASS / 0 FAIL** | t23 **8/8** | backend **17/17 packages** |
gofmt/vet/build clean | lint 0 errors | audit OK.

## What the one-liner + menu now do, measured on the host

`vey update` v1.0.1 -> v1.0.2 ran end to end: backup ok, download ok, checksum ok, swap,
restart, readiness ok. `vey backup` exits 0 and leaves the service UP. `sudo vey` draws the
box menu with a live health line. `vey list` works. `vui` / `v-ui` / `veylix` resolve and
`x-ui` is untouched. `vey uninstall --dry-run` is correct.

## The four defects that made this look impossible

| # | Defect | Effect |
|---|---|---|
| D-145 | `veylix-backup.sh` EXIT trap read a `local` | exited 1 after success AND left the service DOWN -> update/downgrade/rollback blocked everywhere |
| D-143 | `VEYLIX_REPO` placeholder, never read by the CLI | `update` fetched `github.com/your-org/veylix` -> 404 |
| D-146 | every shell script was CRLF | `$'\r': command not found` from any bundle built from the tree |
| D-148 | `parseArgs` used `fs.Parse` verbatim | `downgrade v1.0.1 --restore-backup <dir>` refused its own printed form |

## Lessons that should outlive this session

- **A guard that can never pass blocks the feature it guards.** The backup "safety check"
had never once succeeded.
- **Test the exit code, not the output.** The script printed `backup complete`. It was broken.
- **A gate can pass against corrupted expectations.** T23's ellipsis asserted the mojibake
because the test file held the same wrong bytes. Now it names U+2026 and rejects mojibake.
- **A comment is not a gate.** CRLF was documented last session and returned within one. T25.

## Next, in order

1. Cut **v1.0.3** so the `parseArgs` fix reaches a release (the binary on the host currently
has it only via a hand-copied `/tmp/vey103`).
2. Real `downgrade` (not just `--dry-run`) to v1.0.1 and back.
3. `vey uninstall` (keep data) -> confirm data intact -> one-liner -> confirm restore.
4. **A domain for TLS** - `vey cert` correctly refuses a bare IP. Owner call.
5. **Rotate the SSH key** pasted into chat earlier.

## Standing facts

- **No `git init`.** The repo exists (`origin` = `janith-15/Veylix-1`); never reset it.
- **`./veylix-ui demo/` is a separate application.** Never cite it for Veylix.
- `go test -race` is **BLOCKED** (no C compiler). Report BLOCKED, never PASS.
- `bash` is `C:\Program Files\Git\bin\bash.exe`. Run Windows->Linux text work through it.
- **Never round-trip a decorated file through PowerShell.** `-replace` + `Out-File` dropped an
  em-dash and box-drawing characters into mojibake that a test then asserted as correct.
  Use the editor tool, or `git show > file` inside bash.
- Pipe complex remote scripts as base64: `echo $B64 | base64 -d | bash`.
