# VEYLIX - ACTIVE CONTEXT

**Updated:** 2026-12-05 | **Mode:** Act | **Last shipped:** D-147
(**the backup script no longer lies, and the tree is LF**) | **Next release:** v1.0.2

**Install status:** live on `dnj-vm-3` (Ubuntu 24.04, 3X-UI running) - v1.0.1
installed, `veylixd` + `caddy` + `x-ui` all active, `/api/ready` 200, Super Admin
signs in at **`/staff/login`**.

**Gate status:** selftest **188 PASS / 0 FAIL** | t23 **8/8** | backend
**17/17 packages** | lint 0 errors | audit OK.

## The headline

**`deploy/veylix-backup.sh` exited 1 after a successful backup and left the
service down.** One line - an `EXIT` trap reading a `local` variable that no
longer existed - meant `update`, `downgrade` and `rollback` were blocked on
**every host**, and the command you run *because something is wrong* stopped the
platform. Fixed and verified live: `EXIT=0`, service `active`, `readiness=200`.

Full write-up: `DECISIONS.md` D-145 | ledger IL-145.

## What is fixed but NOT yet on the server

Everything below is in the tree and unreleased. **v1.0.2 is the release that puts
it on the host.**

| Fix | Symptom it removes |
|---|---|
| D-143 - `VEYLIX_REPO` placeholder | `vey update` -> `github.com/your-org/veylix` -> 404 |
| D-141 - `doctor` false alarm | fresh install exits 1 |
| D-142 - `:80` in the base URL | sign-in 403 |
| D-144 - `ports` claimed https | a URL that cannot connect |
| D-145 - backup exit code | **update/downgrade blocked; service left down** |
| D-146 - CRLF tree | `$'\r': command not found` from a bundle |
| Menu (theme/statusline/list) | no box, no health line, no `list` |
| `vui` / `v-ui` / `veylix` | the owner's `v-ui` typed nothing |

## The owner''s actual words, and the answer

> *"ko bn v-ui kiala gahala server ekedi menu eka open karnna benuwa mokuth enne nane"*

**`v-ui` was never a command.** The menu is `sudo vey` - and it was working the
whole time. Guessing a name is the first thing anyone does, so the installer now
creates `vui`, `v-ui` and `veylix` as symlinks, an unknown word gets
*"did you mean ..."* plus a pointer to `vey list`, and `vey list` enumerates
everything. It must never shadow `x-ui` - that belongs to 3X-UI.

## Lessons that should outlive this session

- **A guard that can never pass blocks the feature it guards.** The backup
  "safety check" had never once succeeded. Nothing tested that it *could*.
- **Test the exit code, not the output.** The script printed `backup complete`.
  It was still broken.
- **A comment is not a gate.** CRLF was documented in `docs/INSTALL.md` last
  session and came back within one. T25 exists because of that.
- **Two different `403`s, two different causes.** Read the body (D-142).
- **Check which portal the page is before debugging auth.** `/login` is the
  customer portal; staff use `/staff/login`.

## Next, in order

1. **Publish v1.0.2** with the fixed `deploy/veylix-backup.sh` in the bundle.
2. One-liner on the host -> confirm `sudo vey` box menu, `sudo v-ui`, `vey list`,
   `vey versions` reading the real feed, `vey backup` at exit 0.
3. Then and only then: real `update`, real `downgrade --restore-backup`,
   `uninstall` (keep data) + reinstall.
4. **A domain for TLS** - `vey cert` correctly refuses a bare IP. Owner''s call.
5. **Rotate the SSH key** pasted into chat earlier.

## Standing facts

- **There is no Git repository** in this workspace. Review by reading files.
- **Memory lives in `docs/cline/activeContext.md` and `progress.md`.**
- **`./veylix-ui demo/` is a separate application.** Never cite it for Veylix.
- `go test -race` is **BLOCKED** here (no C compiler). Report BLOCKED.
- `bash` is `C:\Program Files\Git\bin\bash.exe`. PowerShell mangles complex
  remote scripts - base64 the script and pipe it to `bash -s`.
- **Never edit a file with PowerShell `-replace` on a decorated tree.** It
  dropped an em-dash and took a restore to fix. Use the editor tool.