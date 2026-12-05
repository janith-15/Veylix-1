# VEYLIX â€” PROGRESS LOG

**Append-only.** New entries go at the bottom, newest last. Never edit or delete
an earlier entry â€” a correction is a new entry that supersedes it.

Format: one `##` heading per session, dated `YYYY-MM-DD`, then what changed,
what was actually run, its result, and what was **not** verified.

---

## 2026-11-06 â€” Cline development environment established

**Scope:** create the project's permanent Cline configuration. Additive only.

**Created (17 files):**

| Group | Files |
|---|---|
| Rules | `.clinerules/01-project-core.md`, `02-architecture-boundaries.md`, `03-security.md`, `04-change-control.md`, `05-quality-testing.md` |
| Skills | `.clinerules/skills/veylix-architecture/SKILL.md`, `veylix-security/SKILL.md`, `veylix-3xui-integration/SKILL.md`, `veylix-database-engineering/SKILL.md`, `veylix-ui-ux/SKILL.md`, `veylix-testing-review/SKILL.md` |
| Workflows | `.clinerules/workflows/feature-development.md`, `bug-fixing.md`, `security-review.md`, `release-readiness.md` |
| Memory | `docs/cline/activeContext.md`, `docs/cline/progress.md` |

**Environment verified before creation:** Cline extension
`saoudrizwan.claude-dev` **4.1.26**. Skills supported and enabled by default in
both act and plan mode. Config resolution confirmed from the extension bundle:
rules `./.clinerules`, workflows `./.clinerules/workflows`, skills scanned in
`./.clinerules/skills`, `./.cline/skills`, `./.claude/skills`, `./.agents/skills`
plus the global equivalents. **No Memory Bank in this version** â€” hence plain
Markdown memory files.

**Pre-creation gate:** all 21 target paths (4 directories, 17 files) confirmed
absent. No `.git` present. Nothing overwritten.

**Deliberately NOT done:** no `AGENTS.md` (would duplicate the Master Product
Bible inside always-on context). No edit to `./MASTER_PRODUCT_BIBLE.md`,
`./docs/DOC_INDEX.md`, `.vscode/`, or the existing Context7 MCP configuration.
No package install. No MCP connection. No `git init`.

**Not verified / blocked:**

- Cline UI activation of the rules, skills and workflows was **not** confirmed.
  That requires a window reload, which was outside this scope. The bundle
  behaviour is verified; the UI listing is not.
- `go test -race` â€” **BLOCKED**, no C compiler on this machine (pre-existing,
  unchanged by this session).
- No application gate was run in this session, because no application code was
  changed. Run the Rule 05 gates before any release claim.

**R1â€“R7:** recorded as historical investigation context (architecture,
frontend, backend, database, API/3X-UI, security-deployment-performance,
documentation-roadmap). They are **not** present in this repository under those
labels; nothing was invented to fill the gap.

---

## 2026-11-07 - UI improvement programme, Phase A (route-level code splitting)

**Task:** raise the existing frontend to a premium SaaS/VPN dashboard standard without
rebuilding it. Work is sequenced A -> E; this session completed **Phase A only**.

**Phase 1 audit (read-only) findings:**

- Stack confirmed: React 19.3, TS ~6.0, Vite 8.3, Tailwind 4 (token-mapped `@theme`,
  preflight intentionally skipped), react-router 7, zustand 5, lucide-react, three.
- **Not installed and deliberately not added:** shadcn/ui, Magic UI, Aceternity, React
  Bits, Motion/framer-motion, Recharts, TanStack Table, TanStack Query, React Hook Form,
  Zod, Sonner. Verified by grep across 174 files: zero imports.
- A full design system already exists: 25 `components/ui` primitives, 5 dependency-free
  charts, a 6-preset theme engine with 19 scenes and a live Theme Studio, `AsyncState`
  for loading/error/empty/retry, and 17 zustand stores with no mocks.
- 11 large global stylesheets (~5,400 lines, 189 kB CSS) with no component scoping.
- **The one measured defect: no route-level code splitting.**

**Phase A implemented:**

- `frontend/src/App.tsx` - ~30 page imports converted to `React.lazy`. Shell, guards and
  the public doors stay eager. In-shell routes share a single `ShellSuspense` boundary
  mounted as a Route **below** `AppShell`, so the sidebar and topbar never unmount.
- `frontend/src/components/layout/layout.css` - `.route-fallback`, tokens only, with the
  animation suppressed under `.reduce-motion` / `.low-resource`.
- No dependency added. No page, store, API or behaviour changed.

**Measured result:** main JS 754.83 kB -> **321.05 kB** (gzip 215.69 -> **96.61 kB**);
initial CSS 189.07 kB -> **103.32 kB**. 24 page chunks. The only remaining >500 kB chunk
is `threeScene` (536 kB), which was already lazy and opt-in before this session.

**Gates actually run:** `npx tsc -b` clean; `npm run build` 0 errors; `npm run lint`
0 warnings / 0 errors (174 files); `npm run audit` OK; `npm run audit:selftest` OK
(8 positive + 6 negative); headless-Chrome `verify-dashboard.mjs` on 7 lazy routes with
`consoleErrors: []` on every one.

**NOT run:** `npm run docs:verify` (Phase E).

**Incident (self-reported):** the ledger was truncated during the append. Restored from
`H:\my apps\Veylix-2 - Copy` (153,125 bytes) and re-written with the editor tool in
ASCII. Recorded in `docs/IMPROVEMENT_LEDGER.md` under "pass 2 - process incident".
**PowerShell `Set-Content` is no longer used to edit documentation.**

**Remaining phases:** B (light/dark toggle), C (visual polish via existing primitives),
D (AsyncState sweep), E (full gate run + records).


---

## Recovery entry template (append-only; use when resuming an interrupted session)

Copy this block when a session is resumed and fill it truthfully. A field you do
not know is `unknown` - never a guess.

```
## YYYY-MM-DD - <session subject>

- Task in flight:
- Stages completed:
- Stages pending:
- Files modified:
- Files created:
- Tests / commands executed (with verdicts):
- Known problems / blockers:
- Decisions made (D-nnn if behaviour changed):
- Next recommended action:
```

**Never** record a password, token, key, PAT, cookie, panel credential or
personal user data in this file. Record *that* a secret exists and where it is
supposed to live - never its value.

---

## 2026-11-07 - Cline development environment enhancement (MCP + workflows)

**Scope:** tooling and workflow configuration only. **No Veylix application
source, no production data, no secret was read or modified.** Context7 MCP
preserved byte-for-byte.

**Stage 0 - audit (read-only).** Verified Cline `saoudrizwan.claude-dev` 4.1.26,
Node 24.19.0, npm 11.17.0, Go 1.27.1, system Chrome present, no Git repository.
Discovered the live MCP config is at
`%USERPROFILE%\.cline\data\settings\cline_mcp_settings.json` (the legacy
`globalStorage\...\settings\` path does not exist in this build). Read the
shipped bundle to establish, rather than guess, that 4.1.26 supports `stdio`,
`sse` and `streamableHttp`, validates that URLs are HTTPS-unless-loopback with no
userinfo/fragment, forwards custom headers same-origin only, and has a built-in
interactive OAuth flow (PKCE S256, callback `/mcp/oauth/callback`, ports
1456-1458) that relies on dynamic client registration unless an `oauthClient` is
pre-registered.

**Stage 1 - backup.** MCP settings backed up twice with matching SHA256
(`EA05CBAE...1BBB0`): beside the original as
`cline_mcp_settings.json.bak-20261107-011359`, and to `%TEMP%`. All 8 documents
to be edited were backed up to `%TEMP%\veylix-cline-bak-20261107-011359`. The 3
new file targets were confirmed absent before creation.

**Stage 2 - Playwright MCP - PASS.** `@playwright/mcp` 0.0.84 (`engines.node
>=18`), configured as `stdio`:
`npx --yes @playwright/mcp@latest --headless --isolated --browser chrome --viewport-size 1280x720`.
`--isolated` keeps the profile in memory (nothing persisted to disk);
`--browser chrome` uses the installed system Chrome, so **no browser binaries
were downloaded**. Verified by a real MCP stdio handshake: `initialize` returned
`serverInfo {name:"Playwright", version:"1.65.0-alpha-2026-10-30"}` and
`tools/list` returned **25** tools (`browser_navigate`, `browser_snapshot`,
`browser_click`, ...). A full smoke test against a throwaway `%TEMP%` page passed
navigate -> snapshot -> click -> evaluate, with `statusText=clicked-ok`.
**Honest note:** the first smoke run FAILED because the probe hardcoded an
element ref (`e3`) that was the paragraph, not the button (`e4`). The server was
correct; the probe was wrong. Fixed by resolving the ref from the snapshot. No
product defect was involved.

**Stage 3 - GitHub MCP - configured, DISABLED (blocked).** Added
`https://api.githubcopilot.com/mcp/readonly` with
`X-MCP-Toolsets: context,repos,issues,pull_requests`, `X-MCP-Readonly: true` and
`"disabled": true`. **No credentials in any file.** Blocker established by probe,
not assumption: the endpoint returns `401` with a valid `resource_metadata`, and
`https://github.com/.well-known/oauth-authorization-server/login/oauth`
advertises `authorization_endpoint`, `token_endpoint`, device flow and `S256`
**but no `registration_endpoint`** - so dynamic client registration is
unavailable and Cline's automated OAuth cannot self-register. Owner decision: G3
(leave disabled, document, no secrets). Enabling later requires an
owner-registered OAuth app with callback
`http://localhost:1456/mcp/oauth/callback`. Recorded in `docs/TOOLING_STATUS.md`.

**Stage 4 - QA improvements.** Added an 11-area QA coverage map to
`05-quality-testing.md`, each area bound to an **existing** command. Added the
Playwright-vs-`verify-*.mjs` boundary rule (only the committed scripts are a
browser gate) and a per-layer isolated-data restatement to the
`veylix-testing-review` skill. Added one discoverability pointer each to
`feature-development.md` and `bug-fixing.md`. No new gate command was invented.

**Stage 5 - code review workflow - created.**
`.clinerules/workflows/code-review.md`, read-only by design, 10 stages covering
the requested inspection areas (security depth delegated to `security-review.md`,
plus authz, RBAC/IDOR, query efficiency, leaks, error handling,
duplication/boundary drift, API compatibility, frontend performance, regressions)
and a P0-P3 findings table.

**Stage 7 - performance workflow - created.**
`.clinerules/workflows/performance-verification.md`, 7 stages, every report row
labelled MEASURED or ESTIMATED, keyed to the 1 vCPU / 500 MB constraint. Baseline
captured from the real build output: `index-*.js` 321,995 B, `threeScene-*.js`
536,462 B, `ui-*.js` 129,522 B, 81 files totalling 1,516,820 B.

**Stage 8 - deployment QA - added.** `release-readiness.md` gained Stage 5b with
13 fresh-install checks (isolated data dir, DB init, first Super Admin, empty
initial data, secret generation, config, panel-URL SSRF refusal, HTTPS,
migrations from empty, backup/restore, restart/recovery, resource use,
prerequisites) plus matching rows in the truthful status table.

**Stage 9 - routing - added.** `.clinerules/06-tooling-and-routing.md` (70 lines,
within the approved 60-80 budget), 2 rows in the Rule 01 documentation map, and a
workflow-selection table. `docs/TOOLING_STATUS.md` created as the single home for
MCP status and the DCR blocker.

**Stage 6 - memory.** Recovery block added to `docs/cline/activeContext.md` with
all 8 required fields; the previous session's Phases A-E record kept under an
explicit "previous session" heading rather than deleted; the frontend baseline
added with its provenance and labelled as not re-run in this session. This entry
plus the template above appended to `progress.md`. Existing entries untouched.

**Verification actually performed:** MCP config re-read and schema-validated
against the bundle's Zod union (both enabled servers valid); Context7 block
confirmed identical before and after, twice; secret scan over the config and all
8 edited documents found none; Playwright handshake and browser smoke test with
real output; workflow/skill inventories and heading structure re-read; the new
routing rule checked against its line budget.

**NOT verified / blocked (stated plainly):**

- **GitHub MCP live tools - BLOCKED** by the missing `registration_endpoint`
  described above. Reported as blocked, never as working.
- **Cline UI listing of the new rules/skills/workflows - NOT VERIFIED.** The
  files and their format are verified, but this build caches `.clinerules/` at
  window start, so the sidebar listing requires a **window reload**. Not claimed.
- **`go test -race` - BLOCKED** (no C compiler; pre-existing).
- **Application gates were not re-run.** No application code changed in this
  session, so `go build` / `go test` / `npm run build` were not executed. The
  gate results in `activeContext.md` are the previous session's and are labelled
  as such.

**Pre-existing defect noted, deliberately NOT fixed:**
`docs/cline/activeContext.md` contains mojibake (`a-e` rendered as `â€“`) from an
earlier encoding round-trip, and a UTF-8 BOM. Fixing it is out of scope without
explicit approval and was not done.


### Stage 10 - verification results (A-M)

| Check | Verdict | Evidence |
|---|---|---|
| A. Existing rules available | **PASS** | 6 rule files listed in `.clinerules/`; `01`-`05` present and unrenamed, `06` added |
| B. Existing skills available | **PASS** | 6 skill dirs, each with `SKILL.md` present; testing-review front-matter intact after edit |
| C. Existing workflows available | **PASS** | 6 workflows; the original 4 (`feature-development`, `bug-fixing`, `security-review`, `release-readiness`) all present |
| D. Context7 unchanged | **PASS** | extracted `context7` object identical before/after: 123 chars, exact match, same indentation, `streamableHttp` + same URL |
| E. Playwright connects + exposes tools | **PASS** | live stdio handshake rerun: `initialize` OK, `protocolVersion 2025-06-18`, 25 tools |
| F. GitHub exposes read-only tools | **BLOCKED** | entry present and correct (`/mcp/readonly`, readonly headers, `disabled: true`, no auth header) but not connected - DCR absent upstream |
| G. Authentication working where required | **PARTIAL** | context7 needs none; playwright needs none (local); github **BLOCKED** |
| H. New workflows discoverable | **PASS** | `code-review` referenced 3x, `performance-verification` 4x, `06-tooling-and-routing` 3x across entry-point docs |
| I. Memory docs consistent | **PASS** | recovery block has all 8 fields; 2026-11-07 entry present; recovery template present; 2026-11-06 and Phase A history retained |
| J. No application source changed | **PASS** | 0 files newer than session start under `backend/` or `frontend/src/` |
| K. No production data / secrets touched | **PASS** | `var/` 0 changed, `records/` 0 changed. `.veylix-secrets/veylix.db-wal` showed a new mtime - **not** an agent action: a `veylixd` process (PID 14668, started 11/6 21:11, before this session) holds that SQLite DB open and writes its WAL as it serves requests. Directory was never read for content. |
| L. No Git init / Git operation | **PASS** | `.git` absent; no `git` command was run this session |
| M. Config restorable from backup | **PASS** | backup is valid JSON (159 B, 1 server); live is 742 B (3 servers); restore command verified, **not applied** |

**Housekeeping:** two `node` processes left by the MCP probes (PID 7636, 18208)
were stopped; none remain. The pre-existing `veylixd` dev server was left
running and untouched.

**Secret scan:** 13 files (config + all touched docs) scanned for PAT/private-key/
Bearer shapes - 0 suspicious.

**Still requires the user:** reload the VS Code window so Cline re-reads
`.clinerules/` and shows 6 rules, 6 skills, 6 workflows and the Playwright MCP
server. Until then the UI listing is **NOT VERIFIED** and must not be claimed.



---

## 2026-11-07 â€” GitHub MCP: OAuth client ID configured (user-level only)

**Scope:** the user-level MCP settings file only â€”
`C:\Users\<user>\.cline\data\settings\cline_mcp_settings.json`. Nothing under
`backend/`, `frontend/`, `var/`, `.veylix-secrets/` or `.vscode/` was touched.
No Git operation. No application source changed.

**Change:** three lines added to the existing `github` entry:

```json
"oauthClient": { "clientId": "Ov23liWpWahs7rga9AlE" }
```

No secret, no `Authorization` header, no token written. Backup taken first
(`.bak-oauth-20261107-014038`).

**Credential triage (before editing):** both owner-supplied values were tested,
not trusted. Neither is a usable access token (`401` on `GET /user` for each).
The pair *is* a valid OAuth App credential pair â€” proven by
`POST /login/oauth/access_token` with a dummy code returning
`200 {"error":"bad_verification_code"}` rather than
`incorrect_client_credentials`. The client secret, pasted into chat, must be
rotated by the owner.

**Run and result:**

| Check | Result |
|---|---|
| settings JSON parses, 3 servers | **PASS** |
| `context7` unchanged (normalised compare) | **PASS** |
| `playwright` unchanged (normalised compare) | **PASS** |
| `github.oauthClient.clientId` present | **PASS** |
| secret absent from disk (substring scan) | **PASS** |
| `Authorization` header absent from disk | **PASS** |
| github MCP `initialize` handshake | **NOT PASS** â€” `401` without token, `400 invalid_token` with the client ID |

**Not verified:** the GitHub MCP server is `PENDING_OAUTH`, **not ACTIVE**. No
successful `initialize` + `tools/list` was observed. That requires the owner to
register callback `http://localhost:1456/mcp/oauth/callback`, reload the VS Code
window, and click Authorise in Cline's MCP UI.

**Docs updated (append-only):** new `./records/2026-11-07-github-mcp-oauth-config.md`;
`./docs/TOOLING_STATUS.md` gained a superseding state table above the retained
pre-OAuth one.

---

## 2026-11-07 â€” GitHub MCP: OAuth abandoned, PAT-with-placeholder, server disabled

**Scope:** the user-level MCP settings file only, plus append-only docs. No
application source, no database, no `var/`, no `.veylix-secrets/`, no Git
operation, no credential written.

**Trigger.** The owner asked whether the supplied key
(`5569e85fâ€¦398d95`) had been configured correctly, because the GitHub MCP still
did not work. It had not been written, and it cannot work.

**What was actually run, and what it showed:**

| Command | Result |
|---|---|
| `POST https://github.com/login/oauth/access_token` (`client_id=Ov23liWpWahs7rga9AlE` + supplied secret + dummy code) | `200 {"error":"incorrect_client_credentials"}` |
| Same call, control, deliberately fake secret | `200 {"error":"incorrect_client_credentials"}` â€” **identical**, so the supplied secret is dead |
| `POST https://api.githubcopilot.com/mcp/readonly` `initialize`, no auth | `401`, `No access token was provided in this request` |
| `Get-Content -Raw` on user-level settings | parsed; 3 servers; `oauthClient` present, `disabled: false` |

The previous session's record saw `bad_verification_code` for this same pair;
it now returns `incorrect_client_credentials`. The secret has been rotated out
(or never belonged to this App). **It is unusable** â€” writing it anywhere would
have been wrong.

Second blocker, independent of the first: a GitHub OAuth App is a *confidential*
client, `/mcp/readonly` needs `client_secret` at token exchange, Cline has no
supported field for one, and `oauthClient` does not appear in Cline's published
MCP docs. The previous `clientId`-only block was never a supported config.

**The change (owner chose "placeholder only; do not receive the PAT in chat"):**

`C:\Users\Dhanu\.cline\data\settings\cline_mcp_settings.json`, `github` block only:

- `oauthClient` **removed** (and the client ID with it)
- `"disabled": true`
- `headers.Authorization = "Bearer PASTE_YOUR_FINE_GRAINED_PAT_HERE"` â€” a marked
  placeholder, **no token invented, no token requested or received**
- `url`, `type: streamableHttp`, `X-MCP-Toolsets`, `X-MCP-Readonly` unchanged
- `context7` and `playwright` unchanged (JSON-normalised compare: exact match)
- backup `cline_mcp_settings.json.bak-patoption-20261107-014711`
  (pre-edit SHA-256 `76D01AC0â€¦62099E`)

**Verification (all actually run):** JSON parses Â· `oauthClient` absent Â·
client ID absent Â· url exact Â· `type` exact Â· both `X-MCP-*` headers exact Â·
Authorization equals the placeholder exactly Â· `disabled` is `true` Â· `context7`
exact match Â· `playwright` exact match Â· backup present Â· dead secret `5569e85f`
absent Â· no `ghp_`/`github_pat_`/`gho_`/`ghu_`/`ghs_`/`ghr_` shape on disk.
**Every check `True`.**

**Not verified, stated plainly:** the github server is **DISABLED**. No
`initialize`, no `tools/list`, no tool call was attempted â€” deliberately, per the
owner's instruction. It is not ACTIVE and must not be recorded as such.

**Docs updated (append-only):** new
`./records/2026-11-07-github-mcp-pat-placeholder.md`; `./docs/DECISIONS.md`
gained **D-075**; `./docs/TOOLING_STATUS.md` gained a second superseding state
table above the retained earlier ones.

**Left for the owner:** mint a fine-grained read-only PAT; paste it over the
placeholder locally (keep the `Bearer ` prefix); set `"disabled": false`; reload
the VS Code window; confirm `tools/list`; only then flip the status here. Delete
or re-check the old OAuth App, whose secret was pasted into chat.

---

## 2026-11-07 â€” GitHub MCP `github` block rewritten to the owner-specified shape

**Scope:** user-level MCP settings file ONLY
(`C:\Users\Dhanu\.cline\data\settings\cline_mcp_settings.json`). No application
source, no database, no `var/`, no `.veylix-secrets/`, no Git operation. **No
credential was written.**

**Instruction:** the owner supplied an exact `github` block and asked for it to
be applied. It was applied verbatim, with three deltas against the previous
state: `Authorization` placeholder changed to `Bearer YOUR_REAL_PAT`; key order
set to `type, url, disabled, headers`; and `timeout: 60` **removed** because the
owner's block does not contain it. `type`, `url`, `X-MCP-Toolsets` and
`X-MCP-Readonly` unchanged. `context7` and `playwright` untouched.

**Backup:** `cline_mcp_settings.json.bak-yolopat-20261107-015917` (836 bytes).
Pre-edit SHA-256 `71FF212Câ€¦C638C21D`, post-edit SHA-256 `431AC73Fâ€¦3BB83AB`.

**Verification (17 checks, all PASS, actually run):** JSON parses Â· three servers
Â· `github.type` exact Â· `github.url` exact Â· `github.disabled` is `false` Â· all
three headers exact Â· `timeout` absent Â· key order correct Â· `context7`
JSON-normalised exact match Â· `playwright` JSON-normalised exact match Â· old
placeholder gone Â· no `ghp_`/`github_pat_`/`gho_`/`ghu_`/`ghs_`/`ghr_` shape on
disk Â· `oauthClient` absent Â· dead client ID `Ov23liWpWahs7rga9AlE` absent Â·
dead secret `5569e85f` absent.

**Live probe with the configured headers:** `POST â€¦/mcp/readonly` `initialize`
â†’ **`400` `error="invalid_token", error_description="Invalid token"`**.

**Not verified, stated plainly:** the `github` server is **NOT ACTIVE and does
not work**. `tools/list` has never returned tools. `YOUR_REAL_PAT` is a
placeholder, not a credential. Behaviour change: `disabled` is now `false`
(previously `true`), so Cline will attempt to connect on reload and surface the
server as failing â€” visually different, equally safe, and the state the owner
asked for.

**Docs updated (append-only):** new
`./records/2026-11-07-github-mcp-owner-shape-rewrite.md`; `./docs/TOOLING_STATUS.md`
gained a new superseding state table above the retained earlier ones.

**Left for the owner:** replace `YOUR_REAL_PAT` with a real fine-grained
read-only PAT (`Metadata: Read` mandatory, plus `Contents`/`Issues`/`Pull
requests` Read), keep the `Bearer ` prefix, reload the VS Code window, confirm
`tools/list` returns tools, and only then record `github` ACTIVE. Delete or
re-check the old OAuth App, whose secret was pasted into chat and is dead.

---

## 2026-11-07 â€” GitHub MCP stopped working again; `headers` + `/readonly` restored

**Scope:** user-level MCP settings file ONLY. No application source, no database,
no `var/`, no `.veylix-secrets/`, no Git operation. **No credential was written.**

**Reported symptom:** "GitHub MCP is not working again." Investigated rather
than assumed a repeat of earlier causes.

**Root cause (two defects, not one).** The file had been rewritten at 22:55:21
(836 -> 647 bytes) and `mcpServers.github` had lost its **entire `headers`
object** â€” `headers` property `False`, `Authorization` `False`, Bearer value
length `0`, and `transport.url` was `https://api.githubcopilot.com/mcp/` with
**`/readonly` missing**. The missing header explains the auth failure; the
missing `/readonly` was a separate scope-safety regression that would have
pointed a valid token at the read-write surface.

**Fix:** `headers` restored (`Authorization: Bearer YOUR_REAL_PAT`,
`X-MCP-Toolsets`, `X-MCP-Readonly: true`), `/readonly` appended to the URL,
`disabled: false` and `timeout: 60` restored. `context7` and `playwright`
untouched.

**Backup:** `cline_mcp_settings.json.bak-prefixfix-20261107-230213` (647 bytes).
Pre-edit SHA `480365F3â€¦93CAEFE`, post-edit SHA `3404D843â€¦8E21110D`.

**Verification (18 checks, all PASS, actually run):** JSON parses Â· three servers
Â· `headers` now EXISTS Â· `transport.type` and `transport.url` exact Â· URL ends
`/readonly` Â· `Authorization` exact Â· both `X-MCP-*` exact Â· `disabled` false Â·
`timeout` 60 Â· key order Â· `context7` exact match Â· `playwright` exact match Â·
no token shape on disk Â· `oauthClient` absent Â· dead client ID / dead secret
`5569e85f` / leaked-token prefix absent Â· leaked-token body fragment absent.

**Differential probe (the proof the fix is real):** without `Authorization` the
endpoint returns `401 "No access token was provided in this request"`; with the
configured placeholder it returns `400 "Invalid token"`. The header is now on
the wire â€” `invalid_token` for a placeholder is the correct outcome.

**Not verified, stated plainly:** `github` is **NOT ACTIVE**; `tools/list` has
never returned tools; `YOUR_REAL_PAT` is a placeholder, not a credential. The
config is now correct; the credential is not.

**Data safety:** the PAT pasted into chat earlier was never written to the
settings file, to any repository file, to `./docs/` or to `./records/` â€”
confirmed by fragment scans (checks 17 and 18). It still must be revoked.

**Docs updated (append-only):** new
`./records/2026-11-07-github-mcp-headers-restored.md`; `./docs/TOOLING_STATUS.md`
gained a new superseding state table above the retained earlier ones.

**Left for the owner:** revoke the leaked PAT, mint a new fine-grained read-only
PAT, replace `YOUR_REAL_PAT` **by editing the file in VS Code or Notepad â€” not
through Cline's MCP UI, which is the likely author of the dropped `headers`**,
reload the VS Code window, confirm `tools/list`, and only then record ACTIVE.




---

## 2026-11-07 - Workflow system improvement: design-audit + installer workflows

**Task:** the owner asked whether the new installation-system requirements were
covered by the existing Cline workflows, and to improve the workflow system where
they were not.

**Audit finding (read-only, 18 files inspected: 6 rules, 6 skills, 6 workflows):**
the workflow system was well built - read-only review separation, honest
reporting vocabulary, the no-Git rule, the Playwright-vs-`verify-*.mjs`
boundary, MEASURED-vs-ESTIMATED labels and the data-safety rule were all present.
The gaps were **coverage**, not philosophy:

| Id | Severity | Gap |
|---|---|---|
| G1 | P0 | No workflow for auditing/designing a subsystem - the 13-deliverable installation audit had nowhere to run |
| G2 | P0 | No workflow for install/upgrade/repair/rollback/uninstall, a permanent Bible surface (section 14, tests 30-39) |
| G3 | P1 | `feature-development.md` had no audit stage |
| G5 | P1 | No data-loss risk register anywhere - the recorded twice-deleted-live-data incident was prose only |
| G6 | P1 | `release-readiness.md` Stage 5b duplicated the install checklist with no single owner |
| G7/G8 | P2 | No requirements-traceability or doc-truth reconciliation step |
| G9 | P2 | Workflow indices needed updating for new files |

**G10 and G11 were investigated and withdrawn - neither was a real defect.**
G10: `code-review.md` line 82 was **not** truncated; an earlier read hit the
character cap, not the file. G11: `check-workflows.mjs` validates
`.github/workflows/*.yml` (GitHub Actions), **not** `.clinerules/workflows/*.md`,
so no registration check for the new files is needed. Both recorded rather than
"fixed".

**Created (3 files):**

| File | Purpose |
|---|---|
| `.clinerules/workflows/system-design-audit.md` | 12 stages; 13 deliverables; five statuses; requirements vs proposals kept in separate tables; **ends at an approval gate** |
| `.clinerules/workflows/installation-and-deployment.md` | 7 stages; fresh vs upgrade branch; data-loss checks; `--dry-run` first; points at Stage 5b rather than copying it |
| `.clinerules/skills/veylix-deployment/SKILL.md` | three-way branch, `flock`, `gen_key`, checksum verify, preflight order, redaction, uninstall-preserves-data |

**Modified (4 files):** `01-project-core.md` and `06-tooling-and-routing.md`
(index both new files + a "how the workflows fit together" diagram),
`feature-development.md` (conditional **Stage 0**), `release-readiness.md`
(Stage 5b declared the single owner of the fresh-install check list).

**One defect I introduced and fixed:** the first `feature-development.md` edit
left a duplicated `## Stage 1` heading. Verified and removed; headings now read
Stage 0 through Stage 8 with no duplicates.

**Gates - actually run, real output:**

| Gate | Verdict | Output |
|---|---|---|
| `go build ./...` | **PASS** | exit 0 |
| `go vet ./...` | **PASS** | no output (clean), exit 0 |
| `go test ./... -count=1` | **PASS** | **12/12 packages ok** |
| `npm run lint` | **PASS** | 0 warnings, 0 errors, 175 files, 116 rules |
| `npm run audit` | **PASS** | "no unwired/demo claims" |
| `npm run docs:verify` | **PASS** | 21 migrations, 125 routes, 518 test functions in 13 packages |
| `check-workflows.mjs` | **PASS** | OK, 2 files |
| `go test -race` | **BLOCKED** | no C compiler on this machine |
| Cline UI listing of new workflow/skill | **NOT RUN** | needs a window reload |

**Correction recorded:** the route count is **125**, from `docs:verify` which
derives it from the tree. I had reported 128 earlier from a raw `mux.Handle`
grep, which counted multi-line registrations. The tool is the authority.

**Not verified, stated plainly:** the new workflow and skill have not been
exercised end to end - they have no consumer until the installation work starts.
Their Markdown structure and skill frontmatter are valid; their appearance in the
Cline UI is unconfirmed until a reload.

**Not done deliberately:** no installer code was written. `system-design-audit.md`
ends at an approval gate, and the installation design from the previous turn has
not been approved yet.


---

## 2026-11-07 - Installation system built: installer + vpn-platformctl CLI

**Owner question that drove this:** *"after the installer is built, if the
project is updated later, does the update reach the installer? Or is the
installer already a problem?"*

**Answer, and it shaped the whole design:** it is not a problem, because the
application is **entirely inside one binary**. Go code, every SQL migration and
the whole React UI compile into `veylixd`. So a new feature, a new migration or a
new page reaches an installed host as **a new binary**, and the installer does not
change at all. `install.sh` is a **one-time bootstrap**; `vpn-platformctl` is the
**permanent** update path. Consequently `install.sh` contains **no version number
and no schema knowledge** - it resolves `releases/latest/download` at run time.

**Built, in dependency order:**

| # | File | What it is |
|---|---|---|
| 1 | `docs/INSTALLATION_DESIGN.md` | the 12-section design of record; Â§2 maps Bible tests 30-39 to Built/Partial/Missing |
| 2 | `scripts/lib/common.sh` | shared library: `die` `say` `redact` `acquire_lock` `gen_key` `fingerprint` `verify_checksum` `wait_for_ready` `validate_domain` + preflight primitives |
| 3 | `scripts/lib/common.selftest.sh` | 31 checks |
| 4 | `backend/cmd/vpn-platformctl/` | Go CLI: `status` `doctor` `update` `rollback` `domain-set` `backup` `restore` `repair` `uninstall` + `main_test.go` |
| 5 | `install.sh` | the bootstrap: preflight (9 checks) then 10 numbered phases |
| 6 | `scripts/install.selftest.sh` | 31 guard checks |
| 7 | `.github/workflows/release.yml` | now also builds + checksums `vpn-platformctl-linux-<arch>` |
| 8 | `docs/INSTALL.md` Â§F | the truth table: 5 rows flipped, 4 kept `âŒ NOT PERFORMED` |

**Six defects found by the new tests, all fixed** (recorded as I-01â€¦I-06 in
`IMPROVEMENT_LEDGER.md`):

| Id | Sev | Defect |
|---|---|---|
| I-01 | P0 | `write_secret` printed "wrote the key" when `install -m` had failed - the key did not exist |
| I-02 | P0 | parsing flags twice made `update --channel` and `uninstall --purge-data` unreachable |
| I-03 | P1 | `redact` split on whitespace, so `VEYLIX_ENCRYPTION_KEY=<key>` passed through untouched |
| I-04 | P0 | the recursive-delete guard counted only `/`, so it refused **every** Windows path |
| I-05 | P1 | `uninstall --dry-run` blocked on an interactive prompt (would hang CI) |
| I-06 | P1 | a missing `flock` crashed and reported "lock held" instead of refusing clearly |

**Gates - actually run, real output:**

| Gate | Verdict | Output |
|---|---|---|
| `go build ./...` | **PASS** | exit 0 |
| `go vet ./...` | **PASS** | no output, exit 0 |
| `gofmt -l .` | **PASS** | empty |
| `go test ./... -count=1` | **PASS** | **13/13 packages ok** |
| `npm run lint` | **PASS** | 0 warnings, 0 errors, 175 files |
| `npm run audit` / `audit:selftest` | **PASS** | no unwired claims; 8 + 6 cases |
| `npm run docs:verify` | **PASS** | 21 migrations Â· 125 routes Â· 518 test functions |
| `npm run workflows:check` | **PASS** | 2 files OK |
| Linux cross-build of CLI | **PASS** | exit 0 |
| `common.selftest.sh` | **PASS** | 31 PASS, 1 SKIP |
| `install.selftest.sh` | **PASS** | 31 PASS, 1 SKIP |
| `shellcheck` | **NOT RUN** | not installed |
| Clean-VM install / HTTPS / restore rehearsal | **BLOCKED** | no Linux VM, no domain |
| `go test -race` | **BLOCKED** | no C compiler |

**The two SKIPs, named rather than hidden:** POSIX file modes cannot be
represented on Git Bash's `noacl` mount; and this host is Windows, so `preflight`
correctly refuses with `unsupported OS 'unknown'` before the later phases.

**Not claimed:** no clean Linux host has run the installer, no certificate has
been issued, no backup has been restored. Bible tests 30-34, 37, 38 and 39 are
**built, not verified**, and `docs/INSTALL.md` Â§F says so row by row.

**Not touched:** `backend/internal/**` (no route, no migration, no business
rule), `frontend/**`, `var/`, `records/`, `.veylix-secrets/`. **No Git operation**
- there is no repository in this workspace.

**Records:** new `records/2026-11-07-installation-system-build.md`;
`docs/DECISIONS.md` **D-079**; `docs/IMPROVEMENT_LEDGER.md` pass 7 (I-01â€¦I-06);
`docs/QA_REPORT.md` Â§3.1.


---

## 2026-11-07 - Documentation truth pass: seven stale register rows closed

**Trigger:** after the installation work, a read-only audit found that
`DISCREPANCY_REGISTER.md` still listed **P1 work as outstanding that was already
built**. The owner chose option A (documentation truth) over a VM run or
performance work.

**What the audit found, verified by reading the tree (not by trusting an earlier
document):**

| Row | The register said | The tree says |
|---|---|---|
| **D9** | "panel tagging has no screen" | `VpnsPage.tsx:184`, `:230` call `api.setPanelClientTag(...)` |
| **D15** | "no one-line installer" | `install.sh` + `vpn-platformctl` exist (D-079), 31 guard checks pass |
| **D16** | "no per-client FREE cap column" | `store/claims.go:39` `MonthlyLimit`, `:50` `FreeUsage(..., monthlyLimit int)` |
| **D4** | `SYSTEM_MAP.md`: "7 of 11 stores real", "2 done / 4 partial / 2 missing" | `src/stores/` holds **17**; 8 modules with real status |
| **D6/D7** | "72 routes", "7 migrations", "22 docs" | **125 routes**, **21 migrations**, **30 docs** |

**Files changed (documentation only â€” no code, no route, no migration):**

| File | Change |
|---|---|
| `docs/DISCREPANCY_REGISTER.md` | D4â€“D7, D9, D15, D16 â†’ **CLOSED** with a `file:line` each; new Â§2 entry `D4â€“D7, D9, D15, D16 Â· The register and four documents went stale`; **structure repaired** (rows D9â€“D16 had become stranded after Â§2 â€” moved back into Â§1) |
| `docs/DOC_INDEX.md` | 22 â†’ **30 documents**; 72 â†’ **125 routes**; D-029 â†’ **D-079**; added `INSTALLATION_DESIGN.md`, `TOOLING_STATUS.md`; install/upgrade/domain rows now name the real commands |
| `docs/FINAL_REPORT.md` | new 2026-11-07 banner with the corrected figure table; Â§1 migrations 7 â†’ **21**, docs 22 â†’ **30**, routes added as **125**; Â§2 "72 routes" â†’ **125**; Â§6 "7 migrations / version 7" â†’ **21 / v21** with the old table explained as the 2026-10-24 snapshot |
| `docs/GAP_ANALYSIS.md` | a prominent **"read this first"** banner stating Â§1â€“12 are a **historical baseline**, naming the three current authorities, and explaining *why they are kept* (they are the audit evidence); Â§12 tally re-baselined and pointed at the register |
| `docs/SYSTEM_MAP.md` | v1.0 â†’ **v2.0**; 8 modules re-derived; "7 of 11 stores" â†’ **17/17**; schema 7 â†’ **21**; tests 271 â†’ **518**; the S8 caveats (no VM run, `-race` BLOCKED) stated inline |

**A mistake made and caught inside this pass:** the first register edit put the
new evidence in Â§2 and left D9â€“D16 *after* it, so Â§1 ended at D8. Re-read, found,
restructured. It is recorded rather than silently fixed.

**Gates â€” actually run:**

| Gate | Verdict | Output |
|---|---|---|
| `npm run docs:verify` | **PASS** | 21 migrations Â· 125 routes Â· 518 test functions in 13 packages |
| `npm run audit` | **PASS** | no unwired/demo claims |
| `npm run lint` | **PASS** | 0 warnings, 0 errors, 175 files, 116 rules |
| `go build ./...` | **PASS** | exit 0 |
| `go vet ./...` | **PASS** | no output, exit 0 |

**Register state after this pass:**

| Status | Items |
|---|---|
| âœ… **CLOSED** | G0, G0b, G0c, D1, D2, D3, D4, D5, D6, D7, D8, D9, D15, D16 |
| ðŸŸ¡ **OPEN** | D10 (no frontend unit runner), D11 (CI never executed here) |
| â›” **BLOCKED** | D12 (live panel writes â€” D-018), D13 (live Google tenant), D14 (`go test -race` â€” no C compiler) |

**What this pass did NOT do:** it made no feature work. The clean-VM install,
HTTPS issuance and backup/restore rehearsal remain **NOT PERFORMED / BLOCKED**;
`go test -race` remains **BLOCKED**. Closing a register row means *the claim is
now accurate*, never *the feature is now proven*.

**Not touched:** `backend/`, `frontend/src/`, `var/`, `.veylix-secrets/`,
`MASTER_PRODUCT_BIBLE.md`, `.vscode/`, MCP config. **No Git operation** â€” there is
no repository here.

**Recorded:** `docs/IMPROVEMENT_LEDGER.md` pass 8 (**I-07**).


---

## 2026-11-07 - release-readiness Stage 5b: isolated rehearsal, two stale artifacts found

**Scope:** `scripts/stage5b-rehearsal.ps1` (new) plus the rebuilt `bin/veylixd.exe`
and `dist/`. **No application source changed.**

**Result: `PASS=12  FAIL=0  BLOCKED=1  ESTIMATED=1` of 14 rows, exit 0.** Every
row came from talking to the **real packaged binary** in a throwaway `$env:TEMP`
tree on port 18080 with in-memory generated keys.

| # | Check | Verdict |
|---|---|---|
| 1 | Fresh install into an empty data directory | PASS |
| 2 | DB init + migration count | PASS (21/21, after the fix below) |
| 3 | First Super Admin, no hard-coded password | PASS |
| 4 | Empty initial data | PASS |
| 5 / 5b | Secret generation / secrets never logged | PASS / PASS |
| 6 | Configuration fail-closed | PASS |
| 7 | Panel URL SSRF refusal | PASS â€” **all 7** targets â†’ 422 |
| 8 | HTTPS setup | **BLOCKED** |
| 9 | Migrations idempotent on a second start | PASS |
| 10 | Backup and restore (throwaway Ã—2) | PASS â€” restored copy **served** |
| 11 | Restart and recovery | PASS |
| 12 | Resource usage vs 1 vCPU / 500 MB | **ESTIMATED** |
| 13 | Deployment prerequisites | PASS â€” `embedded:85_files` |

**Two real findings, both fixed (I-08, I-09):**

| Id | Finding |
|---|---|
| **I-08** | The packaged binary was **older than the newest migration** (built 02:04, `0021_â€¦` at 03:38), so it applied **20 of 21**. Migrations are embedded at compile time, so a stale binary silently cannot contain a new one. Rebuilt â†’ 21/21. The script now reports `STALE BINARY: built <t>, newest migration <t>` so this is never mistaken for a schema bug. |
| **I-09** | The embedded UI was **stale**: `dist/` held **7** files, so `/api/ready` said `embedded:7_files`. A check of the form `ui != not_embedded` would have **passed** and hidden it. Rebuilt via `.\dev.ps1 -Package` â†’ `embedded:85_files`. Check 13's evidence now carries the file **count**, not the bare word. |

**Data safety, verified after the run:** 0 throwaway directories remained; nothing
under `./var/` or `./.veylix-secrets/` was modified. The delete is guarded by
`$Root -like "$env:TEMP*"`.

**Gates re-run:** `go build` 0 Â· `go vet` 0 Â· `gofmt` clean Â· `docs:verify` OK
(21 migrations Â· 125 routes Â· 518 test functions) Â· `audit` OK Â· `lint` 0/0 Â·
`dev.ps1 -Package` PACKAGED OK.

**Not claimed:** HTTPS is `BLOCKED` (no domain, no 80/443); a clean **Linux** VM is
`BLOCKED` (this is Windows); the 1 vCPU / 500 MB benchmark is `ESTIMATED` (Windows
working set is not a Linux VM); `go test -race` is `BLOCKED` (no C compiler).

**Left open deliberately:** register row **D10** (no frontend unit runner). The
question is whether a new dependency belongs in a 1 vCPU / 500 MB product that
already carries 22 `verify-*.mjs` behaviour tests. That is an owner decision, so no
dependency was added and the row stays `OPEN`.

**Recorded:** `docs/QA_REPORT.md` Â§3.2 Â·
`records/2026-11-07-stage5b-isolated-rehearsal.md` Â·
`docs/IMPROVEMENT_LEDGER.md` pass 9 (**I-08, I-09**) Â· `docs/INSTALL.md` Â§F.

## 2026-11-07 â€” Version management + operator-editable Google settings (D-080, D-081)

Owner request, modelled on 3X-UI (`x-ui -v`, its update menu, a settings screen):
show the running version, make updates discoverable, allow a controlled
downgrade, and let the Google OAuth client be edited after login instead of only
over SSH.

**Version management (D-081).** `/api/ready` now reports `version`; added
`GET /api/system/version`, `/releases`, `/update-check`, a new
`internal/versioning` service (numeric compare so `v1.10.0 > v1.9.0`, 1h cache,
an unreachable feed answers `error` not "current"), `vpn-platformctl versions`,
and `install.sh --list-versions`. A downgrade is now possible **safely**:
`update --version <older>` requires `--allow-downgrade` **and**
`--restore-backup <dir>`; the binary swaps, then the matching backup is restored
before the older binary starts, and the upgrade-only schema check is skipped.

**Operator-editable settings (D-080).** Migration `0022_app_settings.sql`, with
SQL owned by `internal/store/app_settings.go` and logic in `internal/settings`.
The Google secret is sealed AES-256-GCM (AAD-bound to its key), merged DB-first
over the environment, audited as `settings.update`, and applied live via
`OnGoogleChange` (no restart, no root in the web process). `GET/PUT
/api/super/settings/google` are Super Admin only and the secret is write-only.
New `SuperSettingsPage.tsx` at `/settings` shows the version, an update notice
with a copyable `sudo vpn-platformctl update`, and the Google client form.

**Gates run (output seen):** `go build` exit 0 Â· `go vet` exit 0 Â· `gofmt` clean Â·
`go test ./...` **15/15 packages ok** Â· `npm run lint` 0 errors Â· `npm run build`
exit 0 Â· `npm run audit` OK Â· `npm run docs:verify` OK (22 migrations Â· 133 routes
Â· 560 tests / 15 packages) Â· `install.selftest.sh` exit 0 (new T8) Â· `bash -n
install.sh` exit 0.

**Caught and fixed in passing:** `docs:verify` flagged README drift (it said 21
migrations / 125 routes / 518 tests in 13 packages; the tree had 22 / 133 / 560 in
15). README was corrected to the tree, not hand-counted (I-12).

**NOT PERFORMED, stated plainly:** a live Google OAuth round-trip against a real
tenant; a real downgrade over live data; HTTPS; a clean Linux VM; the 1 vCPU /
500 MB benchmark. `go test -race` stays BLOCKED (no C compiler).

**Records:** D-080, D-081 (DECISIONS) Â· I-10..I-12 (IMPROVEMENT_LEDGER) Â·
QA_REPORT Â§3.3 Â· records/2026-11-07-settings-and-version-management.md Â·
API_CONTRACT.md (5 new routes + `/api/ready` version).
### Follow-up â€” I-13: fixed `GET /api/system/version`

An audit of this session found the version endpoint returned `schema_version: 0`
and `ui: ""` (the `cmd/veylixd` adapter fills neither, and the handler wrote it
unchanged), so the new Settings page showed "Schema v0" and a blank interface.
Fixed with `enrichInfo` in `internal/httpapi/system_routes.go` (UI from
`spaStatusText`, schema from `Deps.Health` under a 3s bound), used by both the
wired and fallback paths, and covered by two regression tests
(`TestSystemVersionFillsSchemaAndUI`, `TestSystemVersionWithoutHealthReader`).

Also corrected two documentation falsehoods found in the same audit: README said
the HWID UI has "no screen mounts yet" (it does â€” `VPNDetailPage.tsx:526` mounts
`DeviceList`, D8 closed); and `cmd/vpn-platformctl/main.go` claimed it "imports
nothing from internal/" (it imports the stdlib-only `internal/versioning`).

Re-ran the gates after the fix: `gofmt -l .` clean Â· `go build` 0 Â· `go vet` 0 Â·
`go test ./...` **15/15 packages ok** Â· `npm run docs:verify` OK
(`22 migrations Â· 133 routes Â· 562 tests / 15 packages`). The two new tests moved
the count 560 â†’ 562, which docs:verify caught and README was corrected to.

## 2026-11-07 (later) â€” The Google redirect URL cannot be mistyped any more (D-082 Â· I-14)

`GET`/`PUT /api/super/settings/google` now return `expected_redirect_url`, derived
from the request's own origin (`schemeHost(r) + settings.GoogleCallbackPath`) â€”
the same mechanism the CSRF guard trusts, so it is the URL the running server
actually answers at. The Settings page shows it with **Copy** and **Use this URL**
(which fills the Redirect URL field), so the string registered in Google Cloud
Console cannot disagree with the server. `settings.validateRedirect` now refuses
any redirect whose path does not end with `/api/auth/google/callback` (trailing
slash, wrong path, another provider's shape) â†’ `400 invalid_setting`, so a save
that could only ever fail with `redirect_uri_mismatch` is rejected up front. The
path is one constant, imported rather than copied.

**Gates run (output seen):** `gofmt -l .` clean Â· `go build` 0 Â· `go vet` 0 Â·
`go test ./...` **15/15 packages ok** Â· `npm run lint` 0 errors (1 pre-existing
advisory) Â· `npm run build` exit 0 Â· `npm run audit` OK Â· `npm run audit:selftest`
OK Â· `npm run docs:verify` OK (`22 migrations Â· 133 routes Â· 564 test functions /
15 packages`) after README was corrected 562 â†’ 564.

**NOT PERFORMED, stated plainly:** a live Google OAuth round-trip against a real
tenant; a browser gate for the Settings callout (no committed `verify-*.mjs`
covers `/settings`). `go test -race` stays BLOCKED (no C compiler).

**Records:** D-082 (DECISIONS) Â· I-14 (IMPROVEMENT_LEDGER) Â· QA_REPORT Â§3.4 Â·
API_CONTRACT.md (GET/PUT `/api/super/settings/google`).



## 2026-11-07 - Session: two owner-reported UI defects fixed + regression tests (Pass 12 / I-15, I-16)

Owner-reported defects were triaged against the source and the live app.

**Fixed (source + live-verified):**

1. **Theme Studio expand/Full-view did nothing (I-15).** The expand `button` was nested inside the Close `button` in `ThemeStudioPanel.tsx`, so React event bubbling closed the studio. Reordered to title, expand, close. New `scripts/verify-theme-studio.mjs` proves it (7/7; the nested case fails).
2. **Custom package creation always failed 422 (I-16).** The UI sent `kind: CUSTOM_PREMIUM`, which `POST /api/plans` rejects (only FREE/PREMIUM plus `is_custom`). `api.ts` `createPlan` now maps it to `kind=PREMIUM` plus `is_custom`. New `scripts/verify-package-create.mjs` runs the real `api.ts` and asserts the wire body, plus the live 422 on the raw value (5/5).

**Investigated, not a defect:** the dark/light toggle already exists (`Topbar.tsx`, Sun/Moon, `aria-pressed`) and its committed test passes 9/9. The QR/link was **not** missing: on a real VPN the operator detail page renders the QR svg and the 288-byte `vless://` link (11/11). `/api/me` returning 401 while signed out is correct.

**Gates (all run):** go build 0 - go vet 0 - `go test ./... -count=1` 15/15 ok - lint 0 errors (1 pre-existing advisory) - build 0 - audit OK - audit:selftest OK - qr:selftest OK (10) - docs:verify OK (22/133/564/15) - verify:theme-studio 7/7 - verify:package-create 5/5 - verify:theme-toggle 9/9 - verify-vpn-detail (operator) 11/11.

**NOT PERFORMED:** client-route `/vpn/:id` QR (no client-owned VPN in the seed) - live fail-before replay - `go test -race` BLOCKED (no C compiler).

**Records:** I-15, I-16 (IMPROVEMENT_LEDGER) - QA_REPORT - this file.
## Pass 13 â€” 2026-11-07 â€” Live audit: 28/28 routes clean, two false alarms explained, one P0 data incident

**What drove this pass:** finish the audit the owner asked for (what else in the app is
still short) instead of stopping at the two defects already fixed.

**Result of the walk:** `audit-ui.mjs` over **28 routes x 3 roles** â†’ **28 landed as
expected, 0 problem(s), 0 console errors**, with a real heading on every screen. Nothing
in the app is a dead end.

**The two red gates were the harness, not the product.** `verify-bulk` and `verify-retry`
had been failing (`not-enough-rows`, `intercepted: 0`, `retry: false`). Both pass on a
clean port with a unique profile. Two causes, both in the tooling:
`profileDir(name)` returns a **fixed** path, so a back-to-back run spawns Chrome into a
profile the previous run still locks â€” Chrome exits and the port poll attaches to the
**foreign** browser still shutting down, verifying a page it never loaded; and every
script trusted a fixed `sleep(2200)`, which a cold profile (no HTTP cache) cannot meet.

**P0 â€” a verification script wrote to live data.** `verify-bulk.mjs` ticks the first two
real `/clients` rows and presses *Block them*; `suspendedOnServer: 2` was its PASS
condition, so passing **required** suspending two real customers. Rows **23** and **24**
went `ACTIVE â†’ SUSPENDED` and their sessions were revoked. Both were restored to
`ACTIVE` through the audited `PATCH` path (audit entries 2301/2302) and the list re-read
until it matched the pre-incident state exactly. Residual, stated plainly: those two
accounts must **sign in again**; no VPN, payment or audit row was touched. Note the
`SameOrigin` middleware refused the repair PATCH with `403 csrf_blocked` until an
explicit matching `Origin` was sent â€” the CSRF guard is working. Full record:
`VPN_FIX_LEDGER.md`.

**Fixed:**
- `verify-bulk.mjs` no longer writes. CDP `Fetch` holds every `PATCH` on
  `*/api/super/clients/*` and answers it locally; the gate now asserts one PATCH per
  selected client, distinct ids and the requested status. Exit 0 with
  `liveWrite: intercepted â€” no customer was modified`.
- `chrome-profile.mjs` gained `profileDirUnique`, `assertPortFree` (exits **2** â€” an
  environment problem is never reported as a product failure) and `waitForExit`;
  `verify-bulk`, `verify-retry` and `audit-ui` adopt all three, and their fixed sleeps
  became bounded `waitFor(predicate)` polls. Failures now self-describe.
- `EmptyState` renders its title as `<h2>` (was a `<div>`), so empty and not-found
  screens finally have a heading â€” `/clients/3` now reports **"Client not found"**.
- `audit-ui.mjs` probed `/admins` (a deliberate redirect to `/staff`), listed `/staff`
  twice, and scored target size against the WCAG **AAA** 44 px bar on a desktop
  `pointer: fine` display. It now probes `/staff`, measures **AA (24 px)** as the bar and
  reports AAA separately, and waits for the page to settle instead of sleeping 1800 ms â€”
  which is what had been reporting `(none)` for `/dashboard`, `/offers`, `/vpns`.
- `frontend/src/pages/PlaceholderPage.tsx` deleted: imported nowhere, while `SYSTEM_MAP`
  Â§8 and `UI_INVENTORY` Â§7 claimed it shipped. Both rows superseded.

**Not a defect (checked, not assumed):** the remaining WCAG AA shortfall (sortable
column headers ~18 px tall, chat search box ~20 px, row checkboxes 15 px) is **already
decided by D-058**, which scopes 44 px enlargement to `pointer: coarse` and leaves
desktop density alone. This pass independently reproduced D-058's own numbers
(`Offer â†•` 37Ã—18, headers 18â€“28 px), so the decision is still accurate; changing it needs
a new decision, not a patch. Auth-page inline links fall under WCAG 2.5.8's inline
exception.

**Gates actually run:** `go build ./...` 0 Â· `go vet ./...` 0 Â·
`go test ./... -count=1` **all packages ok** Â· `npm run lint` **0 errors** (1 pre-existing
advisory) Â· `npm run build` exit 0 Â· `npm run audit` OK Â· `npm run audit:selftest` OK
(8 positive + 6 negative) Â· `npm run docs:verify` OK (22 migrations Â· 133 routes Â· 564
test functions in 15 packages) Â· `verify-bulk.mjs` **exit 0** Â· `verify-retry.mjs`
**exit 0** (intercepted 3, error panel + *Try again*, recovers to 6 rows) Â·
`verify-clients.mjs` **exit 0** Â· `audit-ui.mjs` **28/28, 0 problems, 0 console errors**.

**Not proved, not claimed:** `go test -race` **BLOCKED** (no C compiler) Â· client-route
`/vpn/:id` QR **NOT PERFORMED** (no client-owned VPN in the seed) Â· only 3 of ~30
`verify-*.mjs` now use the new launch guards â€” the rest still carry the same
fixed-profile hazard Â· no clean-VM install, HTTPS or live Google OAuth in this pass.

---

## 2026-11-07 â€” Pass 14 â€” Frontend redesign, stages 2 + 3 (D-084)

**Trigger.** Owner requested a complete frontend UI/UX redesign (premium VPN
management platform). The plan-mode audit-and-propose gate was completed and the
owner approved act mode with "UI first".

**Audit findings that shaped the work.** The existing frontend is NOT a scaffold:
`components/ui/index.ts` already exports 26 primitives, `Table` has sorting /
selection / saved-views / pagination, `theme/` is a real 6-preset system, and
`StatusBadge` already maps every platform status to a tone. The audit also found
`--elev-1..3`, `--space-*`, `--z-*` and the entrance-motion tokens **already exist
per preset**. So the plan was deliberately reduced from "rebuild the design
system" to "add only what is genuinely missing, then recompose".

The four real defects:

1. **Navigation** â€” one flat `NAV` array (22 entries, 2 groups) served three
   different products. Super Admin got 12 items with Settings beside daily
   Payments; two items were both called "Clients"; the **client** sidebar named no
   server, no connection and no usage; `/vpn/:id` had no nav entry at all.
2. **No context** â€” zero breadcrumb code in the entire frontend; the topbar had
   no page title and no role indicator.
3. **Inverted effort** â€” `AdminOverviewPage` was 1 card + 4 metrics for a whole
   reseller business, while a DEV-only `SamplePage` had 13 cards and 7 charts.
4. **Client surface** â€” `client.css` was 152 lines total, vs 1238 for one chat page.

**Delivered this pass (stages 2 and 3 only).**

- `navModel.ts` (new): three role-scoped nav trees via `navigationFor(role)` â€”
  Super Admin 7 groups, Admin 4 (with `/admin-clients` renamed "My clients"),
  Client 3 with "My VPNs" first. **No route path changed** (30+ verify scripts and
  the server-side guards depend on them). Topbar + Breadcrumbs read the same module.
- `Breadcrumbs.tsx` (new): route-derived trail from a `TRAILS` table, silent at
  depth 1, `aria-current="page"` on the leaf, first crumb from `navigationFor()`.
- Sidebar: collapsible groups (>4 items, persisted, force-opened when they hold
  the active route), `onNavigate` so the mobile drawer closes on navigation.
- Topbar: breadcrumb context slot + role badge (Super Admin / Reseller / Client).
- `tokens.css`: **additive block only** â€” `--panel-rail/header/body`,
  `--panel-divider`, `--state-online/degraded/offline/pending` + washes,
  `--vpn-accent`, `--ring-focus`. Every value is a `color-mix()` of an existing
  token, so all six presets inherit them for free.

**`verify-nav.mjs` was strengthened, not just updated.** Reachability could never
catch this defect, because the failure was never a missing link. It now also
asserts the NEGATIVE: each role must not be offered another role's destinations.
Result **58 passed, 0 failed** (23 positive + 35 negative).

**Gates (all run):** go build 0 Â· go vet 0 Â· `go test ./... -count=1` 15/15 ok Â·
lint 0 errors (2 pre-existing `SuperSettingsPage` advisories) Â· build exit 0 Â·
audit OK Â· audit:selftest OK Â· docs:verify OK (22 / 133 / 566 / 15) Â·
verify:nav 58/58 Â· verify:subthemes 60/60 Â· verify:theme-toggle 9/9 Â·
verify:studio 7/7 (2nd run) Â· verify:ui OK.

**Failures investigated, not hidden.**

- `verify:studio` failed **once** on `expandTogglesToFull`, then passed 7/7. A
  Playwright probe of the same click returned compact â†’ full with the studio
  still open, so the toggle works; the script's fixed `sleep(600)` races the CSS
  transition. Recorded as a **FLAKY GATE** â€” not a pass, not a defect.
- `verify:vpn-actions` fails on **stale data**, pre-existing: it defaults to
  `VPN_ID = 36` but the live DB holds `[38, 39, 40]` (queried read-only via a
  throwaway Go program, since deleted). With id 38 the 404s vanish. It also opens
  the **client-only** `/vpn/:id` as a Super Admin, which the router correctly
  redirects.
- `verify:packages` fails `rawUiKindIsRefused` â€” a **backend** 422 assertion,
  untouched by a frontend shell change.

**Browser evidence (Playwright MCP â€” exploratory only, not a gate per Rule 06).**
Super Admin sidebar renders 7 labelled groups with live count chips (Offers 4,
Servers 1, Payments 1) and a "Super Admin" badge; Client renders 3 groups and a
"Client" badge; `/servers/1` shows `Overview > Servers > Server`; `/dashboard`
correctly shows no trail. Screenshots in `records/ui-redesign/`.

**Not proved, not claimed.** `go test -race` **BLOCKED** (no C compiler).
1 vCPU / 500 MB **ESTIMATED** â€” only bundle sizes measured (index 315.0 â†’ 325.9 KB,
ui 126.5 â†’ 129.6 KB, threeScene unchanged and pre-existing). The VPN hero card, the
three role overviews, the VPN card system, tables, forms and the responsive/preset
sweep are **later stages (4â€“8)** and were not touched.

**Next.** Stage 4 â€” the three role overviews.


---

## 2026-11-07 - Backend audit pass: six defects found and fixed

### What was audited

Every one of the ten documented processes (P1 Identity .. P10 Connection
delivery) was checked against the source and the live system, not against the
docs. `docs/PROCESS_MAP.md` contradicted itself: its index said P6/P7/P8 worked
while Â§Â§7-9 said ðŸ”´ BROKEN with "zero Go references". Direct grep settled it -
`payment_records` 35 refs, `chat_messages` 14, `notifications` 57 - so the
sections were stale and have been **corrected to âœ… WORKING**.

The architecture held up well under inspection: no `SELECT *`, no TODO/FIXME
markers, thorough index coverage, bounded sync with per-server deadlines, panic
recovery, fail-closed RBAC, sane config timeouts, and a payment path whose
"confirm is the release" rule is enforced server-side. The six defects below are
implementation details, not design failures.

### Fixed

| ID | Defect | Fix |
|---|---|---|
| I-27 | `Reconcile` had **0 production callers** (3 test callers). Unknown-outcome panel writes sat in `RETRY` forever. | 2-minute worker goroutine in `main.go`, runs once at startup, per-tick panic recovery. |
| I-28 | No attempt cap: `backoff()` saturates at 640 s, so a dead op retried ~135x/day forever. | `MaxOutboxAttempts = 8` -> `FAILED`, terminal, new `ReconcileExhausted` outcome. VPN is **not** marked REVOKED (D-024). |
| I-29 | `GET /api/super/vpns` re-read the whole panel per request. **1,044 ms median, 44.8 s worst, 1,947 s total** over 1,969 requests. | `CachedPanelInspector`: 5 s per-server TTL + in-flight collapse, errors never cached as success. |
| I-30 | `authorise` passed `context.Background()` into an ownership query. | Thread the request `ctx` through `authorise`. |
| I-31 | Retry loop reused one consumed `*bytes.Reader` -> retry #2 sent an empty body. | Keep `[]byte`, fresh reader per attempt, set `ContentLength`. |
| I-32 | Both VPN browser gates reported false negatives (client persona with 0 owned VPNs; hardcoded id 36 vs live 38/39/40). | Resolve route by role and target by catalogue; refuse rather than measure an inaccessible page. |

### Measured, not estimated

`GET /api/super/vpns`, live, 12 sequential requests as super admin **after** the
fix: **480 ms cold, then 3.2-6.3 ms, median 3.9 ms** (was 1,044 ms median).
Payload identical every time (`vpns: 4`).

A sub-defect was caught *because* that number is measured: the first wiring gave
the cache only to `PanelInspector` while `NewPanelVPNLister` kept the raw
service, so the endpoint stayed at 545 ms. One `panelReads` value now serves both
consumers. Recorded because the first measurement looked like a failed fix.

### Gates actually run

`go build ./...` **0** Â· `go vet ./...` **0** Â· `gofmt -l` on changed files
**clean** Â· `go test ./... -count=1` **15/15 packages ok** Â·
`.\dev.ps1 -Preflight` **33/33** Â· `npm run lint` **0 errors** (2 pre-existing) Â·
`npm run build` **exit 0** Â· `npm run audit` **OK** Â· `npm run audit:selftest`
**OK** Â· `npm run docs:verify` **OK** (22 Â· 133 Â· 576 Â· 15) Â· `npm run verify:nav`
**58/58** Â· `npm run verify:ui` **OK, 0 console errors** Â·
`node scripts/verify-vpn-detail.mjs` **14/14**.

10 new tests. Each was shown **red before green**: disabling the cap gives
`outcomes = map[RETRY:1], want 1 EXHAUSTED`; restoring the shared reader gives
`attempt 2 sent an EMPTY body`.

### Honest limitations

- `go test -race` **BLOCKED** (no C compiler).
- The cache is unit- and concurrency-tested, **not load-tested**.
- `dev.ps1 -Restart` **truncated `var/logs/backend.log`**, destroying the
  16,774-request dataset behind the pre-fix numbers. Those figures were recorded
  before the restart and stand, but cannot be re-derived from disk.
- `internal/releases` has **no tests** while owning the purge path that deletes
  VPN rows. Highest-value remaining gap.
- Frontend stages 4-8 **not started**.

**Next.** `internal/releases` tests (the purge path deletes rows), then frontend
stage 4 (the three role overviews).

## 2026-11-07 â€” Pass 15 â€” `internal/releases` test suite Â· defect I-33 found

**Trigger.** `internal/releases` was the last backend package with **zero tests**
while owning `RemoveReleasedVPN` â€” the only hard `DELETE FROM vpn_instances` in
the whole product. Every other destructive path (quota, payment confirmation,
revocation) already had coverage. Owner approved act mode and the plan (Option A).

**Scope.** One new file, `backend/internal/releases/service_test.go`. **No
production code was touched** â€” so no behaviour could regress, and the suite
documents the product as it actually is rather than as it was hoped to be.

**The suite (33 test functions).** Harness mirrors `payments/service_test.go`:
`store.Open(ctx, filepath.Join(t.TempDir(), â€¦))` + `MigrateFast`, seeded server/
inbound/offer/users, and a clock the test owns via `Service.SetClock`. **No test
sleeps**; the 3-day boundary is crossed instantly.

Coverage by matrix row: **normal** (release Â· restore Â· purge) Â· **unauthorised**
(`ReleaseWithoutIdentityIsRefused`) Â· **wrong owner** (three tests, including the
deliberate `ErrNotFound`-not-`ErrForbidden` so ids stay unprobeable) Â·
**duplicate/retry** (`ReleaseTwiceIsRefused` proves a refused release does **not**
restart the clock â€” the exact damage the D-027 comment warns about;
`RestoreIsNotRepeatable`; `PurgeIsIdempotent` proves a retried tick writes no
second audit row) Â· **empty** (`ListEmptyForClientWithNoReleases`, which also
asserts the slice is **non-nil** so it marshals `[]` and not `null`).

Two things the suite does beyond the plan:

1. **The boundary is pinned on both sides, one second apart.**
   `RestoreDeadline-1` â†’ restores Â· `RestoreDeadline` â†’ restores Â·
   `RestoreDeadline+1` â†’ `ErrState` and the row is left untouched. The purge is
   held to the same line. That is what proves `DueRemovals`'s `restore_deadline <
   now` and `RestoreRelease`'s `now > deadline` cannot drift apart and strand a
   release as simultaneously "not yet due" and "not restorable" â€” an orphan
   nobody can act on.
2. **D-027.3 is now an executable guarantee.** `TestPackageNeverImportsThePanel`
   scans the package's own non-test sources for `veylix/backend/internal/panel`,
   so a future "helpful cleanup" that deletes the 3X-UI client cannot be written
   without failing this test. `TestPurgeWorksWithNoPanelConfigured` proves it
   behaviourally: the full releaseâ†’purge cycle completes with the only
   integration set to `CONNECTION_UNAVAILABLE`.

**Defect I-33 found â€” and it is a real one.** `TestPurgeRemovesExpiredRelease`
failed on the first run with `ReleaseByID: store: release not found` *after a
successful purge*. Reading the schema back:

- `vpn_releases` was created in migration 0006 as
  `vpn_instance_id INTEGER NOT NULL REFERENCES vpn_instances (id) ON DELETE CASCADE`,
- `store.pragmaQuery()` applies `_pragma=foreign_keys(ON)` to **every**
  connection â€” so the cascade is live in production, not just in tests,
- `RemoveReleasedVPN` runs, in one transaction:
  `UPDATE vpn_releases SET removed_at = ?` â€¦ then
  `DELETE FROM vpn_instances WHERE id = ?`.

The `DELETE` cascades away the row the `UPDATE` just stamped. **The tombstone is
written and then destroyed by the next statement.** Consequence: after any purge
`vpn_releases` is empty, so `ReleasesForClient` returns nothing, the operator
timeline is empty, and the stored `panel_client_kept` proof that removal was
*deliberate and local* is gone. The `audit_logs` row survives â€” the `PurgedVPN`
snapshot still names panel email, owner, seller and offer â€” which is why this is
**P2, not P1**.

**I-33 is recorded, not patched.** Changing the FK on a destructive-path table is
a migration plus a `system-design-audit` decision, not a side effect of writing
tests. `TestPurgeRetainsTheReleaseTrail` asserts the **correct** behaviour and is
`t.Skip`-ed with `I-33` in the reason string, so the intent cannot evaporate and
the fix has a named target. `TestPurgeCascadesTheReleaseRow` pins today's
mechanism and will fail loudly the moment the cascade is removed â€” the signal
that the fix landed. Candidate fix: rebuild `vpn_releases` with
`ON DELETE SET NULL`, dropping `NOT NULL` from `vpn_instance_id`, since nothing
needs the pointer after the snapshot has been taken.

**Gates (all run):** `go build ./...` 0 Â· `go vet ./...` 0 Â· `gofmt -l` clean Â·
`go test ./internal/releases/ -count=1` **ok (32 PASS + 1 SKIP = I-33)** Â·
`go test ./... -count=1` **15/15 packages ok** Â· `.\dev.ps1 -Preflight`
**33/33** Â· `npm run lint` 0 errors (2 pre-existing advisories) Â·
`npm run build` exit 0 Â· `npm run audit` OK Â· `npm run docs:verify` **OK**
(22 Â· 133 Â· **609** Â· 15, after updating README 576 â†’ 609).

**Not proved, not claimed.** `go test -race` **BLOCKED** (no C compiler). The
suite is **unit-level against an isolated DB** â€” it does not exercise the real
1 vCPU host, and no load test was run. Frontend stages 4-8 remain **not
started**.

**Next.** Frontend **stage 4 â€” the three role overviews** (client VPN hero card Â·
Admin business overview Â· Super Admin attention queue). I-33 is the natural
follow-up backend item and needs an owner decision on the migration, because it
changes the schema of the table that records every removal.



---

## Pass 16 â€” 2026-11-07 â€” I-33 FIXED: the release tombstone now outlives its VPN

**Scope stated before editing:** fix defect I-33 only. New migration
`0023_release_tombstone.sql`, edits to `store/releases.go`, the release tests, and
the docs that record it. No frontend change. No other cascade touched.

**Stage 0 (read-only audit, done before writing anything).** Every FK that
references `vpn_instances` was read rather than assumed:

| Table | FK action | Meaning |
|---|---|---|
| `vpn_assignments` | `ON DELETE RESTRICT` | the explicit delete in the purge is *required*, not a leak â€” R2 closed |
| `payment_records`, `panel_assignments`, `free_claims`, `vpn_offers.consumed_vpn_id` | `ON DELETE SET NULL` | already correct |
| **`vpn_releases`** | `ON DELETE CASCADE` | **the defect â€” fixed here** |
| `vpn_transfers` (0020:63) | `ON DELETE CASCADE` | same class â€” recorded as **I-34**, not fixed |
| `usage_snapshots` (0003:7) | `ON DELETE CASCADE` | same class â€” recorded as **I-35**, not fixed |

**What changed.**

1. `0023_release_tombstone.sql` â€” rebuilds `vpn_releases` (create/copy/drop/rename,
   the 0018 pattern, no `BEGIN`, no `PRAGMA foreign_keys`): `vpn_instance_id` loses
   `NOT NULL` and becomes `ON DELETE SET NULL`; `panel_email` and `server_id` are
   added so the row still identifies the panel client; both indexes recreated.
   **The migration deletes no row.**
2. `store/releases.go` â€” `CreateReleaseAt` writes `panel_email`/`server_id` at
   creation; `RemoveReleasedVPN` stamps them in the `UPDATE` it already ran;
   `scanRelease` uses `sql.NullInt64` for the pointer (`0` = purged); the purge
   lookup refuses an unmoved release with no pointer instead of guessing;
   `ReleaseRow` exposes both fields on the wire.
3. Tests â€” `TestPurgeRetainsTheReleaseTrail` **un-skipped and green**;
   `TestPurgeCascadesTheReleaseRow` â†’ `TestPurgeNoLongerCascadesTheReleaseRow`
   (0 rows â†’ 1 row); three added (`...RemembersItsPanelIdentity`,
   `...SurvivesTheClientTimeline`, `TestReleaseTombstoneIsNotPending`);
   `store/releases_purge_test.go` now expects the second purge to be `nil, nil`.

**The red run earned its keep.** Writing the fix produced two failures that the
plan had under-specified, and both were real rather than test noise:

- `scanRelease` scanned `vpn_instance_id` into `int64` â†’ `converting NULL to
  int64 is unsupported`. The first tombstone was unreadable.
- `panel_email` was empty **before** any purge, because `CreateReleaseAt` never
  wrote it. Stamping identity only at purge would have left every *live* release
  unidentifiable â€” the fix would have looked complete while the client's current
  history stayed blank.

**Gates (all run, real output seen):** `go build ./...` **0** Â· `go vet ./...`
**0** Â· `gofmt -l internal/releases internal/store` **clean** Â·
`go test ./... -count=1` **15/15 packages ok** Â· `.\dev.ps1 -Preflight`
**33/33 checks passed** Â· `npm run lint` **0 errors** (2 pre-existing advisories) Â·
`npm run build` **exit 0** Â· `npm run audit` **OK** Â· `npm run audit:selftest`
**8 positive + 6 negative** Â· `npm run docs:verify` **OK** (23 Â· 133 Â· **612** Â· 15,
after README 22â†’23 migrations and 609â†’612 tests).

`docs:verify` first **failed** exactly as predicted (`README says 22, tree has
23` / `README says 609, tree has 612`), which is the gate doing its job.

**Not proved, not claimed.** `go test -race` **BLOCKED** (no C compiler). The
migration has been exercised **only against isolated `t.TempDir()` databases** â€”
it has **not** been applied to `./var/`, and that application is unobserved by any
gate. No load test; 1 vCPU / 500 MB remains ESTIMATED. Frontend stages 4-8 remain
**not started** and were not touched.

**Next.** Frontend **stage 4 â€” the three role overviews** (client VPN hero card Â·
Admin business overview Â· Super Admin attention queue). I-33 is now closed; I-34
(`vpn_transfers`) and I-35 (`usage_snapshots`) are recorded as P3 and need their
own decision if they are ever wanted.
## 2026-11-07 â€” Pass 17 â€” Frontend redesign Stage 4 (client VPN hero card + Admin overview)

**Scope stated before editing:** Stage 4 of the approved frontend redesign â€”
client VPN hero card, Admin business overview polish, (Super Admin attention
queue already shipped in P8, left untouched). Files touched:
- `frontend/src/components/vpn/VpnHeroCard.tsx` (new)
- `frontend/src/pages/ClientDashboardPage.tsx` (import + primaryVpn selection + hero render)
- `frontend/src/pages/AdminOverviewPage.tsx` (quota progress + pending-payments attention)

**What changed:**
- New `VpnHeroCard` component renders the client's primary VPN (premium
  preferred, else first) as a prominent hero: name, kind badge, status, server,
  expiry + days-left, usage bar, status warning, and an "Open details" link.
  All values come from the server-owned `ClientVpn`/usage; no invented data.
- `ClientDashboardPage` now shows the hero above the metric strip when the
  client owns at least one VPN.
- `AdminOverviewPage` gains a "Quota & attention" card with a quota progress
  bar and a pending-payments warning.

**Gates actually run:**
- `npm run lint` â†’ 0 errors (2 pre-existing advisories, unchanged)
- `npm run build` â†’ exit 0 (tsc -b + vite)
- `npm run audit` â†’ OK
- Backend untouched: no go build/test needed.

**Not proved / not claimed:**
- No browser walkthrough of the new hero card in this pass (verify:ui not run
  against the new route render; the build + audit are the evidence here).
- Super Admin attention queue was not reworked â€” it already shipped in P8 and
  remains the attention-queue surface.
- Stages 5â€“8 (VPN card system, forms/states, responsive + preset sweep, full
  QA) remain not started.

**Next.** Stage 5 â€” VPN card system + management pages.

---

## 2026-11-07 â€” Pass 18 â€” UI/UX defect audit board + P0 fixes (U1â€“U6, U8)

**Trigger.** Owner reported the client portal "looks completely wrong" and asked for
a researched defect list before any more redesign. A read-only audit of
`frontend/src/` was run and the result was written down as
**`docs/UI_UX_DEFECT_BOARD.md`** (new) â€” 21 rows, tiered P0/P1/P2/P3, each naming
its file, its evidence and its fix.

**Research basis.** Compared against published VPN-client and dashboard UX
guidance (UXmatters "UX Design in VPN Development"; UXPin "Dashboard Design
Principles"): summary-first with drill-down, one verdict before the numbers, never
expose an internal identifier as a product name, and technical detail last.

**What was actually wrong (P0 rows, all closed this pass):**

| ID | Defect | Fix |
|---|---|---|
| **U1** | `vpnDisplayName` returned the backend's internal carrier string **"Platform assignment"** (`store/assignment.go:332`) as a VPN's product title, so a customer read an implementation name on their own card | `INTERNAL_CARRIER_NAMES` set in `vpnStore.ts`; that name is treated as "no name" â†’ honest kind label |
| **U2** | `/history` rows were titled with **`panelEmail`** (`vyx-23`) instead of the product | new `title` field = `vpnDisplayName(v)`; panel email kept as a muted second line for support |
| **U3** | `/history` rows showed **`server ${v.serverId}`** â€” a database id | `vpnServerLabel(v)` |
| **U4** | `/vpn/:id` printed `Panel identity: â€¦ on server N`, which reads as a customer instruction | relabelled "Connection ID (technical â€” quote it to support)"; server named with `vpnServerLabel` |
| **U5** | No single verdict line â€” "am I OK?" needed four metric cards | `.client-verdict` sentence, `data-testid="client-verdict"`, built only from server-reported `activeCount`/`attention`, coloured with `--success`/`--warning` tokens |
| **U6** | The layout debug helper was installed on every page load and could `console.log` in production | effect returns early unless `import.meta.env.DEV` |
| **U8** | Cards said "Open detail", the hero said "Open details" | one verb: **"Open"** |

**Gates actually run (frontend only â€” no backend file changed):**

- `npm run lint` â†’ **2 warnings, 0 errors** (both pre-existing: `SuperSettingsPage`,
  `Sidebar`)
- `npm run build` â†’ **exit 0**, `built in 1.06s`; `ClientDashboardPage` 13.41 kB,
  `HistoryPage` 5.64 kB
- `npm run audit` â†’ **OK** â€” no unwired/demo claims, no invented money literals
- `npm run audit:selftest` â†’ **OK** â€” 8 positive + 6 negative cases

**Not proved, not claimed.**

- **No browser walkthrough** of `/client`, `/history` or `/vpn/:id` in this pass.
  `npm run verify:ui` was **not** run, so "the pages render correctly" is **not**
  claimed â€” only that they compile, lint and pass the UI-truth gate.
- The verdict sentence is **not unit-tested**; there is no frontend test runner
  (register **D10**, still open by owner decision).
- U7, U9â€“U21 on the board remain **OPEN**/**BLOCKED** and were not touched.

**Next.** P1 rows: U7 (browser-verify `/client` section order), U9 + U10
(`/vpn/:id` verdict band + Connection/Usage/Account grouping).

---

## 2026-11-07 â€” Pass 19 â€” `/vpn/:id` restructure (U9 + U10)

**Scope stated before editing:** two rows on `docs/UI_UX_DEFECT_BOARD.md`.
`frontend/src/pages/VPNDetailPage.tsx` and `frontend/src/pages/client.css` only.
No backend file, no route, no API change.

**U9 â€” the hero now states the verdict, not the plumbing.**
The first paragraph on the page was
*"Usage below is read from the panel by the background sync and keeps a lifetime
total that survives remote counter resets"* â€” an implementation note in the one
place a customer looks first. It is replaced by `.vpn-verdict`
(`data-testid="vpn-verdict"`), which answers the three questions a customer has:

- **active, capped** â†’ `"42.3 GB of data left Â· 12 days left"`
- **active, uncapped** â†’ `"Unlimited data Â· 12 days left"`
- **not active** â†’ a status-specific sentence from the new `NOT_CONNECTABLE`
  map (`SUSPENDED`, `TRAFFIC_DEPLETED`, `EXPIRED`, `SERVER_UNAVAILABLE`,
  `REVOCATION_PENDING`, `REVOKED`, `RELEASED`, `REMOVED_FROM_CATALOG`,
  `PENDING`), falling back to one generic sentence for an unknown status rather
  than inventing a reason.

Supporting changes: new `daysToExpiry()` helper (so a date is not the answer),
`Server {vpn.serverId}` chip replaced with `vpnServerLabel(vpn)`, and the usage
placeholder became a `Skeleton` instead of a "Loading usageâ€¦" string (board **U17**

---

## 2026-11-07 â€” Pass 20 â€” Browser verification found 4 more real defects (U22â€“U26)

**Why this pass exists.** Pass 19 claimed the gates were green but had **not opened
a browser**. Opening one found defects no gate could see: the build, lint and
UI-truth audit all passed while `/client` rendered the same sentence four times
and eight pages printed internal spec citations at the user.

**Method.** Signed in as `client@veylix.test` on the running dev server
(frontend 5173 / backend 8080, both confirmed healthy with `dev.ps1 -Status`),
then read the accessibility snapshot of `/client`, `/history` and `/buy`.
Playwright MCP is **exploratory** per Rule 06 â€” it is how the defects were
found, not the proof they are fixed.

**Defects found and fixed (all verified in the same browser session):**

| ID | Defect | Proof it was real | Fix |
|---|---|---|---|
| **U22** | An account with no VPNs met **four** empty messages: "You don't have a VPN yet" â†’ "No premium VPNs yet" â†’ "You have no free VPNs" â†’ "No free offers are available" | a11y snapshot of `/client` with 0 owned VPNs | Premium/Free lists now render only when they have rows |
| **U23** | Three names for one page: nav **"My VPNs"**, header **"My VPNs"**, section **"Your VPNs"**, cards **"My Premium VPNs"** | same snapshot | one possessive: **"My"** |
| **U24** | `GET /api/me` â†’ **401 Ã—2** on a cold load | console on `/login` â†’ `/client` | âšª **WITHDRAWN** â€” correct auth-probe behaviour, not a UI defect |
| **U25** | Even after U22, the Get started card and a line under it said the same sentence twice | second snapshot after the U22 fix | duplicate line deleted; card is the only statement |
| **U26** | **Internal spec citations in user-facing copy** on 8 screens (`REQUIREMENTS Â§2.5`, `Bible Â§3.3`, `D-082`, â€¦) | grep of `.tsx` string literals; confirmed live on `/buy` | every subtitle rewritten in plain language; citations kept in code comments only |

**Verified live after the fixes (Playwright, exploratory):**

- `/client` structure is now exactly `My VPNs` (h1) â†’ `Get started` (with both
  actions) â†’ `Get a free VPN` â†’ `Purchases`. Screenshot:
  `records/ui-redesign/pass19-client-fixed.png`
- `/history` renders its empty state with a working "Go to my VPNs" action.
- `/buy` renders either the plan grid or the honest "No premium plans are
  published yet" state with two exits.
- A page-level regex over rendered text on `/buy` and `/history` returns
  **zero** matches for `REQUIREMENTS Â§ | Bible Â§ | D-\d{3}`:
  `{ leaks: [], clean: true }`.

**Gates actually run:**

- `npm run lint` â†’ **2 warnings, 0 errors** (both pre-existing)
- `npm run build` â†’ **exit 0**, `built in 1.68s`
- `npm run audit` â†’ **OK**
- `npm run docs:verify` â†’ **OK** (23 migrations Â· 133 routes Â· 615 tests / 15 pkgs)

**Not proved, not claimed.**

- `npm run verify:ui` / `verify:nav` / `verify:vpn` were **not** run. The browser
  evidence above is **exploratory** (Rule 06) and is deliberately **not**
  reported as gate coverage for QA area 7.
- The page sweep checked `/client`, `/history` and `/buy`. `/vpn/:id` needs a
  client-owned VPN and the seed account owns none â€” so the U9/U10 restructure is
  still **unseen in a browser**.
- No unit tests exist for any of this (no frontend runner, register **D10**).

**Next.** Two options, owner picks: (a) commit a `verify-client.mjs` gate so U22/
U23/U25 can never regress silently, or (b) continue to P2 rows U13â€“U18.

applied opportunistically, not claimed as closed).

**U10 â€” the page is now three named sections instead of one column.**
`<h2 class="vpn-section-title">` headings in reading order â€” **Usage**
(`PremiumInsights`) â†’ **Devices** (staff only, wraps `DeviceList`) â†’
**Connection** (link/QR card + Setup guide). Real `<h2>` elements, so the
structure is navigable by assistive tech and not only visually apparent.

**Gates actually run (frontend only):**

- `npm run lint` â†’ **2 warnings, 0 errors** (both pre-existing)
- `npm run build` â†’ **exit 0**, `built in 1.07s`
- `npm run audit` â†’ **OK**
- `npm run audit:selftest` â†’ **OK** (8 positive + 6 negative)
- `npm run docs:verify` â†’ **OK** (23 migrations Â· 133 routes Â· 615 tests / 15 pkgs)

**Not proved, not claimed.**

- **No browser walkthrough.** `npm run verify:ui` / `verify:vpn` were **not** run,
  so "the detail page renders correctly in three sections" is **not** claimed â€”
  only that it compiles, lints and passes the UI-truth gate.
- `daysToExpiry()` and the `NOT_CONNECTABLE` table have **no unit test**; there is
  no frontend test runner (register **D10**).
- U17 is only applied on this page â€” the row stays **OPEN** for the other pages.

**Next.** U7 (browser-verify `/client` section order), then U11 (`/buy` copy) and
U12 (`/history` anchor).



---

## Pass 21 â€” S3: Client UI foundation and navigation (2026-11-08)

**Authorised scope: S3 only.** The Client Side redesign is a staged programme
(S1 audit â†’ S2 plan â†’ S3 foundation â†’ S4â€“S11 sections â†’ S12 QA). This pass
implements **only** the foundation. S4 and later are **NOT started**.

### Pre-implementation check found a hard conflict, and reported it instead of coding

The authorised S3 scope said *"New My VPNs page at `/vpns`"*. `/vpns` is already
the **Super Admin** VPN console (`App.tsx:323`, D-043) and `verify-nav.mjs`
asserts it **forbidden** for a client. Declaring it a second time would reproduce
the defect `App.tsx:329â€“339` documents for `/vpn/:id` â€” first match wins, the
wrong guard refuses, and a screen becomes unreachable for the role that owns it.

Two more conflicts were reported: `verify-nav.mjs` had to be edited to stay in
step with `navModel.ts` (a gate-file change, so it needed explicit authorisation),
and `.clinerules/04` requires `progress.md` / `QA_REPORT.md` to be updated while
the S3 boundary said "no other project files".

**Owner resolved all three:** `/client/vpns` approved; `verify-nav.mjs` edit
approved as an expectation-table synchronisation (not a weakening); the four
documentation files approved. Total authorised allowlist: **13 files**.

### What changed

**9 code files + 4 documentation files.**

| File | Change |
|---|---|
| `frontend/src/App.tsx` | +1 lazy import, +1 client route `/client/vpns`. Super Admin `/vpns` untouched. |
| `frontend/src/components/layout/navModel.ts` | `CLIENT_NAV` rebuilt as a **progressive** tree (7 destinations); every `to` is a declared route. |
| `frontend/src/components/layout/Breadcrumbs.tsx` | one trail: `/vpn/:id` parent â†’ `/client/vpns`. |
| `frontend/src/components/client/ClientPage.tsx` | **new** â€” shared frame + `ClientSection`. |
| `frontend/src/components/client/ClientFilters.tsx` | **new** â€” search/filter bar over the existing `useListQuery`. |
| `frontend/src/components/client/client.css` | **new** â€” tokens only, six explicit breakpoints. |
| `frontend/src/pages/client/MyVpnsPage.tsx` | **new** â€” `/client/vpns`: filters, sort, paging, bounded usage. |
| `frontend/src/pages/ClientDashboardPage.tsx` | narrowed to Dashboard; inventory moved out; dead code and 6 imports removed. |
| `frontend/scripts/verify-nav.mjs` | `+ /client/vpns` expected; `/vpns` still forbidden; **new** per-destination resolution assertions. |
| `docs/QA_REPORT.md`, `docs/UI_UX_DEFECT_BOARD.md`, `docs/cline/progress.md`, `docs/cline/activeContext.md` | evidence. |

### Navigation is progressive, by rule

A destination is added in the **same commit** that lands its route and gate. So
the client sidebar is 7 entries today, not 8:

```
My VPN   â†’ Dashboard /client Â· My VPNs /client/vpns Â· Purchases /history
Get more â†’ Buy premium /buy
Account  â†’ Chat /chat Â· Notifications /notifications Â· Profile /profile
```

Still to arrive, each with its own stage: **Offers & Orders** (S6, `/client/offers`),
**Payments & Billing** (S7, `/client/billing`), **Usage & History** (S8,
`/client/usage`), **VPN Guides** (S9, `/client/guides`). No dead links exist now.


### Everything working was preserved


---

## 2026-11-08 Â· Phase 3 complete â€” Git adopted, `docs/new/` written

**Owner decision:** Option **A** (continuation) + **Git init yes**.

### Git â€” ADR-002, `L-01` can never recur

`git init` had never been run here. That absence is the direct cause of `L-01`: a
ledger file was damaged and no earlier version existed anywhere on disk.

- `git init` â†’ branch renamed to `main`.
- `.gitignore` already excluded `node_modules/`, `frontend/dist/`, `var/`,
  `.veylix-secrets/`, `*.db`, `*.db-wal`, `*.db-shm`, `*.exe`, `records/_*`.
- **Verified before committing:** a dry-run staging listed **717 files**, and a grep
  for `veylix-secrets|\.db$|node_modules|frontend/dist|var/` returned **zero**
  matches.
- Commit `1b09553` â€” *baseline: import existing Veylix tree before the documented
  restart* â€” **717 files, 165,391 insertions**.

**It is an import, not a history.** Nothing before 2026-11-08 is individually
recoverable; that loss is permanent and is recorded, not glossed.

### Documentation â€” `docs/new/` Â· 10 files, clean UTF-8, no BOM, 0 Ã— U+FFFD

| File | Bytes | What it settles |
|---|---|---|
| `MASTER_SPEC.md` | 8,170 | supersedes the Bible; 8 product rules, 3 invariants, the VPN lifecycle, FREE caps, pricing, two login doors |
| `ARCHITECTURE.md` | 9,937 | the **real** import graph (measured), 5 boundaries, and Â§6 â€” where the code breaks them |
| `DATABASE.md` | 10,214 | 23 migrations, FK actions (38/34/14), 23 indexes, the `inbounds.id` vs `remote_id` trap |
| `API_SPEC.md` | 12,924 | 127 routes from compiled registrations, roles, error codes, the `inbound_id` trap |
| `DEVELOPMENT_LEDGER.md` | 9,893 | `DEV-001`â€“`DEV-010`; replaces five overlapping registers |
| `DECISION_LOG.md` | 8,242 | `ADR-001`â€“`ADR-007` |
| `QA_TEST_REPORT.md` | 5,452 | 16 gates with real output, plus an explicit "what this does NOT claim" |
| `MIGRATION_PLAN.md` | 5,446 | archive manifest + a production-migration spec (no schema change needed) |
| `DEVELOPMENT_BASELINE.md` | 6,304 | prerequisites, gates, data-safety rules, Git workflow |
| `EVIDENCE_INDEX.md` | 6,440 | every claim â†’ method â†’ proof, plus a 10-minute re-verification script |

### The finding that mattered most

Measured, not assumed: **112 SQL statements live outside `store/`**, twelve of them
inside `httpapi` â€” the transport layer the rule forbids outright
(`usage_store.go` 7 Â· `vpn_lister.go` 2 Â· `vpn_lister_panel.go` 2 Â· `panel_cache.go`
1).

This is **not** a correctness bug; the code works and 617 tests pass. It is a
maintainability finding, and the honest response is to record it rather than repeat a
rule the code does not obey. Recorded as `DEV-003` + `Q-13` with two options; the
recommendation is Option A for `httpapi` (bounded, low risk) and Option B for the
service packages (extracting in-transaction queries is a large risk for no gain).

### A fabricated finding I caught and corrected

A first draft of `ARCHITECTURE.md` Â§6.2 asserted that `versioning/service.go` called
the 3X-UI panel directly, bypassing the SSRF guard. **That was false.** Reading the
file showed `/panel/api/server/update-check` appears **only in a comment** explaining
the design idea; no request is issued.

Enumerating `http.Client{` / `http.NewRequest` across the tree gave the real answer:
`panel/client.go` (the panel â€” correct home), `versioning/github.go` (api.github.com),
`auth/google/google.go` (OAuth). **Boundary 3 holds.**

The correction was written into the file rather than silently deleted, and `ADR-005`
now makes the C/A/U markers mandatory precisely because confident prose hid a wrong
claim for one edit cycle.


---

## 2026-11-08 Â· S5 closure â€” the populated "My VPNs" state is now PROVEN

**Owner directive:** "client side eka balanna api anthimata nawaththapu thena" â€” go
back to where the client work stopped. It stopped at **S5 (My VPNs)** with an honest
`NOT PROVEN` caveat. This pass closes that caveat.

### Why S5 could not finish before, and why it can now

The S5 report recorded: *"Populated My VPNs state is NOT PROVEN. The seeded client
(user 15) owns 0 VPNsâ€¦ Creating a FREE offer to claim was impossible because
`POST /api/offers` still returns 500."*

That 500 **is** `DEV-001` / `LEGACY-I-36`, fixed in the previous pass. The whole
blocking chain therefore dissolved:

| Link | Before | Now |
|---|---|---|
| `POST /api/offers` | **500** | **201** |
| Assign a panel client to user 15 | **409** `panel_client_taken` | not needed â€” a claim works |
| Client owns a VPN | 0 | **3** |
| Populated S5 state | unprovable | **proven, 19/19** |

### What was created (development seed data â€” ADR-007)

| Offer | kind | inbound | result |
|---|---|---|---|
| `Free 2GB Standard` (18) | FREE | 53 | **201** |
| `Free 5GB Hysteria` (19) | FREE | 54 | **201** |
| `Premium 50GB Monthly` (20) | PREMIUM, 250000 LKR | 52 | **201** |

| VPN | panel email | result |
|---|---|---|
| 42 | `client@veylix.test_free_1` | pre-existing |
| **43** | `client@veylix.test_free_2` | **201** `ACTIVE confirmed:true` |
| **44** | `client@veylix.test_free_3` | **201** `ACTIVE confirmed:true` |

**Second layer proven.** `cmd/panelprobe -server 11` â†’ `probe=FOUND` for **6/6**
panel clients (38, 39, 40, 42, 43, 44), panel `3.11.0`, xray `26.10.21` `running`.
So 42/43/44 are real 3X-UI clients, not local-only rows (INV-1).

### The new committed gate â€” `npm run verify:client-vpns`

`frontend/scripts/verify-client-vpns.mjs`, **19 checks, 19/19 PASS**: page h1 Â· every
owned VPN rendered Â· more than one card Â· no empty state on a populated account Â·
overview TOTAL matches inventory Â· search narrows to one card Â· search term reaches
the URL Â· a non-matching term empties the grid Â· the no-results copy appears Â· the
copy reassures the user their VPNs still exist Â· a Clear filters action exists Â·
Clear filters restores every card Â· List mode renders a real table Â· the table lists
every row Â· the table exposes VPN/STATUS/SERVER Â· display mode reaches the URL Â· a
name-sort control exists Â· sorting keeps every row Â· the sort is genuinely
alphabetical (`["Free 1GB Trial","Free 2GB Standard","Free 5GB Hysteria"]`).

### The gate refuses to lie â€” proven, not assumed

Run as `reseller@veylix.test` (owns 0 VPNs):

```
REFUSED â€” the admin account owns 0 VPN(s), so the populated
Reporting PASS here would be a false claim.
exit=3
```

A gate that goes green on an empty account proves nothing. This one **exits 3** and
says why. That refusal was executed and observed.

### A wrong finding I caught mid-work â€” recorded, not hidden

My first DOM probe returned `sortable: []` and I was one step from writing "the List
view has no sort". **It does.** Sort lives in the collapsible **Filters** panel as a
`<select>` (`SortKey = 'newest' | 'name' | 'expiry'`, `MyVpnsPage.tsx` L563â€“570), not
as sortable table headers. The probe looked in the wrong place. Reading the source
settled it, and the gate now asserts the control exists so a future silent removal
fails loudly instead of passing vacuously.

### Gates â€” all re-run on 2026-11-08 against this tree

`go build` **PASS** Â· `go vet` **PASS** Â· `gofmt` clean Â· `go test ./... -count=1`
**17/17 packages, 617 tests** Â· `npm run lint` 2 pre-existing warnings 0 errors Â·
`npm run build` 1.32 s Â· `npm run audit` **OK** Â· `docs:verify` **OK** (23 Â· 133 Â·
617/15) Â· `verify:nav` **74/74** Â· `verify:ui` `consoleErrors: []` Â·
`verify:client-vpns` **19/19** Â· refusal path **exit 3**.

`go test -race` â€” **BLOCKED** (no C compiler). `npm run preflight` â€” **NOT RUN**
(needs a live server). Neither is reported as PASS.

### Files changed

| File | Change |

---

## Section 03 - Offers & Orders (implemented 2026-11-08)

**Scope executed.** The nine-block client Offers & Orders page at `/client/offers`,
per the owner-approved plan with its six corrections. Authorised file allowlist of
ten files; all ten were touched and nothing outside them was modified.

### What was built

1. **Featured Premium** - only purchasable Premium offers. A "Best value per GB"
   badge appears **only** when the page's own GB-per-currency comparison had two or
   more comparable offers to rank; with one offer there is no badge.
2. **Free vs Premium** - a table of the best traffic / duration / devices / price
   each column actually offers, taken from the rows themselves. No adjectives.
3. **Browse offers** - one catalogue request, then everything client-side.
4. **Price range filter** - currency-aware. One currency: a min/max pair. More than
   one: the user picks the currency first, and no rate is ever applied across
   currencies. Free packages are never removed by a price filter.
5. **Advanced filters** - minimum traffic / duration / devices, plus four sorts.
6. **Cards and Compact List** - two views over the same fetched rows, shared page
   size of 9, pagination for large catalogues.
7. **Compare Plans** - two or three offers over shared specifications; below two it
   shows "Select at least two packages to compare." as a valid state.
8. **Package summary / confirmation** - an explicit review step. The Free claim and
   the Premium purchase both require a deliberate click; nothing fires on load or on
   selection. For Custom / priced-per-order packages the amount reads "Price shown at
   review" and is never invented.
9. **My Orders** - order number, date, status and the honest `Premium order` label.
   **No money** - amounts belong to Section 04.

### The three honesty rules this page is built around

- **A missing price is not zero.** `payable` is `null` unless there is a positive
  amount *and* a non-empty currency. `null` renders "Price not set" and disables Buy.
- **A placeholder is not a server name.** `server_label` is the literal `server 11`.
  It is never rendered. The real name comes from the client's own VPN rows; when it
  cannot be resolved the name is omitted (`n/a`), never invented.
- **An unprovable claim is disabled, not guessed.** A Free offer the client has never
  held has no `offer_id -> server_id` mapping, so the claim is disabled with a stated
  reason and a link to the Dashboard.

### Two defects found and fixed (recorded in full as DEV-012 / DEV-013)

- **DEV-012.** `listPackages()` was typed `ApiPlan[]`, but `/api/packages` sends
  neither `active`, `archived` nor `slots_remaining`. A false type. A new `ApiPackage`
  describes the real eleven-key payload; `listPackages()` itself was left alone
  because `packagesStore` consumes it, and my first attempt to repoint it failed
  `tsc` at `packagesStore.ts:93` - which is the evidence the old signature is
  load-bearing elsewhere.
- **DEV-013.** `server_label` (`server 11`) is an internal placeholder. Rendering it
  would have shown a customer an identifier as a display name, and `/api/servers` is
  403 for a client, so the name is read from `GET /api/vpns` instead.

### A process failure, recorded rather than hidden

I corrupted `ClientOffersPage.tsx` twice through PowerShell string surgery: a
`WriteAllLines` round-trip re-encoded the em dashes into 266 double-encoded sequences,
and a later `Set-Content` attempt compounded it. I chose to **delete and rewrite the
file cleanly** rather than keep patching corrupted text, and the rewrite is
deliberately **ASCII-only** so that class of corruption cannot recur. Two
self-inflicted wrong turns on the way to the fix are also recorded: an inline
`setLastSignature` during render (an anti-pattern) and a `Split()` based counting call
that reported impossible numbers. The final file is 1,449 lines, 0 non-ASCII, and
passes `tsc`, `oxlint` and `vite build`.

### Gates

All run, all `PASS`, none assumed:

`go build` Â· `go vet` Â· `gofmt -l` (0) Â· `go test ./... -count=1` (617, zero
failures) Â· `tsc -b --noEmit` Â· `npm run lint` (0 errors; my file adds 0 warnings) Â·
`npm run build` (6.70 kB gzip chunk) Â· `npm run audit` Â· `npm run audit:selftest` Â·
`npm run docs:verify` Â· **`npm run verify:client-offers` 40/40** Â·
`npm run verify:nav` **74/74 unchanged** Â· `npm run verify:client-vpns` **19/19
unchanged**.

`go test -race` remains **BLOCKED** (no C compiler) - unchanged.

### Strict-scope confirmation

- Super Admin `/offers`, `OffersPage`, `App.tsx`, `navModel.ts`: **NOT MODIFIED.**
- Backend production Go files, migrations, schema, API, provisioning, panel:
  **NOT MODIFIED.** Migration and route counts unchanged (23 / 133).
- Section 04 onwards: **NOT STARTED.**
- No Free claim performed. No purchase made. No payment confirmed.
- No synthetic VPN written to the 3X-UI panel.
- No new API endpoint, no migration, no backend change.

### Open limitation carried forward

A **Free** offer the client has never held cannot have its `server_id` established
from the entitled sources, so Claim is disabled with a stated reason. A real fix
needs `server_id` on `/api/packages`, which is a backend change outside this
allowlist. Recorded, not worked around.

|---|---|
| `frontend/scripts/verify-client-vpns.mjs` | **New** â€” 19-check committed gate with a refusal path |
| `frontend/package.json` | `verify:client-vpns` added (a two-line collapse during editing was repaired and JSON-validated) |
| `docs/new/DEVELOPMENT_LEDGER.md` | `DEV-011` added â€” the gap, its root-cause chain, the proof |
| `docs/new/QA_TEST_REPORT.md` | rows 11â€“15 cite fresh runs, incl. the refusal path |
| `docs/new/DEVELOPMENT_BASELINE.md` | the new gate listed under browser gates |

**No production source changed.** `MyVpnsPage.tsx`, `client.css`, the router, the
backend, the schema and the panel integration are untouched â€” this pass verified
existing behaviour and wrote a test; it did not alter behaviour.

### Where the client portal now stands

| # | Section | Route | State |
|---|---|---|---|
| S4 | Dashboard (01) | `/client` | âœ… done, verified |
| S5 | My VPNs (02) | `/client/vpns` | âœ… done, **now proven against real rows** |
| **S6** | **Offers & Orders (03)** | `/client/offers` | ðŸ”´ **next** â€” empty shell, needs the `D-089` route decision |
| S7â€“S11 | Billing / Usage / Guides / Support / Notifications | `/client/*` | ðŸ”´ empty shells |

### Next

**S6 needs one decision first.** The `/offers` collision is real but narrower than it
first looked: `GET /api/offers` is already role-scoped (staff â†’ full catalogue, client
â†’ active FREE only), so it is **not** a backend defect. It is a **navigation**
question â€” `/offers` renders the staff create/edit page, and it should almost
certainly move under a staff-scoped path so a client can never be handed it. `D-089`
was meant to record that choice; its text is lost (`KNOWN_LOSSES` `L-02`). Proposed
fix: record it as `ADR-008` and point clients at `/client/offers`.

### Gates run in this pass

`go build` exit 0 Â· `go vet` exit 0 Â· `gofmt -l` clean Â· `go test ./... -count=1`
**17/17 packages ok** (617 tests) Â· `npm run lint` 2 warnings 0 errors Â·
`npm run build` 1.04 s Â· `npm run audit` OK Â· `audit:selftest` 8+/6âˆ’ Â·
`docs:verify` OK (23 Â· 133 Â· 617/15).

`go test -race` â€” **BLOCKED**, no C compiler. `npm run preflight` â€” **NOT RUN**,
needs a live server. Neither is reported as PASS.

### Resolved / newly raised

- **`Q-12` RESOLVED** â€” `docs/new/MASTER_SPEC.md` governs; the Bible is archived and
  retained in place as historical reference only (ADR-003).
- **`Q-13` OPEN** â€” `httpapi` SQL: move the code, or change the rule?
- **`Q-14` OPEN** â€” renumber `inbounds.id` to equal `remote_id`? Lean **no**: the
  translation in `provisioning.panelInboundID` already fixes the defect, and
  renumbering would break every existing `vpn_offers.inbound_id` foreign key.

### Where this leaves it

Phases 1â€“3 done. Phase 4 (baseline) and Phase 5 (development) are **not started**;
both wait on the owner reading Phase 3 and deciding `Q-13`.

- `/vpn/:id` **untouched** â€” QR, links, usage, protocol, ping, seller contacts,
  client ping. Proven by `verify:vpn` operator path **14/14, no console errors**.
- `/buy` and `/history` **kept and still operational** â€” `path: /buy`,
  `path: /history`, **no redirects** (redirects were explicitly deferred to S6/S7).
- Free-claim flow, its two-cap allowance meter and the "releasing does not refund
  the monthly slot" copy â€” all still on the Dashboard, verified by `verify:ui -- /client`.
- Every VPN card action moved with the card: Open, Freeâ†’Upgrade, status badge,
  usage bar, expiry countdown, "not connectable" notice.
- The UNTAGGED "not classified yet" disclosure moved with the inventory, so that
  state is still visible rather than lost in the split.
- Super Admin `/vpns` verified unchanged: title `VPN management`.

### Two deliberate deviations, both reported

1. **Usage reads are bounded to the visible page** (9 cards), not the whole
   inventory, per the instruction not to add N+1 usage requests. The Dashboard
   keeps its original per-VPN summary read for the counters it shows.
2. **`client.css` declares `@media (max-width: 360px)` and `(min-width: 1920px)`**
   even though those are viewport edges rather than mid-range breakpoints. They
   make the two extremes explicit so a future edit cannot silently break the
   narrowest and widest supported widths.

### Gates â€” full table in `docs/QA_REPORT.md` S3

**PASS:** `tsc --noEmit` Â· `lint` (0 errors, 2 pre-existing warnings) Â· `build`
(exit 0, `MyVpnsPage` 10.8 kB own chunk) Â· `audit` Â· `audit:selftest` Â·
`docs:verify` (23/133/**615**/15) Â· `verify:nav` **66/66** Â· `verify:ui` on
`/client`, `/client/vpns`, `/buy`, `/history`, `/vpns` (all console-clean) Â·
`verify:vpn` **14/14** Â· `verify-mobile` 390 px (`overflow 0`, `under44 0`) Â·
`verify:subthemes` **60/60** Â· `verify-themes` 6 presets Â· `verify:theme-toggle` Â·
`verify-profile` Â· backend `go build` / `go vet` / `gofmt` / `go test` **15/15**.

**NOT PERFORMED (reported, not masked):** `verify:vpn` as **client** and
`verify-client-vpn.mjs` â€” the seeded client owns **no VPN**, so both refuse
rather than report a false negative. Pre-existing gap, already in `activeContext.md`.
`verify-mobile.mjs` covers 390 px only, so the other five widths were measured
with a throwaway read-only probe (0 px overflow at all six) â€” logged as board row
**S3-1** because that evidence is not yet reproducible by a committed script.

**BLOCKED:** `.\dev.ps1 -Preflight` (port 8080 already held by the dev backend;
stopping a running service mid-session was not authorised) Â· `go test -race`
(no C compiler, pre-existing) Â· `verify-chat.mjs` (spawns its own vite on 5173 â€”
pre-existing, board row **S3-2**).

### Nothing backend, database, theme or production was touched

`go build`/`go vet`/`go test` pass unchanged, and `docs:verify` still reports
**133 routes** and **23 migrations** â€” the proof that no endpoint or schema moved.
No file under `theme/` or `styles/` was edited; `client.css` defines **no** token
and contains **no** hex literal. No `./var` or `.veylix-secrets` access; the two
temporary probes lived outside the repo and were deleted (0 remaining).

### Next


---

## 2026-11-08 Â· Client side rebuild â€” Phases 6 and 7 finished, chart units added

**Owner instruction:** finish everything left unfinished, give the charts GB/MB/TB
units, and add a unit filter because the usage page re-renders too much.

### The finding that changed the plan

`frontend/scripts/verify-vpn-details.mjs` was **14,510 bytes of NUL** â€” a
registered `npm run verify:vpn-details` script containing **zero** lines of code.
The previous session's summary said the file did not exist; `git status` said it
did; the truth was that it existed and was empty. Every claim about the Quick
View, the three detail sections and the reveal gate was unbacked by a browser.

The file was deleted and rewritten from `verify-client-offers.mjs`'s pattern
(headless Chrome over raw CDP, `exit(1)` on failure, read-only against the app).

**Result: 18 PASS Â· 0 FAIL Â· 5 SKIP**, each skip naming its reason.

| Proved in a browser | Detail |
|---|---|
| panel identity beside the package | 3 / 3 cards, each with a copy control |
| Quick View carries both facts | `Free 5GB Hysteria` + `client@veylix.test` |
| Quick View is connect-first | primary label **`Connect now`**, plus `Full details` |
| three sections, one hierarchy | `Overview` / `Usage` / `Connection & Help`, one `<h2>` each |
| no false "connected" claim | account status never drawn as device connectivity |
| reveal gate | URI **absent** before, `hysteria2://â€¦@difanx4f3.difan` **present** after |

**Skipped, with reasons:** clipboard read is blocked in headless Chrome; the
seeded client holds only FREE VPNs so no chart or range-switch behaviour was
exercised; the list view was not rendered on that route.

### What was built

| Area | Change |
|---|---|
| `lib/format.ts` | `ByteUnit`, `BYTE_UNITS`, `formatBytesIn()`, `unitLabel()`, `plainValue()` |
| `charts/LineChart.tsx` | `valueFormat`, `yAxis`, `zeroBased`; value-axis ticks; 46 px gutter |
| `charts/BarChart.tsx` | same three props; `base` honoured in height **and** tooltip |
| `charts/charts.css` | `.ui-chart-axis` (token-driven, no inline style) |
| `VpnUsageSection.tsx` | unit picker; **7Ã—24 heatmap**; **daily bars**; **peak-hour sentence**; **exhaustion estimate** |
| `ClientUsagePage.tsx` | page-level unit picker; both charts get `yAxis` at 120 px |
| `VpnQuickView.tsx` | **`Connect now`** primary, `Full details` secondary |
| `VPNDetailPage.tsx` | reads `?section=` so the Quick View deep-link lands correctly |

### Two mistakes I made, and what caught them

1. **An `insert_line` landed inside `.vui-muted`**, leaving the rule unclosed and
   orphaning its `font-size` declaration 75 lines later. `npm run audit:css`
   failed with `unclosed-block-before-selector` Ã—6 and then
   `stray-closing-brace`. Repaired; the original declaration restored. This is the
   third time insert/shell corruption has hit this codebase, and the gate is the
   only reason it was survivable.
2. **The verify script's first version tested the wrong things** and reported six
   failures that were not defects: it read `VpnKindBadge` ("FREE") where it meant
   `StatusBadge`, expected three `<h2>` simultaneously on a page that renders one
   section at a time, and treated a FREE VPN's correctly-absent charts as
   failures. Each was corrected against the real DOM, not by loosening the
   assertion â€” the FREE cases became **SKIP with a reason**, never PASS.

A third: the script's URI regex omitted `hysteria2`, so a working reveal was
reported as a failure. Root cause found by dumping the live DOM rather than
guessing.

### Gates actually run (all from a real shell, output seen)

| Gate | Result |
|---|---|
| `npx tsc -b` | **PASS** â€” 0 errors |
| `npm run build` | **PASS** â€” built in 1.87 s |
| `npm run lint` | **PASS** â€” 0 errors, **3** pre-existing warnings (baseline held; two intermediate regressions were fixed rather than accepted) |
| `npm run audit` | **PASS** â€” no unwired/demo claims |
| `npm run audit:css` | **PASS** â€” 55 stylesheets, 0 findings |
| `npm run docs:verify` | **PASS** â€” 24 migrations Â· 136 routes Â· 626 tests |
| `go build ./...` | **PASS** â€” rc 0 |
| `go vet ./...` | **PASS** â€” rc 0 |
| `go test ./... -count=1` | **PASS** â€” 17/17 packages ok |
| `npm run verify:vpn-details` | **PASS** â€” 18 PASS Â· 0 FAIL Â· 5 SKIP |
| `go test -race` | **BLOCKED** â€” no C compiler (pre-existing) |

### Browser evidence for the unit work

| Assertion | Result |
|---|---|
| picker offers all six choices | `auto, GB, MB, TB, KB, B` |
| auto reading | `0 B of 5.0 GB` |
| MB converts live, no request | `0.0 MB of 5120 MB` |
| value axis drawn | **18** `.ui-chart-axis` ticks at `10px/600` |
| tooltip formatted | `0 B`, not a raw byte count |

### Not done, and said plainly

- **The range-switch assertion is still a SKIP.** It needs a PREMIUM VPN on the
  client seed; the account holds three FREE VPNs, whose charts are deliberately
  absent. The 24h-vs-30d comparison has therefore **not** been proven in a
  browser this session.
- The heatmap, daily bars, peak-hour sentence and estimate have **no committed
  browser gate** â€” their evidence is a manual CDP probe, not a `verify-*.mjs`.
  That is the next gate to write.
- Nothing was tested against a real 3X-UI panel with live snapshots.

**Owner review of this S3 report.** S4 (Dashboard) requires **D-090**; S5 (My
VPNs) requires **D-088**; S6 requires **D-089** plus a decision on the `/offers`
route collision. Decisions are approved in principle but their **backend**
implementation was explicitly not authorised during S3.

---

## 2026-11-08 â€” S3 follow-up: Client-surface touch targets (S3-5), narrowed scope

**Authorised scope was deliberately narrow.** After the S3 QA-closure planning
pass produced a full M1â€“M12 harness design, the owner **superseded** it: complete
the Client Portal first and defer the advanced QA infrastructure. Only three
things were approved â€” (A) one Client stylesheet, (B) the essential existing
gates, (C) documentation. The harness was **not** built.

### A. What changed â€” exactly one production file

`frontend/src/components/client/client.css` â€” one appended
`@media (pointer: coarse)` block.

Four S3 Client controls were under the D-056 / D-058 44Ã—44 thumb minimum, and
**none of them was covered by `styles/touch.css` or `styles/mobile.css`**, which
name only shell classes:

| Control | Was | Now (coarse pointer) |
|---|---|---|
| `.client-filters__clear` | 22 Ã— 22 px | 44 Ã— 44 px |
| `.client-filters__select` | â‰ˆ33 px tall | `min-height: 44px` |
| `.client-filters__input` | â‰ˆ32 px tall | `min-height: 44px` |
| `.client-page .ui-pagination__btn` | 32 Ã— 32 px (shared `ui.css:591`) | `min-width/height: 44px` |

The pagination override is a **descendant selector**, so the shared `ui.css`
rule and every non-client consumer are untouched. Coarse-pointer scoping
preserves desktop density, following D-058's own reasoning.

**Not modified:** `touch.css`, `mobile.css`, `ui.css`, any shell component, any
theme file, any backend file, any migration. **U18 was not addressed.**

### B. Gates actually run

| Command | Result |
|---|---|
| `npx tsc --noEmit -p tsconfig.app.json` | **PASS** â€” exit 0 |
| `npm run lint` | **PASS** â€” 0 errors, 2 pre-existing warnings (`SuperSettingsPage.tsx`, `Sidebar.tsx` â€” untouched) |
| `npm run build` | **PASS** â€” exit 0, `âœ“ built in 1.17s` |
| `npm run audit` | **PASS** â€” UI truth audit OK |
| `npm run audit:selftest` | **PASS** â€” 8 positive + 6 negative |
| `npm run docs:verify` | **PASS** â€” 23 migrations Â· 133 routes Â· **615** tests / 15 packages |
| `npm run verify:subthemes` | **PASS â€” 60/60** |
| `go build ./...` / `go vet ./...` | **PASS** â€” exit 0 / 0 |

The new block was confirmed present in the compiled bundle:
`pointer:coarse){.client-filters__input,.client-filters__select{min-height:44px}.client-filters__clear{width:44px;height:44px}.client-page .ui-pagination__btn{min-width:44px;height:44px}}`

### C. NOT run â€” reported, not rounded up

- `npm run verify:nav` â†’ **BLOCKED (environment)**: `ECONNREFUSED 127.0.0.1:8080`.
  Neither 8080 nor 5173 was listening; starting a service was not authorised and
  no running service was disturbed.
- `npm run verify:ui` on `/client`, `/client/vpns` â†’ **NOT RUN**, same reason.
- `verify-mobile.mjs` â†’ **NOT RUN**, and it **could not prove this fix anyway**
  (S3-1: 390 px only; S3-4: no touch emulation, so `pointer: coarse` is inert).
- `.\dev.ps1 -Preflight` â†’ **NOT RUN** (would start services).
- `go test -race` â†’ **BLOCKED** (no C compiler, pre-existing).

### Defect board after this pass â€” **nothing newly CLOSED**

| Row | Status |
|---|---|
| S3-1 (one width) | ðŸŸ¡ **OPEN** |
| S3-2 (chat verifier port) | ðŸŸ¡ **OPEN** â€” deferred, not touched |
| S3-3 (seeded client owns no VPN) | ðŸŸ¡ **OPEN** â€” no fixture created |
| **S3-4 (no touch emulation)** | ðŸŸ¡ **OPEN â€” added this pass** |
| **S3-5 (client controls undersized)** | ðŸŸ¡ **OPEN â€” fix applied, closure PENDING** |
| U18 (shared-shell controls) | ðŸŸ¡ **OPEN, untouched** |

S3-5 is **not** closed even though the CSS is correct and shipped, because the
committed coarse-pointer gate that would prove it does not exist. Closing a row
on a stylesheet diff alone is exactly the false-PASS this programme exists to
remove.

### Deferred (owner direction) â€” revisit at S12 Final QA

`verify-h2-harness.ps1`, the 12-record H2 dataset, H1/H2 orchestration, the
six-width responsive matrix, the browser functional suite, chat-verifier fixes,
and any frontend unit runner (**U21 stays BLOCKED**). The full design stays
recorded in `docs/QA_REPORT.md` Â§S3-followup.

### Next

S4 (Client Dashboard) is **still gated on D-090**, which does not exist â€”
`docs/DECISIONS.md` ends at **D-087**. That dependency was re-verified this pass
and is **not** satisfied. It must not be silently bypassed.



---

## 2026-11-08 -- S4: Client Dashboard, Section 01 implemented

**Scope.** Section 01 (Dashboard) only. Approved by the owner with an explicit
seven-block structure. Section 02 (My VPNs redesign) was NOT started, and no
other client section, no Super Admin surface and no backend file was touched.

### Decision record

`docs/DECISIONS.md` already contains **D-090** (Client Dashboard - VPN Summary
and In-Progress Orders) at line 2261. It was followed. **D-088 and D-089 do not
exist** and were not created. No new decision record was authored.

### Files changed (2 production, 2 documentation)

| File | Change |
|---|---|
| `frontend/src/pages/ClientDashboardPage.tsx` | **Rewritten** (468 -> 807 lines). Seven blocks in the approved order. |
| `frontend/src/pages/client.css` | **Appended** a `SECTION 01 - CLIENT DASHBOARD` block (~330 lines), every selector scoped under `.cl-dash`. |
| `docs/cline/progress.md` | This entry. |
| `docs/cline/activeContext.md` | Rewritten session summary. |

Nothing else changed. `App.tsx`, `navModel.ts`, every store, `api.ts`,
`VpnHeroCard`, `ClientPage`, `ClientSection`, the Theme System and the whole
backend are untouched.

### What the dashboard now renders

| # | Block | Data source | Empty / failure behaviour |
|---|---|---|---|
| 01 | Welcome header | `authStore.user.name`, `.emailVerified` | Name falls back to "there" - never an invented name |
| 02 | VPN overview (4 tiles) | counts of rows from `GET /api/vpns` | Whole strip hidden when 0 VPNs - no four zeroes |
| 03 | Primary VPN | unchanged S3 selection (`PREMIUM` first, then first) | `EmptyState` + scroll-to-claim, `Skeleton` while loading |
| 04 | Attention center | `VpnStatus` values + `expiresAt` | **hidden entirely** when nothing qualifies |
| 05 | Orders in progress | `GET /api/payments?pending=1`, ONE read on mount | hidden at 0; explicit "Could not load order status" on failure |
| 06 | Free claim | `GET /api/vpns/claims/me` + `GET /api/offers` | meter absent when unreadable - never `0/0` |
| 07 | Quick access | 6 routes declared in `App.tsx` | no dead links |

### The honesty rules this file is built on

- **Data used is an em dash, not `0`, when any per-VPN usage read fails.** A
  partial sum would understate the total and still read as a fact.
- **Orders in progress never shows a count.** `GET /api/payments` caps its list
  at 200 rows and the filter spans `PENDING` + `AWAITING_CONFIRMATION`, so D-090
  requires an indicator. The phrase "awaiting operator confirmation" is not used.
- **A failed payment read is its own state**, never zero.
- **`UNTAGGED` is not an attention state.** It is a classification gap, not a
  fault in the customer's service. It appears in the Premium tile as
  "N unclassified" so the category split always adds up.
- **No payment, provisioning, panel or claim *write* is introduced.** The one
  payment call is a read.

### Gates actually run

| Gate | Command | Result |
|---|---|---|
| TypeScript | `npx tsc -b` | **PASS** - exit 0 |
| Lint | `npm run lint` | **PASS** - 0 errors, 2 pre-existing warnings (189 files) |
| UI truth | `npm run audit` | **PASS** - "no unwired/demo claims and no invented money literals" |
| Audit self-test | `npm run audit:selftest` | **PASS** - 8 positive + 6 negative |
| Docs drift | `npm run docs:verify` | **PASS** - 23 migrations / 133 routes / 615 tests / 15 packages |
| Build | `npm run build` | **PASS** - exit 0, built in 2.44s, `ClientDashboardPage` chunk 17.48 kB (gzip 5.30 kB) |
| Navigation | `npm run verify:nav` | **PASS - 74 passed, 0 failed** |
| UI gate | `npm run verify:ui` | **PASS** - `consoleErrors: []` |
| Client route | `verify-dashboard.mjs /client` (client persona) | **PASS** - `consoleErrors: []`, 3 cards |
| Responsive | live DOM probe at 360/390/768/1024/1440/1920 | **PASS** - `scrollWidth === clientWidth` at all six; no horizontal overflow |
| Theme | `emulateMedia({colorScheme})` light + dark | **PASS** - tokens resolve in both; no hardcoded colour |
| CSS resolve | computed-style probe of every new class | **PASS** - overview 4 cols desktop, `--success`/`--warning` accents resolve |

**First `verify:nav` run failed 1 case** (`admin sign-in`, status 403). The
cause was **not** this change: `VEYLIX_EMAIL`/`VEYLIX_PASSWORD` were still set in
the shell from an earlier `verify-dashboard.mjs` run, and `auth-login.mjs:28-30`
returns the env credentials for **every** role, so the admin case signed in as the
client. Clearing the two variables gave **74/74**. This is a harness footgun
worth recording: a role-scoped script inherits whatever `VEYLIX_EMAIL` the shell
holds.

### NOT proven / blocked

- **Populated dashboard state is NOT PROVEN.** The seeded client owns 0 VPNs,
  `GET /api/offers` returns 0 FREE offers and `GET /api/payments?pending=1`
  returns 0 rows, so blocks 02, 04 and 05 render their hidden branch only. The
  code paths for the populated branch were **not executed against real data**.
  This is recorded as `NOT PROVEN`, not as `PASS`.
- **`go test -race` NOT RUN** - no C compiler on this machine (pre-existing).
- **S3-1 / S3-3 / S3-4 / S3-5 remain OPEN** - unchanged by this pass. The
  six-width probe above was a throwaway live measurement, **not** a committed
  gate; `verify-mobile.mjs` still measures one width and still never enables
  touch emulation.
- **Notifications inbox still shows 16 legacy rows** (`Action not applied` /
  `user 15 . result=DENIED`). The code fix is `I-38` in `audit/audit.go`; the
  database rows predate it. No migration was authored here (out of scope).

### Two pre-existing defects observed while verifying (NOT fixed, out of scope)

1. **`POST /api/offers` returns 500** with a valid FREE body
   (`kind=FREE`, `server_id=11`, `inbound_id=1`) - `{"error":{"code":"internal_error","message":"could not create the offer"}}`,
   `var/logs/backend.log` records `status:500` on `/api/offers`. Creating a FREE
   offer is therefore impossible, which is _why_ the client catalogue is empty.
   This is a backend defect and Section 01 is forbidden from touching it.
2. **`auth-login.mjs:28-30` lets `VEYLIX_EMAIL` override every role**, so a
   multi-role harness run signs every role in as the same account. Recorded
   above; not fixed.

### Strict-scope confirmation

- Section 02 (S5 My VPNs redesign): **NOT STARTED.**
- Sections 03-09 (S6-S11 content): **NOT STARTED.** The six outer-layer shells
  from the previous pass were left exactly as they were.
- Super Admin / Admin surfaces: **NOT MODIFIED.**
- Backend, migrations, API, provisioning, panel integration: **NOT MODIFIED.**
- Advanced QA infrastructure, H1/H2 fixtures, Vitest: **NOT ADDED.**

---

## 2026-11-08 -- S5: Client My VPNs, Section 02 implemented (D-088)

**Scope.** Section 02 (My VPNs) only. Owner approved, and expressly authorised
recording **D-088** because it did not exist. Sections 03-09 and the Super Admin
side were not touched.

### Pre-implementation check (the brief required this before any edit)

| # | Check | Result |
|---|---|---|
| 1 | Section 01 Dashboard complete | Yes - S4 recorded, gates green, populated state NOT PROVEN |
| 2 | **D-088 present in `docs/DECISIONS.md`** | **NO** - `^## D-088` returned nothing; the file jumped D-087 to D-090 |
| 3 | `/client/vpns` route + S3 implementation | Present (`App.tsx`, `pages/client/MyVpnsPage.tsx`) |
| 4 | VPN APIs / models / rules inspected | `ApiVpn`, `ApiAdminVPNRow`, `vpnStore.toKind`, `useListQuery`, `Pagination` |
| 5 | Files required identified | 4 production-less-1, 2 documentation |

The missing D-088 was reported as a blocker with evidence and the owner chose to
authorise writing it. **D-088 was then recorded**, followed by **D-088.1**, a
correction of a factual claim inside it (see below). D-089 was **not** created.

### Files changed

| File | Change |
|---|---|
| `docs/DECISIONS.md` | **Appended `D-088`** (My VPNs: three categories, one list, two views) and **`D-088.1`** (correction: the list row carries no usage). Append-only; nothing rewritten. |
| `frontend/src/pages/client/MyVpnsPage.tsx` | **Rewritten.** Cards + Compact List, overview, category chips, collapsible advanced filters, three sorts, paging. |
| `frontend/src/pages/client/vpns.css` | **New.** ~11.5 kB, every selector scoped under `.mv`, imported only by this route so it code-splits with it. |
| `frontend/src/stores/vpnStore.ts` | Comment only: records that `ClientVpn` carries **no** usage fields, and why (D-088.1). No behaviour change. |
| `docs/cline/progress.md` | This entry. |
| `docs/cline/activeContext.md` | Rewritten session summary. |

### D-088.1 - a factual error in D-088, corrected rather than hidden

D-088 asserted that `used_bytes` / `limit_bytes` / `usage_pct` are "already
present on every `GET /api/vpns` row (`api.ts:213-215`)". **They are not.** Those
lines belong to **`ApiAdminVPNRow`** (`GET /api/super/vpns`). The client-facing
`ApiVpn` (`api.ts:491-522`) and its Go counterpart in `httpapi/vpn_routes.go`
carry no usage field at all - verified by reading both, and `tsc` proved it when
the first attempt failed with six `TS2339` errors.

Correction applied: no usage fields were added to `ClientVpn`; the page shows
**no** usage figure. S3 issued one `GET /api/vpns/{id}/usage` per card; Section 02
issues **zero** per-card usage requests, so the N+1 pattern is removed rather than
replaced. Usage stays on the VPN detail screen, which already asks the server for
that one VPN.

### What was implemented

| Area | Detail |
|---|---|
| Categories | `All` / `Free` / `Premium` - **three**, per D-088. No fourth filter. Custom Premium is Premium. |
| Overview | Total / Active / Needs attention, counted over the **whole** inventory (`vpns.length`), never the page or the filtered set. Hidden when the client owns nothing. |
| Search | Name, server label, package name - exactly the labels a card prints. Debounced through `useListQuery`. |
| Advanced filters | Collapsible. Status options are the statuses **present in this client own rows**, with counts, so no filter can only return nothing. Server list derived from the rows. Expiry: within 7 days / expired / more than 7 days / none. |
| Active-filter tags | Always visible even when the panel is collapsed, each removable, plus Clear filters. |
| Sort | Newest first, Name A-Z, Expiry date. No-expiry sorts **last**. |
| Views | Cards and Compact List, both over the same `visible` slice. `view` lives in the URL; switching issues no request. |
| Pagination | Nine per page (D-088). Previous/Next plus numbered pages, `Showing X-Y of Z`, page reset on any filter change. |
| Card | Name, server, category badge, status badge, expiry label, usage cell, View Details, Upgrade (Free only), not-connectable warning for non-ACTIVE. |
| List | Real `<table>` inside a `overflow-x: auto` wrapper: VPN, Category, Status, Server, Usage, Expiry, Actions. Page itself never overflows. |
| Detail | `/vpn/:id` only. Nothing new invented. |

### Honest gaps this page states rather than fakes

- **Usage is not shown as a number**, because the endpoint does not send one. The
  card says where it lives; it never prints `0 B`.
- **Expiry** distinguishes `No expiry`, `Expired Nd ago`, `Expires today` and
  `Nd left` - four different facts.
- **A non-ACTIVE VPN** carries "Not connectable right now - details inside" and
  is never described as working.
- **Custom specifications** (traffic / duration / device limit) are **not**
  rendered, because `GET /api/vpns` does not send `is_custom`, `traffic_gb`,
  `duration_days` or `device_limit`. D-088 records this as a limitation; adding
  them would be a backend change and is out of scope. They remain visible on the
  offer catalogue and the VPN detail screen.

### Gates actually run

| Gate | Result |
|---|---|
| `npx tsc -b` | **PASS** - exit 0 |
| `npm run lint` | **PASS** - 0 errors, 2 pre-existing warnings (189 files) |
| `npm run audit` | **PASS** - no unwired/demo claims |
| `npm run audit:selftest` | **PASS** - 8 positive + 6 negative |
| `npm run docs:verify` | **PASS** - 23 / 133 / 615 / 15 |
| `npm run build` | **PASS** - exit 0, `MyVpnsPage` 13.66 kB JS + 7.28 kB CSS, both route-split |
| `npm run verify:nav` | **PASS - 74 passed, 0 failed** |
| `npm run verify:ui` | **PASS** - `consoleErrors: []` |
| `verify-dashboard.mjs /client/vpns` (client persona) | **PASS** - `consoleErrors: []` |
| Live render | **PASS** - `/client/vpns` stays on its path, `.mv` root present, `<h1>My VPNs</h1>`, empty state reads "You have no VPN yet" |
| CSS resolve | **PASS** - overview 3 cols; `--success` / `--warning` / `--c-primary` accents resolve; cards 4 cols at 1200 px; list `min-width:720px` with `overflow-x:auto` |
| Responsive | **PASS** - 0 horizontal overflow at 360 / 390 / 640 / 768 / 1024 / 1440 / 1920. Cards 1 / 1 / 1 / 2 / 3 / 4 / 5 columns |
| Theme | **PASS** - light **and** dark both resolve (`--bg-surface` 241,241,249 light / token value dark); `inlineColourStyles: 0` on every rendered `.mv` element |
| Console | **PASS** - 0 errors, 0 warnings |

### A bug found and fixed during verification

PowerShell here-string escaping turned `You don''t have a VPN yet` into a literal
double apostrophe, which the live DOM confirmed (`"You don''t have a VPN yet"`).
Corrected to a wording with no apostrophe (`You have no VPN yet`), rebuilt and
re-verified live. Recording it because it was a real user-visible defect that
only a browser check caught - `tsc`, `lint`, `audit` and `build` all passed with
it present.

### NOT proven - stated, not rounded up

- **Populated My VPNs state is NOT PROVEN.** The seeded client (`client@veylix.test`,
  user 15) owns **0 VPNs**. `GET /api/vpns` returns `[]`. The three assigned
  panel clients belong to users 17 and 24. Cards with real rows, the list view
  with real rows, search/filter/sort/paging over a real result set, and the
  active-filter tags **were not exercised against live data**. Their CSS was
  probed by mounting a detached replica of the markup and reading computed
  styles; their React logic was type-checked and lint-checked but **not executed
  against real rows**.
- Assigning a panel client to user 15 was attempted and refused: the only
  unassigned row (`athoof`) answered `409 panel_client_taken`. Creating a FREE
  offer to claim was impossible because `POST /api/offers` still returns **500**
  (recorded in the S4 entry; still open, still a backend defect outside this
  scope).
- **`go test -race` NOT RUN** - no C compiler.
- **S3-1 / S3-3 / S3-4 / S3-5 remain OPEN.** The seven-width probe above is a
  throwaway live measurement, **not** a committed gate.
- No custom-package specification is displayed anywhere (see above).

### Strict-scope confirmation

- Section 01 Dashboard: untouched by this pass.
- Sections 03-09 (S6-S11 content): **NOT STARTED.** The six outer-layer shells are
  exactly as they were.
- Super Admin / Admin surfaces: **NOT MODIFIED.**
- Backend, migrations, schema, API, provisioning, panel: **NOT MODIFIED.**
- No Free VPN claim and no payment confirmation was performed.
- No synthetic VPN record was written to the 3X-UI panel. The one write attempted
  was the seed-data `assign` call, which the server refused.
- Advanced QA infrastructure / H1-H2 fixtures / Vitest: **NOT ADDED.**


---

## The VPN identity rules were missing, and are now recorded (2026-11-08, doc-only)

**Why this pass happened.** The owner read the code and said the project could not
be built correctly without a rule that was only ever implied:

> *"3x ui eke client kenek = meke vpn ekak. 3x ui client kenek neththan ekko e vpn
> eke weda karanne na, neththan eka fake ekak â€” me de amathaka karala me project eka
> hadanna ba."*
>
> *"free premium kiyala nam kalata ee dekama 3x ui eke client la deke wenasak na.
> api business perpus ekata thama deka wen karala thiyenne â€” premium sell karanna
> salli hoyanna, free clienta alla ganna."*
>
> *"free premium wenas karanna puluwan ekama kena super admin. yamkisi hethuwa kin
> 3x ui client eke vpn eka nethi unoth ee error eka vpn eke pennana one. eewagema
> vpn detail page eke getaluwa pehediliwa sadahan wenna one."*
>
> *"vpn details page eke design eka front end design eka kethayi upset."*

**What the audit then established â€” the rules were already true in code, and
invisible in docs and screens.** Four of the owner's points were implemented and
verified (`provisioning.discardProvisional`, `domain.PanelBase`,
`RenameAssignmentName`, `RequirePermission(PermOfferManage)` on the tag route, the
detail page's nine-status `NOT_CONNECTABLE` map). Three were **not**:

1. **The client VPN list never shows the panel identity** â€” `MyVpnsPage.tsx` has
   **zero** `panelEmail` references and titles each card with the package name.
   Every other VPN surface already showed it. â†’ `DEV-014`.
2. **A vanished panel client is not explained on the client list** â€” only the detail
   page explains `SERVER_UNAVAILABLE`; the list shows a bare `StatusBadge`. â†’ `DEV-015`.
3. **The VPN detail page has no single layout hierarchy** â€” `Connection` is a heading
   *and* a card title in the same column, `Usage`/`Devices` are bare `<h2>`s while
   `Setup guide`/`Support` are bare `<Card>`s, and 23 inline styles remain after
   D-059. â†’ `DEV-016`.

**Also found and corrected in my own earlier reading.** I first took "free vpn
hadanna puluwan super adminta witharayi" to mean *only a Super Admin may create a
FREE VPN*, which would have contradicted Bible Â§2.3 and the live `POST /api/vpns`
path. The owner clarified it means **FREE and PREMIUM are the same 3X-UI object**,
and only the Super Admin may decide which label an object carries. No claim right
was changed, and no rule now contradicts the code.

### What was written (6 files, documentation only)

| File | Change |
|---|---|
| `docs/new/MASTER_SPEC.md` Â§3 | "eight rules" â†’ **eleven**; rule 3 gained the business-vs-technical distinction and the Super-Admin-only, locks-on-issue wording; rules **9, 10, 11** added (identity shown, panic surfaced, layout hierarchy) |
| `docs/DECISIONS.md` | **D-091** â€” five sub-rules, the evidence table, and an explicit "what this does NOT change" list |
| `.clinerules/01-project-core.md` | Glossary gained **Panel email** and **Gone**; non-negotiables 5 â†’ **9** |
| `skills/veylix-3xui-integration/SKILL.md` | new sections: panel email is the name (D-034), FREE â‰¡ PREMIUM on the panel, missing client surfaced; 5 checklist items |
| `skills/veylix-ui-ux/SKILL.md` | new sections: identity beside the package, the nine statuses and their sentences, layout discipline; 4 checklist items |
| `skills/veylix-testing-review/SKILL.md` | new table of the identity/status cases that are easy to miss; 3 checklist items |

Plus `DEV-014`, `DEV-015`, `DEV-016` appended to `docs/new/DEVELOPMENT_LEDGER.md`.

### Gates

- `npm run docs:verify` â†’ **PASS** (23 migrations / 133 routes / 617 tests / 15
  packages â€” unchanged).
- All six edited files re-read byte-level: **0** U+FFFD, no BOM.
- No code, schema, migration, route or test was changed in this pass, so the code
  gates were not re-run and are not claimed.

### Honest status

The **rules** are now recorded in the one place that governs (`MASTER_SPEC.md`),
with a decision entry, an always-loaded glossary and three skills that carry them
into the layer where the work happens. The **three defects they describe are still
open** â€” `DEV-014`, `DEV-015`, `DEV-016` â€” because fixing them touches
`MyVpnsPage.tsx` and `VPNDetailPage.tsx`, which were outside this pass's scope.

---

## 2026-11-08 Â· D-092 implemented â€” usage history became a real chart source (Phase 1â€“5)

**Mode:** Act. **Scope stated before editing:** backend usage/latency reads, the
frontend API client, the My VPNs list, the VPN detail page, and the docs that
must move with a new route surface.

### Why

The owner's report was that the VPN details page had *"patttama wikarayak"*
usage: several charts that looked impressive and one range switch that changed
nothing visible. The audit found four charts answering the same question, a bar
chart with only two bars (so 7d/30d/90d/1y were identical), a pie of those same
two numbers, and a server CPU/RAM chart on a **customer's** screen.

### Backend (Phase 1)

| File | Change |
|---|---|
| `store/migrations/0024_ping_samples.sql` | **new** â€” `ping_samples(id, vpn_instance_id FK CASCADE, taken_at, reachable, latency_ms, scope)` + index `(vpn_instance_id, taken_at)`. Additive only. |
| `httpapi/usage_routes.go` | `24h` added; new `ResolveWindow` (since/until/custom, one clock read); new `GET /usage/hourly` and `GET /speed-history`; `UsageStore` gained two methods; new `PingSampleStore` interface |
| `httpapi/usage_store.go` | `requireVPNVisible` (the **same** ownership predicate as `/usage`), `VPNUsageHourly` (LAG deltas, `MAX(0, â€¦)`), `VPNSpeedHistory` (derived bps, `unavailable` not `0`), `RecordPing`, `PingHistory` |
| `httpapi/vpn_connection_routes.go` | ping result stored best-effort; new `GET /ping/history` |
| `httpapi/router.go` | `PingSamples` dep; connection routes pass it through |
| `cmd/veylixd/main.go` | wires `PingSamples` |

**Two corrections during the work, both recorded because they were my errors:**

1. A `ResolveWindow` guard first demanded **both** bounds for any custom window,
   which rejected `?since=` alone â€” a perfectly well-defined request. The unit
   test caught it (`half specified refused` failed). The rule is now: both bounds
   â†’ `custom`; one bound â†’ the **named range with one edge moved**; `range=custom`
   with no bounds â†’ 422.
2. A route insert landed **inside** another handler and produced a
   self-conflicting ServeMux pattern. `TestServerMetricsRoleScoping` failed with
   `500 want 403` and the panic named the duplicate registration. Fixed by
   relocating the block to the end of `UsageRoutes`.

### Frontend (Phases 2â€“4)

| File | Change |
|---|---|
| `lib/api.ts` | `'24h' \| 'custom'` on `ApiUsageRange`; `ApiHourlyBucket`, `ApiSpeedPoint`, `ApiPingPoint` + responses; `vpnUsage` gained `bounds`; new `vpnUsageHourly`, `vpnSpeedHistory`, `vpnPingHistory` |
| `stores/vpnStore.ts` | `panelIdentity()` and `statusNote()` â€” the **single** home for the nine status sentences |
| `components/vpn/PanelIdentityRow.tsx` | readable + copyable identity (D-091.4) |
| `components/vpn/VpnUsageCards.tsx` | Download/Upload/Total, count-up that respects `prefers-reduced-motion`, honest `showDirections={false}` for the summary read |
| `components/vpn/VpnQuickView.tsx` | the sheet: status + sentence + identity + totals + "View full details" |
| `components/vpn/VpnUsageSection.tsx` | trend (deltas), package bar, four parts of the day, performance (bps). Range switch genuinely changes bucket density |
| `components/vpn/VpnConnectSection.tsx` | QR/link **hidden until asked**, copy without revealing, protocol-driven setup steps, troubleshooting, seller contacts |
| `pages/VPNDetailPage.tsx` | rewritten 943 â†’ 365 lines, three `<h2>` sections, 0 inline styles |
| `pages/client/MyVpnsPage.tsx` | identity in card **and** row, real per-status sentence, Quick view |
| CSS | `vpn-detail.css`, `vpn-usage-insights.css`, `vpn-connect.css`, `vpn-usage-cards.css`, `panel-identity.css` â€” all token-based, mobile stacking |
| deleted | `components/vpn/PremiumInsights.tsx` + `vpn-insights.css` (superseded; nothing imported them) |

`VPNDetailPage.bak` still exists beside the page â€” it is the pre-rewrite copy and
should be deleted once the owner has reviewed the new screen.

### Gates actually run (all from a real shell, output seen)

| Gate | Result |
|---|---|
| `go build ./...` | **PASS** |
| `go vet ./...` | **PASS** |
| `go test ./... -count=1` | **PASS** â€” 17/17 packages |
| `npm run lint` | **PASS** â€” 0 errors, 3 pre-existing warnings |
| `npx tsc -b` | **PASS** |
| `npm run build` | **PASS** â€” VPDDetailPage 41.86 â†’ 33.15 kB |
| `npm run audit` | **PASS** |
| `npm run audit:selftest` | **PASS** â€” 8 positive + 6 negative |
| `npm run docs:verify` | **PASS** â€” 24 migrations Â· 136 routes Â· 626 tests |
| `go test -race` | **BLOCKED** â€” no C compiler (pre-existing, unchanged) |

### Not done, and said plainly

- **`frontend/scripts/verify-vpn-details.mjs` was NOT written.** The plan named
  it, and its absence means the browser-test row (QA area 7) is **NOT RUN** for
  these screens. The charts, the sheet and the reveal gate are verified by
  typecheck, lint, the truth audit and reading the code â€” **not** by a browser.
  That gap is the single most important follow-up.
- The `24h` range has not been exercised against a panel with real snapshots;
  the hourly/speed shapes are proven by Go tests over seeded rows only.
- `ClientUsagePage` / `ClientBillingPage` / guides / support / notifications
  remain data-less shells; out of scope here.


---

## 2026-11-08 Â· D-094 â€” a VPN can be put to sleep without being deleted

**Scope approved:** option **B**, "Dormant". A per-VPN switch that stops a dead or
unwanted VPN demanding attention, **without deleting anything**.

### What was built

- **Migration `0025_vpn_dormant.sql`** â€” `ALTER TABLE vpn_instances ADD COLUMN
  dormant_at INTEGER` (NULL = awake) plus `idx_vpn_owner_dormant`. Additive only; no
  backfill, so every existing row behaved exactly as before.
- **`internal/provisioning`** â€” `Service.Dormant` and `Service.Wake`. **No panel call,
  no status change, no deletion.** `Dormant` is idempotent (`WHERE dormant_at IS NULL`)
  so a double-click cannot reset the "asleep since" date the card displays.
- **`internal/httpapi`** â€” `POST /api/vpns/{id}/dormant` and `/wake` via the existing
  `vpnAction` wrapper (`204`); `VPNRow.DormantAt`; both SQL listers select and scan
  `dormant_at`.
- **`internal/sync`** â€” `markAbsent` now returns `(changed bool, err)`, skips a dormant
  VPN, and the caller only increments `res.Absent` when the row really moved.
- **`internal/audit`** â€” `vpn.dormant` / `vpn.wake`, deliberately **not** notified.
- **Frontend** â€” `ClientVpn.dormantAt`; `ApiVpn.dormant_at`; store `dormant`/`wake`;
  `MyVpnsPage` sorts dormant **last under every sort key** (outer stable comparison,
  not inside each `case`), excludes them from `attentionCount`, renders a muted
  sentence with a Wake button; `ClientUsagePage` **skips the fetch entirely** for a
  dormant VPN and says so; `VPNDetailPage` auto-wakes on `/vpn/:id` when the panel
  reports `ACTIVE` again.

### Evidence

| Gate | Result |
|---|---|
| `go build ./...` | **PASS** |
| `go vet ./...` | **PASS** |
| `go test ./... -count=1` | **PASS** (17 packages, 0 failures) |
| `npm run verify:client-dormant` | **PASS** â€” 15 PASS Â· 0 FAIL, `RESTORED VPN 44 is awake again` |
| `npx tsc -b` | **PASS** |
| `npm run lint` | **PASS** â€” 3 warnings, 0 errors (baseline unchanged) |
| `npm run audit` | **PASS** |
| `npm run audit:css` | **PASS** â€” 55 stylesheets |
| `npm run docs:verify` | **PASS** â€” README matches the tree |
| `go test -race` | **BLOCKED** â€” no C compiler (pre-existing) |

### Three defects found and fixed on the way

1. **`markAbsent` re-flagged a dormant VPN every tick** â€” caught by my own first test
   run (`reported absent = 1, want 0`). The switch would have done nothing.
2. **`vpn_lister_panel.go` had a NUL-corrupted comment** (`\x07ssigned: false`) with a
   duplicated line, making the D-063 rationale unreadable. No gate catches this â€” it
   still compiles.
3. **`MyVpnsPage.tsx`** had a stray `/**` inside `needsAttention`'s doc block.

The new browser gate also caught a **real behaviour of the product, not a bug**: the
restore step answered `403 csrf_blocked` because a node `fetch` sends `Sec-Fetch-*` and
is therefore treated as a browser whose `Origin` must match the host it arrived on. The
server was right; the script now sends `origin: API`.

### Decisions taken while implementing

- **D-094 was already taken** (install/upgrade CLI-only) and the highest existing
  decision was D-093, so dormancy is **D-094**. All 29 in-code references were corrected
  from D-093 â†’ D-094; none dangles.
- **The card sentence is muted, not red.** Reusing `.vpn-warn` would tell the customer
  something is wrong with a VPN they deliberately turned down.

### Not done, and said plainly

- **The range-switch assertion** in `verify-vpn-details.mjs` is still `SKIP`: it needs a
  **PREMIUM** VPN on the client seed, and the account owns three FREE ones.
- **No committed gate for the heatmap / daily bars / peak hour / projection** yet â€”
  `verify-client-usage.mjs` is still unwritten; that evidence remains a manual probe.
- **`vpnPingHistory`** still has zero UI callers (dead surface, B-1).
- `go test -race` remains **BLOCKED** on this machine.

### Data safety

`verify-client-dormant.mjs` writes exactly one thing: it sleeps **one** VPN owned by
the signed-in client and **always** wakes it in a `finally` block. After two full runs
the seeded account was re-read from the API as `44, 43, 42` â€” all `ACTIVE`, all
`dormant_at: null`. No row was deleted, released or provisioned.


---

## 2026-11-08 Â· D-095 â€” a "source" filter on Usage & History, and why option B was refused

**Scope approved:** "Both A and B â€” build A now, investigate B separately."

### B was investigated first, and refused on evidence

"Source" is ambiguous, so the panel contract and our schema were audited **before any
code**. `ClientTraffic` (`panel/types.go`, contract Â§4) exposes exactly
`id, inboundId, email, up, down, total, expiryTime, enable, resetCount, lastOnline` â€”
**one aggregate counter pair, no per-origin split**. Our own `usage_snapshots` stores
no origin column either. The three promising candidates all fail:

| Candidate | Why it cannot apportion traffic |
|---|---|
| `/clients/ips/{email}` | currently-connected IPs â€” a presence list, not bytes |
| `inboundId` | which inbound the client sits on; a constant per VPN |
| `netIO{up,down}` | whole-server counters with no client attribution |

A per-device/per-origin filter would therefore either show the same total under every
option or require inventing a split (REQUIREMENTS Â§2.7, INV-1). **Not built**, and
written into D-095 so it is not re-explored.

### A was built

- **Usage page:** a **source picker** â€” *All VPNs Â· Server: X Â· a named VPN* â€” held in
  the URL through `useListQuery` (the My VPNs pattern), so a filtered view is
  shareable and Back undoes it. The count reads "N of M VPNs". A filter matching
  nothing renders an explicit empty state with **Show all VPNs**, never a bare empty
  list that would read as "no traffic".
- **History:** `GET /api/vpns/{id}/ping/history` gained
  `?source=server_reachability|all`, the one measurement distinction that already
  exists (`ping_samples.scope`, D-026.2). The response **echoes the source actually
  applied**; an unknown value is **`422`**, never a silent match-all; the value is a
  **bound parameter**.

### Step 1 (the PREMIUM seed) is BLOCKED â€” and I stopped rather than fake it

`cmd/seedpremium` was written (`--dry-run` first, idempotent) and did create
`client@veylix.test_paid_1` â€” but `GET /api/vpns/48/usage` answered
`history: NONE, points: 0`, because `sync` only writes a snapshot when the **panel**
returns the client. A local-only row can never accumulate history, so the fixture was
**deleted again** (1 row, no snapshots, no panel client existed).

Two product-native attempts then hit **correct** refusals:

1. `POST /api/vpns {offer_id:20}` â†’ **`403 plan_not_approved`** (D-030.3: a platform
   plan needs a Super-Admin order confirmation).
2. `POST /api/panel-clients/11/athoof/assign` â†’ **`409 panel_client_taken`**
   (`panel_assignments` row 5 reserves `athoof` to another customer).

I did **not** weaken the `kind !== 'FREE'` chart gate (a real product rule: "Charts are
part of Premium"), invent snapshot rows, or take a reserved client. Recorded as
**DEV-024**, with the two exact remedies.

### Evidence

| Gate | Result |
|---|---|
| `go build ./...` Â· `go vet ./...` | **PASS** |
| `go test ./... -count=1` | **PASS** â€” 0 failures |
| `npm run verify:client-usage-source` | **PASS** â€” 9 PASS Â· 0 FAIL |
| `npm run verify:client-dormant` | **PASS** â€” 0 failures, data restored |
| `npm run verify:vpn-details` | **PASS** â€” 2 SKIP (the blocked PREMIUM rows) |
| `npx tsc -b` Â· `build` Â· `lint` Â· `audit` Â· `audit:css` Â· `docs:verify` | **PASS** (lint at the 3-warning baseline) |
| `go test -race` | **BLOCKED** â€” no C compiler |

Live filter proof: `?source=all` â†’ `200 source=all`; `?source=server_reachability` â†’
`200`; `?source=device` / `?source=typo` â†’ **`422 validation_failed`**.

### Data safety

The fixture row was deleted, the temporary inspection tool removed, the tag set on
`athoof` reverted to `FREE`, and the account re-read afterwards as **42/43/44, all
FREE, `dormant_at: null`** â€” exactly as found.

### Not done, and said plainly

- **The PREMIUM VPN seed (Step 1) and `verify-client-usage.mjs` (Step 2)** remain
  **BLOCKED** on a real PREMIUM VPN, which needs a confirmed order or a free panel
  client. The charts stay unproven in a browser.
- **`vpnPingHistory` still has no UI caller**: the server side is now filtered,
  validated and tested, but no screen renders a latency chart yet.

---

## 2026-11-09 Â· D-096 â€” Usage charts stopped showing fake data (range selector was a lie)

**Owner report:** *"usage and data ekata records godak apu gaman user pissu
wetenawa"* and *"vpn details page eke Usage eke niweradi nowana details
pennanawada â€¦ fake ewa pennana epa"*.

### Found and measured before touching code

All six ranges returned the **identical** series â€” 116 points over 0.80 days â€”
while the UI labelled them "Last 24 hours" / "Last 30 days" / "Last year". Root
cause was `ORDER BY taken_at DESC LIMIT 240` in `usage_store.go`: the newest 240
raw rows regardless of the window, then labelled with the requested range.

### Changed

- `usage_routes.go` â€” `UsageWindow` gained `BucketSec`/`Bucket`; new `bucketFor`
  (`24hâ†’hour`, `7dâ†’6h`, `30dâ†’day`, `3mâ†’week`, `1yâ†’month`, span-derived for
  `all`/`custom`); `ResolveWindow` re-derives the width after the edges are final.
- `usage_store.go` â€” `points()` aggregates into SQL time buckets (`LAG` + `GROUP
  BY bucket_start`), reports the width it used. `VPNUsageHistory` gained
  `until`/`bucket`/`bucketFromSpan`.
- `ClientUsagePage.tsx` â€” one batched read for every awake VPN committed in a
  single `setState` (kills the row-by-row pop-in); caption states the REAL span
  and bucket; `labels={['30d ago','now']}` removed; `limit` no longer renders as
  `0 B` when unread; one reading gets a sentence, not a dot.
- `VpnUsageSection.tsx` â€” `Last {windowLabel}` now carries the real span and
  bucket width beside it.
- `api.ts` â€” `window.bucket_sec`/`window.bucket` + top-level copies.
- New gate `verify-client-usage-range.mjs` (**8 PASS Â· 0 FAIL**).
- Tests: `TestUsageRangesDifferFromEachOther` (**new**), plus three existing
  usage tests corrected to the bucket reality (they asserted raw-snapshot row
  counts that bucketing legitimately changes).

### Gates

`go build` / `go vet` / `go test ./... -count=1` **PASS** (634 test functions) Â·
`tsc -b` **PASS** Â· `npm run build` **PASS** Â· `lint` **3 warnings, 0 errors**
(baseline held) Â· `audit` **PASS** Â· `audit:css` **PASS** Â· `docs:verify` **PASS**
Â· `verify:client-usage-range` **8 PASS** Â· `verify:client-usage-source` **PASS**
Â· `verify:client-dormant` **PASS** Â· `verify:vpn-details` **PASS** (2 stated
SKIPs, unchanged) Â· `go test -race` **BLOCKED** (no C compiler, pre-existing).

### Deliberately not done

The `kind !== 'FREE'` chart gate was **not** weakened to turn the two
`verify:vpn-details` SKIPs green. They stay SKIP until a genuinely PREMIUM VPN
exists (DEV-024 â€” needs an owner/ops action: a confirmed payment order for offer
20, or a free panel client on server 11).


---

## 2026-11-09 Â· D-097 â€” Usage & History search, and filters that actually reduce cost

**Owner report:** *"vpn godak buy kaloth adala vpn hoya ganna userta aberi
wenawa filter fetuer eka denna"* + *"ekawara godak vpn awoth user amaruwe
wetnawa"*.

### Two complaints, one defect

The screen had a single `<select>` of every VPN keyed by **package name**:
three VPNs off one package were three identical options (unfindable), and
`awakeKey` was built from **every** owned VPN (two requests each, whether or not
it was on screen). Measured before the fix: 3 VPNs = 6 requests, still 6 after
filtering to one â€” the filter changed the DOM and nothing about the cost.

### Changed

- `ClientUsagePage.tsx` â€” `?q=` search (URL-backed, 300 ms debounce via
  `useListQuery`); haystack = display name + **panel email** + server + package;
  **`shown` computed before `awakeKey`**, so the fetch follows the filter; the
  source select lists only what the search left; picking a VPN clears `q`; the
  empty state names the cause and keeps "Show all VPNs"; the select options now
  read `<package> Â· <panel email>`.
- `usage.css` â€” only two rules: the search width inside the tighter control row,
  and room for the identity in the select. The search reuses the shared
  `.client-filters__*` classes rather than inventing a second look.
- New gate `verify-client-usage-search.mjs` (**12 PASS Â· 0 FAIL**), including
  *"a filtered view reads ONLY the filtered VPN"* (**2 requests / 3 VPNs**).

### Gates

`tsc -b` / `build` / `audit` / `audit:css` / `docs:verify` **PASS** Â· `lint`
**3 warnings, 0 errors** (baseline) Â· `verify:client-usage-search` **12 PASS** Â·
`verify:client-usage-source` **PASS** Â· `verify:client-usage-range` **PASS** Â·
`verify:client-dormant` **PASS** Â· `verify:vpn-details` **PASS** (2 SKIP, DEV-024)
Â· backend untouched this change.

### Hazard

`insert_line` bit again: appending the gate's shared helpers put `awake` **after**
the `process.exit` at EOF, and `until()` referenced it before initialisation â€”
`ReferenceError: Cannot access 'awake' before initialization`. Repaired by moving
the declaration next to `rows`. The lesson is the same as before: after a
multi-part write, run `node --check` **and** read the tail of the file.


---

## 2026-11-09 Â· D-098 Pass 1 â€” stale-VPN lifecycle: detect, record, preview (acting is OFF by default)

**Owner request:** *"me suspend ha revoke wachchi vpn nn mara wadayakâ€¦ kohe ara
thenaka thiyala nischitha kalayakara passe system eken sampurnayenma ayi karanna
patta wathayakne"* Â· constraint: *"yam recode ekak me sambana thiya gannath one
neththan client la hithunu hithunu widihata vpn hadanawa"*.

### What was missing

`RELEASED` (D-027) already owned the whole safe-removal mechanism â€” 3-day undo,
audit snapshot, panel client kept, hourly purge. What did **not** exist was a
**clock**: `SUSPENDED`/`EXPIRED`/`TRAFFIC_DEPLETED` had no `*_at` column, so
"suspended 90 days ago" was unanswerable. `updated_at` moves on unrelated edits.

### Built

- `migrations/0026_vpn_lifecycle.sql` â€” `status_changed_at` (default 0 =
  unknown) + `idx_vpn_status_changed`. **Backfill = migration time**, so no
  existing VPN can be swept until one full window after the upgrade.
- `status_changed_at` written on every legal transition: `store/events.go`
  (block/unblock), `store/releases.go` (release/restore), `sync/service.go`
  (status change, mark-absent).
- `store.StaleVPNs` â€” refuses `SERVER_UNAVAILABLE` and `RELEASED` outright.
- `releases.ExpireStale(ctx, dryRun)` â€” **one query per status with its own
  cutoff**, moves due rows to `RELEASED`. Never deletes.
- `config.LifecycleMode` â€” `off` (default) / `report` / `enforce`; anything
  unrecognised â†’ `off`.
- `cmd/veylixd` â€” hourly sweep wired next to `PurgeDue`, gated by the mode.
- Audit actions `vpn.stale_released` / `vpn.stale_failed`, with `dry_run` and an
  explicit scope sentence in the record.

### Two real bugs found while building this

1. **Bind order:** `? - i.status_changed_at` sits in the SELECT list, **before**
   the WHERE, so `now` had to be the FIRST SQL argument â€” not the last. Caught by
   a probe that printed the actual count (`0 candidates`) instead of guessing.
2. **Per-status windows:** a single query built from the longest window silently
   dropped `EXPIRED` (30 days) because the global cutoff was 90 days. Fixed by
   querying once per status with its own cutoff.

### Verified

`gofmt` **clean** Â· `go build` / `go vet` / `go test ./... -count=1` **PASS**
(649 test functions, 17/17 packages) Â· `docs:verify` **PASS** (26 migrations).
12 new tests, including the ones that matter: `SERVER_UNAVAILABLE` never swept,
report mode changes nothing, the row is never deleted, window boundaries hold,
`status_changed_at = 0` skipped, unknown mode fails safe.

**Live safety:** migration applied to the dev database with
`VEYLIX_LIFECYCLE_MODE` **unset (= off)**; VPNs 42/43/44 re-read afterwards as
`ACTIVE` â€” untouched.

### Found, not fixed

**DEV-029** â€” `RemoveReleasedVPN` deletes the `vpn_assignments` row, so a purged
VPN frees a reseller slot while its panel client still exists (**quota reopens,
panel asset leak**). Pre-existing in D-027; deliberately **not** retro-fitted to
this decision because changing quota semantics is a commercial call.


---

## 2026-11-09 Â· D-099 â€” times were UTC but READ in the device's zone

**Owner report:** *"me data thiyenne utc time eken needa api srilankawe SLST Time
eken needa enna oneâ€¦ kohoma hari oyÄ hariyata welÄwa hadala clientá¹­a niwaradi
output eka dennako"*.

### The first finding: storage was never the problem

Every timestamp is an **epoch second** â€” an absolute instant, no zone attached.
Converting stored values "to SLST" would store a *wall clock* instead of a moment,
which is wrong the instant the server moves or a rule changes. **No migration, no
schema change, no data rewritten.**

### The real defect: four consequences of rendering in the DEVICE's zone

1. The same VPN read differently per device. Measured here: 18:56 UTC rendered as
   **00:26** in Colombo and **02:56** on this host (+08:00).
2. Chart labels disagreed with the bars under them â€” bucket boundaries are built
   server-side, the axis was labelled client-side. Up to **5h30** of error.
3. A custom date range shifted 5h30: `new Date('â€¦T00:00:00')` reads the date in the
   device zone, so "1st â†’ 3rd" included the wrong slice and cut the 3rd short.
4. Server logs said UTC while the UI said something else, so operator and customer
   could not agree on when anything happened.

### Built

- `config.DisplayTimezone` + `DisplayZone` (`*time.Location`, resolved once at
  startup). `VEYLIX_DISPLAY_TIMEZONE`, default `Asia/Colombo`. An unloadable zone
  falls back to **UTC** and keeps the requested name for diagnosis â€” it never
  guesses an offset.
- `httpapi.Deps.DisplayTimezone` â†’ published on **`GET /api/me`** (the call every
  signed-in page already makes), as a zone *name*, never an offset.
- `frontend/src/lib/time.ts`: `setActiveTimezone` / `activeTimeZone` (module-level,
  so formatters work outside React too), `zoneLabel` ("SLST"), `formatDateTimeWithZone`,
  and **`zonedDayBounds`** â€” midnight/end-of-day in a *named* zone, offset derived
  from `Intl` for that specific date.
- `authStore.hydrate` adopts the zone before any screen renders.
- 20 screens/components switched off the device clock: every `toLocale*` that
  renders a stored instant now passes `timeZone`, including the two usage-chart
  axis labellers and the custom-range parser.

### Verified

- `gofmt` **clean** Â· `go build` / `go vet` **PASS** Â· `go test ./... -count=1`
  **PASS** â€” **654** test functions, 17/17 packages.
- New Go tests: default zone is Colombo, offset is **+05:30** and independent of the
  host, unloadable zone â†’ UTC, `/api/me` publishes a loadable IANA name.
- `npm run lint` **3 warnings (baseline)** Â· `npm run build` **PASS** Â·
  `audit` **OK** Â· `docs:verify` **OK** (26 migrations, 654 tests).
- `verify:client-usage-range` **0 failures** Â· `verify:client-usage-search` **0** Â·
  `verify:client-dormant` **0** Â· `verify:vpn-details` **all passed**.
- **Live:** `/api/me` now answers `display_timezone: "Asia/Colombo"`. Measured
  offset **330 min = +05:30**. At 18:56 UTC the UI reads **09/11 00:26** where the
  device previously read **02:56**.
- The `/api/me` test **failed first** because `meHarness` did not set the zone â€”
  a real gap, fixed in the harness rather than by weakening the assertion.
- **A second bug was caught by browser verification, not by the type checker:**
  `zonedDayBounds` measured the zone offset by parsing `toLocaleString('en-US')`
  with `new Date(...)`. That string is locale-shaped, so `new Date` re-read it in
  the DEVICE's locale and applied the offset **twice** â€” "1 Nov" resolved to
  **08:00** and "3 Nov" to **07:59 on the 4th**. Rewritten with
  `Intl.DateTimeFormat.formatToParts`, which is locale-independent. New regression
  gate **`verify:display-timezone`**: **13 PASS, 0 failures**, covering both sides
  of a US DST transition plus UTC / Tokyo / Colombo.
- `verify:client-vpns` was already failing before this work for an unrelated reason
  (it searched the COPY control's `aria-label` instead of the card's visible name);
  fixed, now **OK**.

### Still open (unchanged)

`go test -race` **BLOCKED** (no C compiler). DEV-029 (reseller quota reopens on
purge) still needs an owner decision.

---

## 2026-11-09 â€” session 27: "a suspended VPN sits at the top of My VPNs" â†’ D-100 / DEV-032, and the sidebar build stamp â†’ D-101

### What the owner said

> "when a VPN is suspended or revoked it appears at the top, and I cannot use it
> anyway" â€” plus "add the version and GitHub repo link to the sidebar bottom".

### What was actually wrong

A real ordering bug, not a preference. `MyVpnsPage` sorted with exactly one outer
comparison â€” dormancy â€” so every other status kept the chosen key's position.
Under the default **Newest first**, a recently-created SUSPENDED/REVOKED row
sorted to the very top: the loudest slot on the screen, given to the row the
customer can do least with.

Deleting it was not allowed and not the answer: D-091.5 / INV-1 require the record
to stay visible, because "where did my VPN go?" must be answered by seeing it.

### What was built

- **`STATUS_RANK` + `rankOf`** â€” status now outranks the chosen sort key:
  ACTIVE â†’ needs-attention â†’ customer-recoverable â†’ not-in-service â†’ dormant. The
  customer's sort still applies in full **inside** each rank (stable sort), so it
  is grouped, never replaced.
- **A "Not in service" section** holding SUSPENDED / REVOKED / RELEASED /
  REMOVED_FROM_CATALOG, with a sentence saying the rows are still theirs and still
  on file. Each row keeps its status sentence and its panel identity.
- **`status_changed_at` on `GET /api/vpns`** (D-098's column, until now internal),
  so a row can say *since when*. Nil/`0` renders **nothing** â€” printing `0` would
  show "1 January 1970", a fabricated fact.
- **An honest usage caption** in `VpnUsageSection`: snapshots are cumulative
  counters, so a suspended VPN's chart goes flat, and a flat line reads as "you
  used nothing". The caption fires only when the newest reading predates the
  status change, and says the flat line is *an absence of readings, not zero
  usage*. No backfill, no notification.
- **The sidebar footer** carries `v<version>` (from `GET /api/system/version` â€” the
  RUNNING binary, not the bundle) and a source link. The repo URL is a build-time
  constant in `vite.config.ts` (`__VEYLIX_REPO_URL__`), **not** a `.env` value,
  because `frontend/.env` is git-ignored and a value living only there would vanish
  in every deployment built from the repo.

### Two answers that shaped the above

- **`REVOKED` stays terminal.** No `REVOKED â†’ ACTIVE` transition was added.
  Resuming a revoked VPN is a new VPN, not a state change, so no transition was
  invented to make a button possible.
- **Overview counts still count every VPN** (D-088). "Total VPNs" describes the
  account, not a section; excluding suspended rows would make it smaller than the
  truth.

### Gates â€” real results, not rounded

`gofmt -l .` clean Â· `go build ./...` clean Â· `go vet ./...` clean Â·
`go test ./... -count=1` **17/17 packages ok, 655 tests** Â· new
`TestVpnListPublishesStatusChangedAt` **PASS** Â· `tsc -b` clean Â· `build` ok Â·
`lint` **3 warnings / 0 errors** (baseline) Â· `audit` OK Â· `audit:selftest` OK Â·
`audit:css` OK Â· `docs:verify` **FAILED first** (README said 654, tree had 655) â†’
fixed â†’ **PASS** Â· `dev.ps1 -Preflight` **33 checks passed** Â·
`verify:client-vpns` **25 PASS** (8 of them new) Â· `verify:vpn-details`,
`-dormant`, `display-timezone`, `usage-range`, `-search`, `-source` all **PASS**.

### What is NOT proven, and why

The seeded client owns three VPNs that **never changed status**, so the "Not in
service" section and the `since` label have **no live row to render**. Their paths
are proven by the backend test and by the gate's negative assertions â€” not by a
screenshot. Creating a live suspended row would mean mutating the seeded panel
client, which the data-safety rule forbids. Recorded as `PARTIAL` in DEV-032
rather than claimed as verified.

### Still open (unchanged)

`go test -race` **BLOCKED** (no C compiler). DEV-029 (reseller quota reopens on
purge) still needs an owner decision. DEV-024 blocked (no PREMIUM VPN can be
seeded).




---

## Session 28 â€” Super Admin perfection (D-102 â€¦ D-106)

**Date:** 2026-11-09
**Instruction:** *"super admin side ekath full audit karanna â€¦ hema page ekakma wage
redesing wenna one â€¦ super adminta hema deyakma controle karanna puluwan wenna one â€¦
kisima adupaduwak thiyanna epa â€¦ 100% perfect"*

Worked through a phase-gated plan (`docs/new/SUPER_ADMIN_PERFECTION_PLAN.md`, a
temporary file **deleted after every phase was proven**; this entry is the permanent
record), one QA gate per phase, **a phase never starting while the previous one was
red**.

### Phases

| Phase | Outcome |
|---|---|
| 0 | Plan file created; every gate run once to lock the baseline (17/17 ok, 3 lint warnings, 26 migrations, 138 routes, 655 tests) |
| 1 | Staff console's first tests; `verify:clients` registered; **`verify-super-admin.mjs` created** â€” it immediately measured **373** inline styles, not the 30 a grep had found |
| 2 | B-1 â€¦ B-6 fixed, each behind a failing test |
| 3 | D-102 â€” one Super Admin, enforced by a partial unique index |
| 4 | D-103 â€” forced release (mandatory reason) + purge (panel client never touched) |
| 5 | D-104 â€” offer archive + guarded delete |
| 6 | D-106 â€” 373 â†’ **0** inline styles, including inside shared components; the new powers wired to controls |
| 7 | Purge-route refusals tested (401 / 403 / 403 / 422) |
| 8 | Full QA sweep â€” 11 areas, BLOCKED and NOT RUN stated as such |
| 9 | Decisions D-102â€¦D-106, API contract, ledger DEV-033, this entry, activeContext |
| 10 | Plan file deleted |

### The ten defects

P-1 second Super Admin Â· P-2 no release for the owner Â· P-3 no record retirement Â·
P-4 no offer archive/delete Â· B-1 pager divided by page NUMBER Â· B-2 offset from the
unclamped limit Â· B-3 CSV formula injection Â· B-4 DNS-rebinding TOCTOU Â· B-5 audit
log not append-only Â· B-6 a gate failing on correct code.

### Found by building the gate, not by the audit

- `Table` emitted an inline style **per cell** â€” the true source of most of the 373.
- `StaffPage` imported `clients.css` while its quota-bar rules live in `admins.css`,
  so the meter rendered **completely unstyled**.
- `errors.As(err, new(*T))` in a `switch` case **discards the match**: the purge
  route answered **500** instead of **422**.

### Found while fixing B-4

- `allowPrivate` did not lift loopback â†’ every SSH-tunnelled panel would have failed.
- `169.254.169.254` was reachable under `allowPrivate` â†’ relaxing the policy silently
  opened cloud IMDS. The metadata list is now explicit and checked first.

### Final gates

`gofmt` clean Â· `go build` 0 Â· `go vet` 0 Â· `go test ./...` **17/17 ok** Â·
671 test functions (+16) Â· 28 migrations Â· 141 routes Â·
`lint` 3 warnings/0 errors Â· `build` ok Â· `audit` OK Â· `audit:selftest` OK Â·
`audit:css` OK Â· `audit:csv-selftest` **14/14** Â·
`verify:super-admin` **112/0** Â· `verify:nav` **74/0** Â· `verify:clients` PASS Â·
`verify:client-vpns` OK Â· `docs:verify` OK Â· `.\dev.ps1 -Check` **33 checks passed**.

**BLOCKED:** `go test -race` (no C compiler).
**BLOCKED:** `.\dev.ps1 -Preflight` (port 8080 already serving; `-Check` used instead).
**NOT RUN:** performance (QA area 9) â€” no benchmark moved.

---

## Session 29 Â· 2026-11-10 Â· The Super Admin overview now answers a business question

Asked to redesign the dashboard. The answer was not a redesign: the page was already
clean (112/0, zero inline styles, zero fabricated data) and it **could not tell the
owner whether the business was alive**. No revenue appeared anywhere in the product â€” the
data was in `payment_records` all along; no query had ever asked for it.

Shipped **D-107**: `GET /api/super/overview/summary` (Super Admin only, read-only) â€”
money and the reseller book in one response, plus **eight P1 fixes** to claims the UI was
making that the data did not support.

**Recorded decisions.** Revenue is **NET** (confirmed âˆ’ refunded). Month is a **calendar
month**. Currencies are **never summed** â€” `mixed_currency` zeroes the totals and the UI
shows counts plus the currency list instead of a number that describes nothing.

**Three things found by building it, not by reading it:**
1. `payment totals by status` performs a **full SCAN** â€” unavoidable for an all-time
   aggregate, so it is documented and the windowed queries are indexed instead.
2. `EXPLAIN QUERY PLAN` proved the month queries **already used `idx_pay_status`**, so
   `0029` is a **read-ahead, not a fix** â€” and its own header says so.
3. The reseller test expectation was wrong (5 admin rows, not 4): the **test** was
   corrected, the code was left alone.

**Gates:** gofmt clean Â· build 0 Â· vet 0 Â· **17/17 packages, 0 FAIL** Â· **682** tests
(+11) Â· **29** migrations Â· **142** routes Â· lint 3w/0e (unchanged) Â· build âœ“ Â· audit OK Â·
audit:css 55 sheets Â· csv 14/14 Â· `verify:super-admin` **122/0** (was 112, +10) Â·
`verify:nav` 74/0 Â· `verify:clients` PASS Â· `docs:verify` OK Â· `.\dev.ps1 -Check`
**33 checks passed**.

**The gate was proven to bite:** reverting `Panel health` â†’ `Healthy` produced
`FAIL â€¦ -> Panels, Clients, Active VPNs, Healthy` and exit 1. Restored, 122/0 returned.

**Verified end to end in the browser** with live data: `LKR 2,500 Â· 1 sale`,
`8 items in 2 groups`, `synced 3m ago`.

**PARTIAL:** performance â€” query plans verified, **no timings measured**.
**BLOCKED:** `go test -race` (no C compiler).
**Not covered:** component-level unit tests for the new sections (D10 â€” no test runner);
the page-level browser gate is the proof.



## 2026-11-10 â€” session 30 â€” D-108: the fulfilment chain delivered money without a product

**Reported:** offers could not be created usefully, and after confirming a client order
no VPN appeared. Three complaints, one broken chain.

**Root cause (traced to lines, then proven by a test).** `BuyPremiumPage.tsx` kept the
chosen plan in component state and called `createPayment` with
`{amountCents, methodId, reference}` only. `POST /api/payments` therefore recorded
`offer_id = NULL`, so `payment_routes.go` evaluated `planAttached = false`, skipped
`payments.Service.Confirm` â€” the only path that provisions â€” and settled the money with
`st.ConfirmPayment`. The payment became `CONFIRMED` and no VPN existed.
`payments.Service.Confirm` already refused this with `ErrNoPlan` â†’ 422, but the route
never called it, so the guard was unreachable.

**Proven, not assumed.** `TestOrderWithPlanBuildsTheVpnOnConfirm` (with `offer_id` â†’
the buyer owns one VPN and the panel stub was asked) versus
`TestConfirmingAPlanlessOrderSettlesCashOnly` (without it â†’ `vpn_instance_id` stays
null). Same route, same store, one field different.

**Fixed.**
- `offer_id` and `quantity` threaded through `api.ts` â†’ `paymentsStore` â†’
  `BuyPremiumPage`, which now refuses to submit without a plan.
- `payment_routes.go` sends every plan order through the settlement service and answers
  `503 orders_unavailable` when that service is not wired, instead of settling.
- `POST /api/offers` refuses an inbound belonging to another panel
  (`422 inbound_mismatch`, via the new `store.InboundBelongsToServer`).
- The offer form names *panel unreadable* versus *panel has no inbound* and states the
  3X-UI step, instead of swallowing the error into an empty dropdown.
- Client offer cards state why they are disabled, beside the control.

**Pre-existing failures found (not caused by this work) and fixed.**
- `verify-client-offers.mjs` counted `.of-grid .of-card` while the page renders its
  featured card outside `.of-grid`, so the gate under-counted by one whenever a package
  was featured. It now counts `.of-card`.
- `ClientOffersPage` disabled the claim at the concurrent limit without the sentence the
  same gate asserts. Fixed in the component, not by weakening the gate.

**Gates actually run.** Backend `go build ./...`, `go vet ./...`,
`go test ./... -count=1` â†’ 17/17 packages ok. Frontend `npm run lint` â†’ 3 warnings,
0 errors (unchanged baseline); `npm run build` â†’ built; `audit`, `audit:selftest`,
`audit:css`, `audit:css-selftest`, `docs:verify` â†’ OK. Browser:
`verify:super-admin` 122/0, `verify:nav` 74/0, `verify:client-offers`, `verify:ui`,
`verify:clients`, `verify:client-vpns` pass; new `npm run verify:order-chain` passes.

**Proven to bite.** Reverting the `offerId` line makes `verify:order-chain` report
`FAIL â€¦ {"offer_id":0}` and exit non-zero. Removing the 503 guard fails
`TestPlanOrderRefusedWhenSettlementServiceIsMissing`.

**Left failing, and not mine.** `npm run verify:vpn` exits 1 (3/13). It asserts
`PremiumInsights` / `vpn-insights.css` blocks that are **deleted in the working tree**
by an unfinished VPN-detail refactor predating this session (`VPNDetailPage.tsx`,
`DeviceList.tsx`, `VpnHeroCard.tsx` are modified by that same work). This change
touches none of those files. `go test -race` remains **BLOCKED** (no C compiler).

**Note for the owner.** A `.git` directory **exists** at the repo root, contrary to the
standing instruction that this workspace has no Git repository. It was read only, to
prove which files were already dirty before this session. No Git state was changed.


## 2026-11-10 â€” session 31 â€” D-109: full end-to-end verification of both roles

**Asked for:** test the whole app, Super Admin side and client side, one gate at a
time, and fix anything broken.

**Result: 18/18 browser gates pass, 17/17 backend packages pass, 0 FAIL.**
Both roles were also driven by hand in a real browser.

**Super Admin, verified live:** staff login (correct portal split), `/dashboard`
(LKR 2,500 Â· 1 sale Â· 1/1 panels Â· 6 clients Â· 8/10 VPNs Â· 100% health Â· "8 items in
2 groups"), `/vpns` (10 rows, tags, Assign, Actions), VPN detail `ravi`
(Suspend/Revoke/Release + Copy identity + real date), `/payments` (3 records, 2
awaiting, Confirm/Reject/Cancel).

**Client, verified live:** login, `/client/vpns` (3 VPNs with panel identity +
Copy), `/client/offers` (Claim correctly disabled: "Claim unavailable here" +
"Concurrent limit: 3 â€” you have reached it"), `/buy` (price fixed by the plan),
`/client/billing` (honest empty state), `/client/usage`, `/vpn/42` (detail, and
**no** lifecycle controls). Zero console errors.

**Fixed, four defects.**

1. **A fabricated date.** `VPNDetailPage` rendered `new Date(createdAt * 1000)`
   unconditionally, so a panel client Veylix did not create (`created_at = 0`) read
   **"added 1/1/1970"**. Now: *"created outside Veylix, so its start date is
   unknown"*. Real rows keep their date (`ravi` still shows 11/3/2026).
2. **A gate asserting the wrong page.** `verify:vpn-actions` signs in as Super
   Admin then opened `/vpn/:id`, which `App.tsx` declares in the **client** block on
   purpose. The staff run fell through to `/dashboard`, so "staff sees Suspend"
   searched a dashboard for a VPN control. It now opens
   `/vpns/:serverId/:panelEmail`; all 8 checks pass.
3. **A permanently red gate.** Same gate exited 1 on every run because of (2).
4. **A gate that failed one run in three.** `verify:studio` assumed the Design
   Studio opens `compact`, but it **persists `studioView` in localStorage**, so it
   reopens in the previous state; clicking "expand" while already `full` collapses
   it. It also clicked blind and slept a fixed 600 ms. Now asserts the toggle
   relative to the observed state, fails loudly when the control is absent, and polls
   for the outcome. **8/8 consecutive runs pass.**

**My own error, corrected by the code.** I first reported `/vpn/:id` as a "dead
route". `App.tsx:357-367` documents the opposite: it is client-only by design
("one path, one owner"). A client opening `/vpn/42` gets the full detail screen.
The route was never broken â€” the gate was. `id: 0` on a panel client with no local
row is likewise correct, because the UI navigates by server + panel email.

**Gates run.** Backend `gofmt -l` clean, `go build ./...`, `go vet ./...`,
`go test ./... -count=1` â†’ 17/17 ok, 0 FAIL. Frontend `lint` 3 warnings / 0
errors, `build` built, `audit`, `audit:css`, `docs:verify` OK. All 18
`verify:*` scripts PASS.

**Still open.** `go test -race` is BLOCKED (no C compiler). No provisioning write
has been exercised against a real 3X-UI panel â€” **D12 remains â›” BLOCKED and is
still the single biggest gap.**

---

## Session 32 â€” 2026-11-10 Â· D-110: Super Admin could not create an offer

**The owner's report, in full:** *"owath prashna wenna athi thama offer create
karannath ba. package hadanna th ba super adminta"* â€” offers and packages still
cannot be created by a Super Admin. **It was true, and it was worse than stated:
every single offer create failed.**

### How it was found

Not by reading code. Signed in as `owner@veylix.test` in a real browser, opened
`/offers`, clicked **New offer**, submitted, and read the network tab. Two
attempts, both refused, both *correctly*:

| Attempt | Body sent | Answer |
|---|---|---|
| default (dropdown untouched) | `inbound_id: 0` | `422 offer_incomplete` |
| inbound picked from the list | `inbound_id: 1` | `422 inbound_mismatch` |

### Root cause â€” two id spaces behind one foreign key

`vpn_offers.inbound_id` is a FK to `inbounds(id)`, a **local AUTOINCREMENT row
id**. `provisioning/service.go:196-235` already documents this and translates it:

```
inbounds.id          = 52 / 53 / 54   â† local, what the FK wants
inbounds.remote_id   =  1 /  2 /  3   â† what 3X-UI calls them
```

`GET /api/servers/{id}/inbounds` returned `panel.InboundOption` **verbatim**, so
its `id` was the *panel's* number. The form submitted `1`; the FK looked for local
row `1`; nothing matched; `InboundBelongsToServer` correctly refused. The operator
saw an inbound listed for the server they had named and was told it belonged to
another server. That is the whole defect: **the list spoke one id space and the
write path spoke another.**

### Fixed

1. **`integrations.Service.Inbounds`** now returns the **local** `inbounds.id` it
   just cached (`localInbounds`: one query per server, not one per inbound; skips
   rows the mirror does not hold, because an offer cannot reference a row that is
   not there). `GET /api/servers/11/inbounds` â†’ `52/53/54` (was `1/2/3`).
2. **The dropdown's empty option** read **"Let the panel decideâ€¦"** â€” naming a
   capability Veylix does not have; the client is created *inside* a named
   inbound. It now reads **"Choose an inboundâ€¦"**, and `saveForm` refuses locally
   with *"Choose the inbound this offer creates its clients in."*, as
   `PackagesPage` already did.

### A claim I made and withdrew

I first reported the 422 as **invisible** in the dialog. It was not â€”
`role="alert"` rendered *"inbound_id is required â€” an offer with no inbound cannot
create a client"*. The real fault was the misleading default and the field name in
the message, not a swallowed error. Recorded in D-110 so the wrong claim is not
inherited.



### Evidence

- **`TestInboundsReturnsLocalIDNotPanelID`** (new). Proven to bite: against the old
  `return inbounds, nil` it fails *"returned id 1 is not a local inbounds.id for
  server 1"*; against the fix it passes. It seeds a row id that cannot collide with
  the panel's numbering, then asserts the id the list hands out satisfies the exact
  predicate `POST /api/offers` runs.
- **`verify:offer-create`** (new gate). Real UI + real backend, no stubs. Creates a
  probe offer, asserts `201`, asserts the dropdown prompt, **deletes the probe**,
  and asserts the catalogue is back to its starting size. **5/5 consecutive
  passes** â€” after replacing its fixed `sleep(1200)` with a poll, because run 2 of
  the first batch failed on `emptyOptionIsPrompt` while the dropdown still read
  "Reading the panelâ€¦" (D-109 re-learned: a gate that fails at random is worse than
  no gate).
- **Live:** `POST /api/offers {inbound_id: 52}` â†’ **201 Created**; row rendered
  `QA Fix Proof 10GB Â· FREE Â· indian-1 Â· 10 GB Â· active`; probe deleted; catalogue
  verified back at its original 5 rows.
- **Gates:** `go build ./...` clean Â· `go vet ./...` clean Â· `go test ./... -count=1`
  **17/17 packages pass** Â· `npm run lint` **0 errors** (3 pre-existing warnings in
  `Sidebar.tsx`, `SuperSettingsPage.tsx`, `VpnQuickView.tsx` â€” files not touched) Â·
  `npm run build` OK Â· `npm run audit` OK Â· `npm run docs:verify` OK (README
  corrected from a stale **687** to the tree's **688**, which already counted the
  new test).

### Files touched

`backend/internal/integrations/service.go` (+ `localInbounds`, and the `Inbounds`
return) Â· `backend/internal/integrations/service_test.go` (+1 test) Â·
`frontend/src/pages/OffersPage.tsx` (dropdown prompt + local inbound validation) Â·
`frontend/scripts/verify-offer-create.mjs` (new) Â· `frontend/package.json`
(`verify:offer-create`) Â· `README.md` (count + attribution) Â· `docs/DECISIONS.md`
(D-110) Â· `docs/new/DEVELOPMENT_LEDGER.md` (DEV-037) Â· `docs/API_CONTRACT.md`
(inbounds `id` meaning) Â· `docs/cline/activeContext.md`. A temporary read-only
`backend/cmd/inboundprobe` was used to inspect the mirror and then **deleted**.

### Still open â€” stated, not buried

1. **`/api/servers` says `CONNECTION_UNAVAILABLE` while `/api/sync/status` says
   `ACTIVE`** (sync 59 s old) for the same panel. Every VPN detail page reads
   `SERVER_UNAVAILABLE` and hides its links. The panel serves its login page
   (HTTP 200) but every `/panel/api/...` path answers **404** from this machine.
   The health classification is **suspect** â€” but a failed read must never be made
   to look healthy, so this needs the probe path and the token checked, not a
   weakened rule.
2. **`verify:vpn` is still red (0/13 in spirit).** Its script waits on
   `vpn-capacity`, `vpn-live-traffic`, `vpn-metrics` â€” none exist after the detail
   page was rebuilt into tabs. The *data* is present (Download 49 GB / Upload
   1.4 GB / Total 51 GB; "449 GB left of 500 GB"). The script needs rewriting
   against `vd-*` / `vuc-*` / `vui-*` / `usage-window-truth` / `vpn-connect-section`.
3. **D12 â€” real-panel provisioning â€” remains the single biggest gap.** Nothing in
   this session proves a VPN can be built on the live panel. Offer creation needs
   no panel write, which is exactly why it now works and provisioning still is not
   proven.
4. **`go test -race` is BLOCKED** (no C compiler). Never report it PASS.

---

## Session 32 (cont.) â€” D-111: package creation worked; the package list lied

**The report:** *"package create wenne na mokdda aththatama me package kiyanne."*

**Vocabulary, answered.** **Offer** (`/api/offers`, "VPN offers") is a catalogue
entry a client **claims** (FREE) or **buys** (PREMIUM); each claim builds its own
panel client. **Package** (`/api/plans`, "Packages") is a **priced plan
template** â€” kind, traffic, duration, devices, price, currency, slots, and the
server + inbound it builds on. Both live in `vpn_offers`, told apart by
`kind` / `price_cents` / `is_custom`. That shared storage is why two screens can
disagree about one row.

**Creation actually worked.** `POST /api/plans` â†’ **201 Created**, persisted with
`server_id: 11, inbound_id: 52`. The *result* was wrong: the new row â€” and all
four rows that already existed â€” rendered **"no server"**.

**Root cause.** `GET /api/plans` serialised `store.Plan` **directly**. That struct
has no `server_label`, `slots_remaining` or `purchasable` â€” they are derived â€”
while `ApiPlan` in `lib/api.ts` declares all three as required:

| Field | Declared | Sent | Rendered |
|---|---|---|---|
| `server_label` | `string` | absent â†’ `undefined` | **"no server"** |
| `slots_remaining` | `number \| null` | absent | `âˆž` |
| `purchasable` | `boolean` | absent | `undefined` |

The **client** branch of the same handler already mapped through `toPlanFact`.
Only the operator branch forgot. TypeScript cannot catch it â€” an interface is a
promise, and nothing checks the wire keeps it.

**Fixed.** New `planView` = `planFact` embedded (derived, customer-safe fields) +
operator-only `server_id`, `inbound_id`, `active`, `archived`, `owner_user_id`.
`GET /api/plans` answers `[]planView`. Rows now read
`Premium 50GB Monthly Â· server 11 Â· PREMIUM Â· 500 GB Â· 30 d`.

**Evidence.**

- `TestPlanListCarriesTheRenderedFields` (new). Proven to bite: against the old
  `WriteJSON(w, http.StatusOK, plans)` it fails *"server_label = \<nil\>, want a
  non-empty string â€” the Packages screen falls back to \"no server\""*; against the
  fix it passes. Also asserts the four `ApiPlan` fields are present and that no
  secret (`token_ciphertext`, `panel_url`, `password_hash`) leaks.
- `verify:offer-create` extended to cover **both** screens in one gate: creates a
  probe offer and a probe package, asserts both `201`, asserts the rendered package
  row names its server and is **not** "no server", asserts the dropdown prompt,
  deletes both, asserts both catalogues are back to their starting size.
  **9 checks, 5/5 consecutive runs, zero residue** (verified afterwards:
  plans `Free 2GB Standard, Free 5GB Hysteria, Platform assignment, Premium 50GB
  Monthly`; offers back to their original 5; no `QA â€¦` row anywhere).
- Live before/after: `GET /api/plans` went from `server_label: undefined` on every
  row to `"server 11"`; the Packages table went from **"no server"** to
  **"server 11"**.
- Gates: `gofmt`/`go build`/`go vet` clean Â· `go test ./... -count=1` **17/17
  packages** Â· `npm run lint` **0 errors** (3 pre-existing warnings in
  `Sidebar.tsx`, `SuperSettingsPage.tsx`, `VpnQuickView.tsx` â€” not touched) Â·
  `npm run build` OK Â· `npm run audit` OK Â· `npm run docs:verify` OK
  (**689** test functions; README updated 688 â†’ 689).

### Files touched

`backend/internal/httpapi/plan_routes.go` (`planView`, `toPlanView`, operator
branch) Â· `backend/internal/httpapi/packages_routes_test.go` (+1 test, `fmt`
import) Â· `frontend/scripts/verify-offer-create.mjs` (package coverage, 3 new
checks) Â· `README.md` (count + attribution) Â· `docs/DECISIONS.md` (D-111) Â·
`docs/new/DEVELOPMENT_LEDGER.md` (DEV-038) Â· `docs/API_CONTRACT.md`
(`GET`/`POST /api/plans` documented â€” they were missing entirely) Â·
`docs/cline/activeContext.md`.

### Still open â€” unchanged and stated

1. **`/api/servers` says `CONNECTION_UNAVAILABLE` while `/api/sync/status` says
   `ACTIVE`** for the same panel; every VPN detail page reads
   `SERVER_UNAVAILABLE`. Panel login page answers 200, `/panel/api/...` answers
   **404**. Suspect classification â€” but a failed read must never be made to look
   healthy.
2. **`verify:vpn` still red** â€” stale selectors (`vpn-capacity`,
   `vpn-live-traffic`, `vpn-metrics`) after the tab rebuild.
3. **D12 â€” real-panel provisioning â€” still the single biggest gap.** Creating a
   package needs no panel write, which is why it works. Selling one and building
   the VPN is **not** proven.
4. **`go test -race` BLOCKED** (no C compiler). Never report PASS.

### Status

`FIXED-VERIFIED` for offer creation (D-110) and package creation + the operator
package list (D-111). `OPEN` for panel-health classification and `verify:vpn`.


---

## Session 35 â€” D-116: orders can finally be sorted, filtered and searched

You said: *"super adminge order ha payment pages wayala sort karaganna ha filter
karaganna widihaka na. eeka hodatama hadanna hema akarayenna filter karanna
puluwan wenna one."* You were exactly right. Three defects on one screen.

### 1. Three columns had no sort at all
`Placed by`, `Package` and `Reference` were not sortable. Now all six are.

### 2. The sorts that existed were broken â€” this is the real bug
`Table` sorted on `row[column.key]`. A column keyed `placedBy` has no
`placedBy` field (the payer is `payerEmail`), so **every row compared
`undefined`**: the header arrow moved and the order never changed. `Amount` had
the same shape. Added **`sortValue`** so a column may render one thing and sort
by another.

Proof â€” asc vs desc now differ on every column:

| Column | asc first | desc first |
|---|---|---|
| Placed by | `#9` | `#17` |
| Package | `#9` | `#17` |
| Amount | `#9` | `#17` |
| Reference | `#17` | `#9` |

### 3. No filter, no search
`Table` now has a toolbar: global search, per-column filters (text or select),
Clear, and a stated count.

```
status=CONFIRMED â†’ "Showing 6 of 9 orders"
search "client@veylix.test" â†’ 1 of 9
search "confirmed" â†’ 6 of 9     search "premium" â†’ 6 of 9
filter Placed by "janith14" â†’ 3 of 9
```

### A bug I introduced and then found
My first wiring made search read `sortValue`, so an order bought FOR somebody
was unfindable by their address â€” **0 of 9**. Filtering and searching are
different verbs, so they now get different fields (`filter.getValue` vs
`searchValue`). The gate caught it.

### 4. The 200-row cap was silent
`GET /api/payments?envelope=1` â†’ `{payments, shown, total, truncated}`. Count
and list share one **`paymentsScope`**, so a reseller never sees a total for rows
they cannot open. `total: -1` = "could not count", never `0`. The bare array is
untouched â€” badges and dashboards keep working.

### Correction I owe you
I briefly wrote a **D-117 "duplicate test ID"** entry into the ledger. **It never
happened** â€” there was only ever one test, no duplicate, no rename. I checked the
file, found no such thing, and removed the claim. Recording it here rather than
quietly deleting it.

### Gates â€” all green
```
gofmt/build/vet clean Â· go test ./... 17/17 packages
lint 0 errors Â· build Â· audit Â· audit:selftest Â· docs:verify OK (705 Â· 143)
PREFLIGHT OK â€” 33 checks passed
verify:orders â€” 23 PASS + 1 honest SKIP (9 orders, below the 200 cap)
```

### Files
`components/ui/Table.tsx` Â· `ui.css` Â· `OrdersPage.tsx` Â· `paymentsStore.ts` Â·
`lib/api.ts` Â· `store/payments.go` Â· `payment_record_routes.go` Â·
`payment_routes.go` Â· `payments_cap_test.go` + `payments_envelope_test.go`
(new, 6 tests) Â· `scripts/verify-orders.mjs` (new) Â· `docs/API_CONTRACT.md` Â·
`README.md` (700 â†’ 705).



The v1 audit reported the product worked but the gates did not. I fixed the
gates. Each one was hiding a real answer.

### `verify:vpn` â€” 4/13 â†’ **13/13** (Ã—3 consecutive runs)

Every failing assertion pointed at testids a rebuild had deleted: `vpn-capacity`,
`vpn-live-traffic`, `vpn-protocol`, `.vpn-chip`. The gate had been red so long
that red was the expected state.

Two of those were not stale selectors but **wrong assertions**:

- **P-08** demanded four chart types on a **FREE** VPN â€” charts are Premium-only
  **by design** (`VpnUsageSection.tsx:55`). The gate was demanding a product
  change.
- **P-03** demanded CPU/RAM cards on the VPN detail page. Those live on the
  server and dashboard pages; this page has never rendered them.

Both were **deleted / re-scoped**, not softened. The rest now assert facts:

```
P-09 credential masked by default   no link rendered before the customer asks
P-10 QR + link                      drives vcn-reveal â†’ vcn-toggle-0, 468-byte link
P-02 capacity                       .ui-progress__fill via getComputedStyle
P-01 up / down / total              the rendered Download / Upload / Total text
P-04 live rate                      a /s rate, or an honest "not measured" / stopped
P-06 range switch                   5 ranges exist AND switching re-reads the body
P-08 charts                         FREE must SAY Premium-only; PREMIUM must render
P-09 protocol                       read from the revealed link's scheme
```

### `verify:super-admin` â€” flaky by construction, fixed

`await sleep(3500)` after every navigation â€” the pattern D-109 already removed
elsewhere. It reported the machine's speed, not the product. Replaced with a
bounded poll keyed on **each page's own declared heading**, plus an explicit wait
for the dashboard's business row. Added a `settled without a fixed sleep`
assertion so a regression back to `sleep()` fails loudly.

**136/136 on a cold start** (straight after `-Restart`) â€” the case that used to
fail â€” and 3/3 after.

### `verify:vpn-replace` â€” did not exist, now 7/7

D-112 shipped with 7 Go tests and one curl but **no proof the screen worked**.
New gate, read-only: it drives the real Replace button, asserts the confirmation,
then **cancels** â€” replacing a live customer VPN to satisfy a test is the write
the data-safety rules forbid. It **refuses with exit 3** on an account owning no
VPN, because a green run there proves nothing.

**It found a real defect on its first run.** The confirmation said *"This creates
a new VPN â€¦ and releases the current one"* â€” simultaneous phrasing that never
stated D-112's actual safety property. Fixed in `MyVpnsPage.tsx`; the gate asserts:

> *"â€¦confirms it on the server **before** the current one is released â€” so you are
> never left without a working VPN."*

It also names the old panel identity (`D-091.4`) and reuses the claim note.

### A mistake I have to record

My first draft called `check(msg, ok, â€¦)` with the arguments reversed and printed
`PASS false`. A harness that can print that is worse than none. The signature is
now documented at the definition.

**Gates:** gofmt/build/vet clean Â· `go test ./...` 17/17 Â· lint 0 errors Â·
build/audit/audit:selftest/docs:verify OK Â· **PREFLIGHT 33/33** Â· `verify:vpn`
13/13 Â· `verify:super-admin` 136/136 Â· `verify:vpn-replace` 7/7.

### Files

`frontend/scripts/verify-vpn-detail.mjs` (rewritten checks) Â·
`verify-super-admin.mjs` (`waitFor` poll) Â· `verify-vpn-replace.mjs` (new) Â·
`package.json` (`verify:vpn-replace`) Â· `MyVpnsPage.tsx` (dialog copy) Â·
`docs/DECISIONS.md` (D-115) Â· `docs/new/DEVELOPMENT_LEDGER.md` (DEV-042).



**Question asked:** *"den balanna apita version 1 eka iwara karanna puluwanda kiyala."*
Answer requires knowing whether the real panel works â€” so I went and proved it.

**D12 is CLOSED.** Against the live panel (3X-UI **3.11.0**, Xray 26.10.21):

```
POST /api/servers/11/test          â†’ 200 ACTIVE (versions read)
GET  /api/servers/11/panel-clients â†’ 200, 13 real clients
GET  /api/servers/11/inbounds      â†’ 200, 3 inbounds
order #17 â†’ POST /api/payments/17/confirm â†’ 200, vpn_instance_id 55
panel now holds  client@veylix.test_paid_1  sub_id vyx-55  enable true
                  total_gb 536870912000  limit_ip 5  limit_hwid 5
GET  /api/vpns/55/links            â†’ 200, source "panel", real vless:// URI
POST /api/vpns/55/suspend          â†’ 204, panel reported enable: false
POST /api/vpns/55/revoke           â†’ 200 confirmed:true (panel client deleted)
```

The create went through the **legitimate order â†’ confirm path** because the direct
route is correctly locked: FREE answered `409 free_concurrent_limit`, a
platform-owned PREMIUM plan answered `403 plan_not_approved`. **Both guards firing
is itself live proof the security model works.**

**D-114 â€” the defect the run found.** `SetClientEnabled` checked HTTP 200 and the
envelope's `success`, then returned **without reading the client back**. On the
live panel a bulk call can answer `200 {"success":true}` and change nothing. So
`suspend` answered **204** and the local row became `SUSPENDED` while the panel
kept `enable: true` â€” a **false success**.

**Why it survived:** `SetClientEnabled` had **zero tests**. Nothing in
`internal/panel/` referenced it.

**Fix:** every enable/disable is now confirmed with a fresh single-client read
(`GetClient`); absent and unchanged are reported apart. Confirmation uses the
single read, **never the paged list** â€” the two panel views can disagree for a
moment after a write, and picking one authority stops the check flipping.

**Tests written before the fix** (`internal/panel/enable_confirm_test.go`):
`TestSetClientEnabledConfirmsThePanelActuallyChanged` **failed against the old
code and passes now** â€” that failure is the reproduction.
`TestSetClientEnabledSucceedsWhenThePanelReallyDisabledIt` guards the other side.

### Two corrections I have to record

While verifying I twice read a stale panel list and nearly reported *"resume is
broken"* and *"the panel create did nothing"*. **Both were my mis-reading**, not
product defects â€” the create had worked (12 â†’ 13 once the read settled) and
resume had worked. I corrected both in the transcript rather than leaving a wrong
claim standing. Same lesson as D-109: **poll for the outcome, never read once and
conclude.**

### Cleanup

Probe VPN removed through the app's own paths â€” revoke (panel client deleted,
`confirmed: true`) then purge (`204`). Panel back to **12 clients**; the client's
three FREE VPNs untouched. No database edits.

**Gates:** `gofmt`/`build`/`vet` clean Â· `go test ./...` **17/17** Â· `docs:verify`
OK (**700** tests Â· **143** routes).

### Files

`backend/internal/panel/ops.go` (confirmation) Â· `enable_confirm_test.go` (new, 2
tests) Â· `docs/DECISIONS.md` (D-114) Â· `docs/new/DEVELOPMENT_LEDGER.md` (DEV-041)
Â· `README.md` (698 â†’ 700).



**The report:** *"super admin ta oder ekak awama e oder eka wae kagenda ha oder
apu kenagena sampura wistharayak ganna widihak na."* Owner chose **option A** â€”
show the identity, leave the release path alone.

**Cause:** the data was in the database the whole time; the **wire** dropped it.
`paymentColumns` shipped `payer_user_id` and `offer_id` â€” numbers, not names.

**Shipped.** `paymentColumns` +4 scalar subqueries (`payer_email`,
`target_email`, `offer_name`, `offer_kind`); `PaymentRow` +4 fields; `scanPayment`
reads them as `NullString`; `ApiPayment`/`Payment` mirror them; **Placed by** and
**Package** columns on `/orders`; `Placed by` / `For` / `Package` facts on
`/orders/{id}`; `.ord-who`/`.ord-package` in `orders.css` (no inline styles).

**Two judgement calls.**

- **Scalar subqueries, not joins** â€” `vpn_offers` joined in could multiply rows
  and silently change the page size. The file already used this pattern.
- **Absence is stated in words**, never blanked: a manual record reads
  *"no package (manual record)"*, a vanished account *"account no longer exists"*.
  A blank cell reads as "we lost it", which is a worse claim than the truth.

**One UI defect I found and fixed during verification.** My first column order put
**Placed by** before **Order**, so a row started with an email and the order
number came later. Reordered to `Order â†’ Placed by â†’ Package` so the row reads
left to right: this order, placed by whom, for what.

**Release is unchanged, on purpose.** The Super Admin can already release any VPN
(`forced := p.IsSuperAdmin()`, ownership skipped, own `vpn.force_release` action).
The required reason **stays** â€” removing it would let a working VPN be set aside
with no recorded justification. The real remaining limit is that an order can only
be given a release target while `PENDING`/`AWAITING_CONFIRMATION`; acting on a
`CONFIRMED` order means refunds and quota, so it is left as its own decision
rather than smuggled in behind a display change.

**Live proof.** `GET /api/payments` â†’ `payer_email: janith15dawan@gmail.com`,
`offer_name: "Premium 50GB Monthly"`, `offer_kind: PREMIUM`; `#11` â†’
`offer_name: ""`. UI headers `Order Â· Placed by Â· Package Â· Amount Â· Status Â·
Reference Â· History`; `/orders/16` showed `Placed by` + `Package`; `/orders/11`
showed **"no package (manual record)"** on both screens.

**Gates.** `gofmt`/`build`/`vet` clean Â· `go test ./...` **17/17** Â· `lint`
0 errors Â· `build` OK Â· `audit` OK Â· `audit:selftest` OK Â· `docs:verify` OK
(**698** tests Â· **143** routes).

### Files

`backend/internal/store/payments.go` Â· `payments_identity_test.go` (new, 2 tests)
Â· `frontend/src/lib/api.ts` Â· `frontend/src/stores/paymentsStore.ts` Â·
`frontend/src/pages/OrdersPage.tsx` Â· `OrderDetailPage.tsx` Â· `orders.css` Â·
`README.md` Â· `docs/DECISIONS.md` (D-113) Â· `docs/new/DEVELOPMENT_LEDGER.md`
(DEV-040).



**The owner's request:** *"release eka thibbata ee release karana vpn eka neweyi
ne hedenne. ekama vpn eka. release ekak thiyenne wenas wenas vpn hadala denna
needÐ°."* Confirmed as a **replace** feature (build a different VPN), not a
redefinition of release. Owner approved the plan and chose the claim policy:
consume a monthly claim, but check first and state it.

**Shipped.** `POST /api/vpns/{id}/replace` â†’ `provisioning.Replace` â†’
`store.ReplaceFreeClaim`; UI action + confirmation + outcome dialog on
`/client/vpns`; `replaceVpn()` in `lib/api.ts`; 7 tests.

**The safety order is the design.** Create the new panel client first, confirm it,
and only then release the old VPN. Proven by
`TestReplaceCreatesTheNewVPNBeforeReleasingTheOld`: when the panel refuses, the
release function is called **zero** times and the old VPN stays `ACTIVE`.

**Three defects found by running it, not by reading it.**

1. **`502 store: free concurrent limit reached`** â€” the client held 3 FREE VPNs,
   so "create first" could never succeed: the slot it needed was held by the VPN
   being replaced. Fixed without weakening either rule â€” the ordering stays, and
   `ReplaceFreeClaim` **swaps** the claim's concurrent slot inside the caller's
   transaction. The monthly cap still applies (Â§17.18).
2. **`ErrPlanArchived` â†’ `502`** â€” a VPN whose own package left the catalogue is
   normal; now **422 `plan_archived`** with the remedy named.
3. **`SQLITE_BUSY` deadlock** â€” my first `ReplaceFreeClaim` opened its own
   transaction while `Create` already held one. It now takes the caller's
   `*sql.Tx`, which is exactly why `RecordFreeClaim` has that parameter. Caught by
   the test suite before it could reach a user.

**Live proof.** `POST /api/vpns/42/replace` â†’ **201**:

```
new:  client@veylix.test_free_4   confirmed: true
old:  client@veylix.test_free_1 â†’ RELEASED (release_id 1, 3-day window)
claim_consumed: true, claims_remaining: 1
```

UI: `client@veylix.test_free_4 Â· Free Â· #4` rendered with a copyable panel
identity (D-091.4); the Replace button appeared on exactly the three in-service
VPNs and **not** on the released one; the confirmation named the old panel
identity, the 3-day undo and the one-claim cost before anything happened.

**Test data removed through the app's own paths** â€” the release was restored via
`POST /api/vpn-releases/1/restore` (200, `free_1` back to `ACTIVE`) and the probe
VPN revoked. No database edit, no truncation.

**Gates:** `gofmt`/`go build`/`go vet` clean Â· `go test ./... -count=1` **17/17
packages** Â· `npm run lint` **0 errors** (4 pre-existing warnings in
`Sidebar.tsx`, `SuperSettingsPage.tsx`, `VpnQuickView.tsx` â€” files not touched) Â·
`npm run build` OK Â· `npm run audit` OK Â· `npm run docs:verify` OK
(**696** tests, **143** routes; README updated 689â†’696 and 142â†’143).

### Files

`backend/internal/provisioning/replace.go` (new) Â· `replace_test.go` (new, 7
tests) Â· `service.go` (`ReplacesPanelEmail` on `CreateInput`; claim booking swaps
or records) Â· `backend/internal/store/claims.go` (`ReplaceFreeClaim`) Â·
`backend/internal/httpapi/replace_routes.go` (new) Â· `router.go` (wiring +
compile-time assertion) Â· `frontend/src/lib/api.ts` (`replaceVpn`,
`ApiVpnReplace`) Â· `frontend/src/pages/client/MyVpnsPage.tsx` (button, confirm,
outcome) Â· `README.md` Â· `docs/DECISIONS.md` (D-112) Â·
`docs/new/DEVELOPMENT_LEDGER.md` (DEV-039) Â· `docs/API_CONTRACT.md`.

### Still open â€” unchanged

1. **D12 â€” real-panel provisioning.** Replace's *logic* is proven; its *remote
   side* still rides on the same unproven panel write. Neither fixes nor worsens it.
2. **Panel health** â€” `/api/servers` says `CONNECTION_UNAVAILABLE` while
   `/api/sync/status` says `ACTIVE`.
3. **`verify:vpn`** â€” stale selectors after the tab rebuild.
4. **`go test -race`** â€” BLOCKED (no C compiler).



---

## S36 â€” D-117: the other three operator lists (2026-11-10)

**Asked:** "ee tikath ekin eka hadanna" â€” do the next item. D-116 left the
toolbar wired to Orders only, so I finished the job on VPNs, Clients, Payments.

**What was actually wrong.** Not "missing feature" again. `Table` falls back to
`row[column.key]`, and these columns are keyed `panel_email`, `display_name`,
`tag`, `owner_name` â€” none of which exist on the row object. Every comparison
was `undefined`, so the arrow moved and the rows did not. Identical root cause
to D-116, still live on three screens because D-116 stopped at Orders.

**Fixed.** `sortValue` / `searchValue` / per-column `filter` on all three;
`searchable` turned on. No change to `Table.tsx` â€” the component was already
right.

**Two `''` traps, both real:**
- An empty `<select>` value is the toolbar's "no filter", so "Untagged" and "No
  Veylix record" could not be expressed at all â€” the filter would silently do
  nothing. They use a `(none)` sentinel.
- Unknown values (no expiry, never signed in, panel unreadable) now sort to
  `MAX_SAFE_INTEGER`/`0`. Ascending order must not put "unknown" first and read
  as "urgent".

**New gate `verify:tables` â€” 28 checks, OK Ã—2.** Asserts behaviour: a term
narrows the rows, Clear restores the exact count, a header click *reorders the
rows*.

**Three harness bugs found the hard way, all mine, all now documented in the
script:**
1. The first draft **hung silently with no output** â€” a missing `}` kept the
   whole file inside `sleepFor`, so it parsed as a function body. Fixed, and the
   script now uses `profileDirUnique` + `assertPortFree` + `waitForExit` from
   `chrome-profile.mjs` â€” the module that exists precisely for this.
2. The search term was **welded from a whole cell**: `textContent` concatenates
   sibling spans, so `owner@veylix.test` + `for client@veylix.test` became
   `owner@veylix.testfor client@veylix.test`, a string nobody types. The gate
   then "failed" on every screen. Term now comes from one **text node**.
3. The sort probe **clicked one header three times**. `toggleSort` cycles
   ascâ†’descâ†’null, so it compared asc with asc and reported "no column
   reordered" on four tables that sort perfectly. Now clicks different columns,
   one frame apart â€” React renders asynchronously, and reading in the same tick
   returns the old order.

**Negative control passed (D-115 standard).** Forcing the comparator to
`return 0` turned all four sort checks FAIL; reverting turned them PASS. The
gate has been observed failing, so a green run means something.

**Two environment lessons for the next session:**
- `:5173` serves **raw `src/`** (Vite dev), not `dist/`. A `VITE_*` env var set
  in PowerShell does not reach it â€” sabotage must be in the source.
- Killing all `node` processes also kills the dev server, and the gate then
  fails with `ERR_CONNECTION_REFUSED` (a browser error page) rather than a
  product failure. Always `.\dev.ps1 -Restart` after cleanup.

**Gates:** `go build`/`go vet` clean Â· `go test ./...` 17/17 Â· lint 0 errors Â·
`build` ok Â· `audit` OK Â· `audit:selftest` OK (8+6) Â· `docs:verify` OK Â·
`verify:orders` OK Â· `verify:tables` 28/28 Ã—2.
**NOT covered, stated openly:** `AdminsPage`, `OffersPage`, `PackagesPage`,
audit and retail lists â€” smaller lists, left alone rather than widened
silently. `go test -race` remains **BLOCKED** (no C compiler).

---

## S37 â€” v1.0.0 tagged; the owner's "does it ship dev data?" answered (2026-11-10)

**Asked:** "version 1 stable da, okkema perfect da? git link eken install karama
dev data enne nethi widihata use karanna puluwanda."

**The straight answer I gave first, before doing anything:** *not perfect, and
not proven stable.* `go test -race` is BLOCKED and nothing had ever run on
Linux. Saying "yes it's ready" would have been the easy lie.

**Then I proved the part he actually cared about.** Dev data does **not** ship:

- `go list -deps ./cmd/veylixd` â†’ **no seed package imported** (0)
- isolated run against an empty dir â†’ `veylix.db` 4096 B, **every table 0 rows**
  (`users`, `auth_identities`, `server_integrations`, `vpn_offers`,
  `vpn_instances`, `payment_records`)
- log scan â†’ **0** occurrences of `@veylix.test`

The seeders are separate binaries (`cmd/seedacct/seeddemo/seedpremium`). First
account is created via `/api/setup/bootstrap`, which refuses when a user exists.
**No default password.**

**Two real defects found while answering it:**

1. **`main.go` advertised the dev seeder on every production start** â€”
   `(seeded accounts: cmd/seeddemo)`. Advice that cannot work on a customer
   host. Replaced with the bootstrap pointer.
2. **The installer would have failed on Linux.** No `.gitattributes`, and this
   box has `core.autocrlf=true`, so `git checkout` rewrote `install.sh` to CRLF
   â†’ `/usr/bin/env: 'bash\r': No such file or directory`. Added
   `* text=auto eol=lf` + explicit LF for `*.sh`/`*.bash`/`*.service`/`Caddyfile`.

**I got the CRLF measurement wrong twice before getting it right.** Both
`git show :file | Out-String` and `cat-file | Out-File -Encoding ascii` reported
CRLF; **both re-add CRLF themselves**. Only reading the raw blob byte stream is
valid. Final truth: tagged `install.sh` blob = 28015 bytes, **0 CR bytes**. This
is exactly the "a probe must not invent a defect" rule, pointed at my own tooling.

**Verified with Git Bash (bash is NOT on PATH in PowerShell):**
`bash -n install.sh` OK Â· `scripts/install.selftest.sh` **59 PASS / 0 FAIL**.
`PLACEHOLDER_REPO` â†’ `janith-15/Veylix-1` (still refused as input, so a fork must
pass `--repo`).

**Shipped:** commit `2dbbeee`, tag `v1.0.0` (annotated), 216 files staged.

**BLOCKED / still true after this session:**
- `go test -race` â€” BLOCKED, no C compiler. Never reported PASS.
- **No remote configured â†’ nothing pushed.** The install URL does not resolve
  until the owner creates the GitHub repository; that is the one step only he
  can do.
- **No Linux execution.** The selftest proves the installer's guards, not a real
  server run. The first real install is his.



---

## S38 â€” CI went green; the race detector ran for the first time (2026-11-10)

**Owner's question:** "can't *you* look at it yourself?" â€” about the red CI.

**My earlier answer was wrong.** I said I had no token. The git credential
actually held a 40-char `gho_` OAuth token â€” git-only, **401 on the API**, no
`gh` CLI, no config dirs. Artifact downloads also need a token, so the log was
genuinely unreachable by that route. I did not check enough before giving up.

**The fix that made the build readable:** a failing backend job pushes its log
to an orphan **`ci-logs` branch**. First fetch, first read, and the failure named
itself immediately.

**Three defects, none visible from Windows:**

1. **`publish` had no `actions/checkout`** â€” both builds succeeded, then the
   deploy-template bundle died with "bundle is missing deploy/veylixd.service",
   which blames the wrong thing. A workflow has no working tree until it checks
   one out.
2. **`TestRemoveAllRefusesSuspiciousPaths` asserted the runner's OS** â€”
   `removeAll("C:\\")` is an ordinary path on Linux, not a drive root.
3. **`TestQuotaIsEnforcedUnderConcurrency` hid its own cause** â€” `ok=1
   quotaErr=0` with nothing else. Its switch counted `nil` and
   `ErrQuotaExceeded` and dropped everything else; the losing request *did*
   fail, just not with the expected error. Now captured and printed.

Also: **`time/tzdata` embedded** in `veylixd` and in the `config` tests. A slim
image has no tz database, so screens would render UTC while the config said
`Asia/Colombo`.

**Result â€” the CI run:**
```
ci      -> completed / SUCCESS   (race + build/vet/test + frontend)
release -> completed / SUCCESS   (tag v1.0.0 on b3a3396)
```

**`go test -race` PASSES.** Carried as BLOCKED for this entire project â€” no C
compiler locally, never executed anywhere. It has now run, and it is green.

**Assets 6/6 200 OK.** `install.sh` = 28017 bytes, **CR=0** (raw byte stream;
PowerShell pipelines re-added CRLF and gave a false answer twice).

**Lesson worth keeping:** three of my hypotheses before reading the log were
wrong (timeout, permissions, symlinks). A red gate you cannot read produces
guesses, not fixes â€” so making it readable *is* the fix, not a detour.

---

## S39 - Full uninstall (D-121)

**What was wrong.** `uninstall --purge-data` deleted the database and the two
keys and stopped. It left the Caddy site answering on the domain, the backups
directory holding a full copy of the database it had just deleted, the `veylix`
user/group, and the install lock. An operator asking for a full removal still
had customer data on the host.

**What changed** (`backend/cmd/vpn-platformctl/lifecycle.go`):

- `--purge-data` now also deletes `/var/backups/veylix`, the `veylix`
  user/group, and `/run/veylix-install.lock`.
- `removeCaddyBlock` restores `Caddyfile.pre-veylix` when it exists; otherwise
  `dropSiteBlock` cuts only the top-level site whose address list contains the
  configured domain, by brace counting. `caddy validate` runs BEFORE
  `systemctl reload caddy`, and the original is restored on failure.
- `reinstallBanner` ends the purge with the copy-pasteable one-liner, domain
  read from `VEYLIX_PUBLIC_BASE_URL` (same source as the purge gate).
- A default uninstall now prints exactly what it preserved.

**Unchanged.** No 3X-UI client is deleted (D-027.3) and the banner says so.
Both gates stay: the flag and the typed domain. `--dry-run` prints the plan,
touches nothing, never blocks on stdin.

**Gates run:**

| Gate | Result |
|---|---|
| `gofmt -l .` | PASS (clean) |
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `go test ./cmd/vpn-platformctl -count=1` | PASS |
| 7 new purge/Caddy tests | PASS 7/7 |
| Negative control (neuter `dropSiteBlock`) | 2 FAIL as expected, revert PASS |

**A test of mine was wrong, not the code.** `TestPurgeRemovesBackupsToo` first
failed with `cannot purge: no VEYLIX_PUBLIC_BASE_URL`: I had not written the
env file, so the gate refused correctly. Fixing the test, not the gate, was the
right move.

**New docs.** `docs/UNINSTALL.md` (both modes, the two gates, the ordered
destruction list, Caddyfile rule, troubleshooting table), D-121, DEV-047.

**Not verified.** No real install/uninstall on a Linux host; no run against a
Caddyfile with a second live site. `docs/UNINSTALL.md` says so.

**A second defect came from running it, not from reading it.** The `--dry-run`
demo printed `VEYLIX has been completely removed.` over a tree it had not
touched. The banner had no idea a dry run existed. It now switches tense,
prefixes every row `[dry-run] `, and ends `Nothing above has happened yet`.
`TestDryRunBannerClaimsNothingWasDone` locks it. 8 purge/Caddy tests now, all
passing, gofmt/build/vet clean, `go test ./...` 17/17.


---

## S40 - The control menu (D-122)

**Asked for.** The 3X-UI experience - install, and the menu is there; type one
short command and it comes back. Every item must actually work.

**Built.** `vpn-platformctl` with no arguments is now a 19-item control menu,
printed by `install.sh` when it finishes and available any time afterwards.
Nine new commands behind it: `start` `stop` `restart` `enable` `disable` `logs`
`cert` `reset-admin` `downgrade`.

**The design choice that makes "no broken item" provable.** The menu is data,
and `run()` dispatches from a `dispatchTable` map. `TestEveryMenuVerbIsDispatched`
asserts every menu item names a verb that exists. Negative control: pointing an
item at a missing verb fails the test naming that item; reverting passes. Without
the map, "does every menu item work?" is not a question a test can ask.

**Every new command verifies its own result.** `systemctl` returns 0 on
queueing, so start/stop/enable/disable read the state back and fail loudly if it
did not change; `restart` also requires `/api/ready`. `cert` TLS-dials the domain
instead of trusting the Caddyfile. This is the D-114 lesson applied before it
bites again.

**Bug found while building it.** `store.Open` does not create the schema -
`veylixd` calls `Migrate` separately and `reset-admin` did not, so it died with
`no such table: users` on any database the running service had not opened. That
is exactly the state after a restore, i.e. the moment an operator most needs
this command.

**A test of mine was wrong.** I wrote tests for "two Super Admins, no
--email"; the insert failed because migration 0028 enforces exactly one Super
Admin. The tests asserted an impossible state. Replaced with the guarantees the
schema really makes.

**A false alarm worth recording.** I counted 710 `internal/` test functions
with PowerShell while the gate reported 705, and began fixing README. Node
counts 705 - PowerShell mis-decodes these UTF-8 files. **The gate was right and
I was wrong.** Same lesson as D-118: read bytes, do not trust a text pipeline.

**Gates run:**

| Gate | Result |
|---|---|
| `gofmt -l .` | CLEAN |
| `go build ./...` / `go vet ./...` | PASS |
| `go test ./... -count=1` | **17/17 packages ok** |
| 10 new tests (4 menu + 6 reset-admin) | PASS |
| Negative control (menu item -> missing verb) | FAIL as expected, revert PASS |
| linux/amd64 + linux/arm64 build | PASS |
| `bash -n install.sh` / `install.selftest.sh` | OK |
| `install.selftest.sh` | **68 PASS / 0 FAIL** (T11 new) |
| `npm run docs:verify` | OK |
| `npm run lint` | 0 errors, 5 pre-existing warnings |

**Not verified.** No real install on Linux; the interactive loop has not been
driven by hand on a server console. `install.sh` line endings are CRLF in this
Windows working copy and LF in git via `.gitattributes` - checked for
consistency, not mixed.

---

## S41 · D-123 — configurable ports, so Veylix and 3X-UI can share one VPS

**Why.** The realistic host already runs 3X-UI, whose inbound holds 80 and 443.
`install.sh` refused those ports with the advice *"stop the service holding it"* —
take the operator's VPN offline to install a VPN platform. The product could not
be installed on the box it was designed for.

**Shipped.** `--http-port` / `--https-port` / `--app-port` (defaults `80`/`443`/`8080`,
so a normal install is unchanged); `validate_port` (`1..65535`, refuses `0` and
`08`); `validate_ports_for_install` running before any write; the Caddyfile
gains a global port block and `__HTTPS_PORT__`/`__HTTP_PORT__`/`__APP_PORT__`
placeholders with a mandatory `https://` scheme; `appPort()` reads `VEYLIX_ADDR`
back from `veylix.env` so probes follow the installed port; `public_url()` drops
`:443` and keeps any other port; the conflict message now offers the 3X-UI port
remedy first.

**Two defects in my own work, both caught by executing rather than reading.**
(1) Adding `validate_port` clobbered the `validate_domain()` header — under
`set -u`, every script sourcing `common.sh` died with `$1: unbound variable`.
(2) The placeholder-leftover guard did `rm` before `grep`, so it would have passed
on the exact input it existed to reject.

| Gate | Result |
|---|---|
| `gofmt -l .` | clean |
| `go build ./...` · `go vet ./...` | PASS |
| `TestAppPort` ×14 + 3 `defaultBaseURL` | PASS |
| `install.selftest.sh` | **86 PASS / 0 FAIL** (T12 = 18 new) |
| Negative control ×2 | both breakages caught by name; revert green |
| Caddyfile render (custom + default) | correct, no leftover placeholder |
| 7 touched files: line endings, `U+FFFD` | consistent, 0 mojibake |

**Not verified.** A real certificate on a non-standard HTTPS port **has not been
issued**. With 3X-UI on 80/443 and Veylix on 8443, both HTTP-01 and TLS-ALPN-01
are unavailable, so issuance will usually fail and the installer says so as exit
2. DNS-01 is the real fix and is not built. No install has ever run on Linux.

**Next.** The owner's first real Linux install: `--dry-run` → real install →
`sudo vpn-platformctl` → `status` → `cert` → `logs -n 20`.


---

## S42 · D-124 — port picker during `bash <(curl ...)`, and the `[ -t 0 ]` bug

**The bug was bigger than the feature.** `install.sh` guarded every prompt with
`[ -t 0 ]`. Under `bash <(curl -Ls .../install.sh)` stdin is the pipe carrying the
**script**, so `-t 0` is false at an interactive terminal: the Super Admin prompt
and the control-menu offer were unreachable, and a `read` that did run ate the
next line of `install.sh` as its answer. Copied from 3X-UI's installer.

**Fixed.** All prompts read `/dev/tty` via `has_tty` / `read_tty` /
`read_tty_secret`. `VEYLIX_NONINTERACTIVE=1` forces "no" — a controlling terminal
is inherited by children, so without it the selftest blocked at a live prompt.
That gap was found by running it, not reading it.

**Added.** `choose_ports` (Enter = 443/80 · `2` = 3X-UI 8443/8080 with the
certificate caveat printed beside it · `3` = type each port; skipped when a flag
was passed, under `--dry-run`, or with no terminal). `vpn-platformctl ports` /
`ports set` as menu item 16 — validates, backs up, `caddy validate` before reload,
rewrites `VEYLIX_ADDR`, restarts, then **probes `/api/ready` on the new port**.
Menu is now 20 commands + Exit in both the Go and shell copies.

**Three of my own defects, all caught by executing.** `$(APP_PORT)` (missing `$`)
printed `APP_PORT: command not found`, caught by the existing T8 guard;
`printf '...\\n'` emitted a literal `\n`; and two T13 patterns used regex escapes
against `grep -F`.

| Gate | Result |
|---|---|
| `gofmt` / `go build` / `go vet` (native + linux) | clean / PASS |
| `go test ./...` | **17/17 packages, 0 FAIL** (8 new `ports` tests) |
| `install.selftest.sh` | **98 PASS / 0 FAIL** (T13 = 11 new) |
| Negative control: plain `read -r` restored | T13 FAILs by name; revert green |
| linux/amd64 + arm64 | 4/4 PASS |
| lint / audit / docs:verify | 0 errors / OK / OK |

**Not verified.** No Linux install; the picker is proven only for its
no-terminal paths. Certificate issuance on a non-standard HTTPS port is still
untested (D-123).

**Next.** First real Linux install, staged: `--dry-run` → real install (press
Enter at the port prompt) → `sudo vpn-platformctl` → `status` → `cert` →
`logs -n 20`.


---

## S43 · D-125 — Cloudflare DNS-01, plus the URL on the Super Admin page

**Why.** D-123 gave Veylix its own ports but left the certificate unsolved: with
3X-UI on 80/443, HTTP-01 and TLS-ALPN-01 are both unavailable. DNS-01 needs no
inbound port.

**The constraint.** Caddy's official packages build only standard modules, so
`dns.providers.cloudflare` is absent from a stock Caddy. `domain-set
--dns-provider cloudflare --cf-token …` probes the binary with
`caddy list-modules` **before writing anything**, and refuses with both install
routes when it is missing. It never writes a Caddyfile that will not load.

**Shipped.** `dns.go` (provider table, token shape check, plugin probe, marked
`# BEGIN/END veylix-dns` block replaced not appended); the token in its own
**0600** file rather than `veylix.env` (which lands in the daemon environment and
`systemctl show`); `GET /api/super/settings/public-url` derived from the request
so it cannot drift after a domain change; a **"This deployment"** card in Super
Admin → Settings with copyable URL and sign-in link.

**A defect my own test found.** `validateCloudflareToken` trimmed before
validating, so a trailing space was **accepted** — the exact paste error the
check existed for. Now refused.

| Gate | Result |
|---|---|
| `gofmt` / `go build` / `go vet` | clean / PASS |
| `go test ./...` | **17/17 packages, 0 FAIL** (8 DNS + 4 public-URL new) |
| lint / build / audit / audit:selftest | 0 errors / PASS / OK / 8+6 OK |
| `docs:verify` | OK after fixing 143→144 routes, 705→709 tests |

**Not verified.** No real certificate through Cloudflare, no real token, and the
plugin path has never run where the module exists.

**Not built, deliberately.** Veylix does not replace the Caddy binary — that is
privileged and destructive on a package-managed file (D-119). `--install-plugin`
is the obvious next step and needs its own decision.

**Next.** Owner's first real install, then a DNS-01 trial on a Cloudflare zone:
`vpn-platformctl domain-set <domain> --dns-provider cloudflare --cf-token <tok>`
→ `vpn-platformctl cert` → check the URL on Super Admin → Settings.


---

## S44 · D-126 — `vey`, and two real gaps found by reading 3X-UI

**Read 3X-UI's source** (`install.sh` + `x-ui.sh`) as the owner asked. The gap
was not a feature:

1. **3X-UI installs `/usr/bin/x-ui`** and teaches `x-ui start / log / update`.
   Veylix installed only `vpn-platformctl` and taught the 16-character form.
2. **The menu the installer offered was dead.** `control_menu` ran
   `vpn-platformctl menu`, but `menu` was never a dispatched verb.

**Fixed.** `install.sh` now writes **`/usr/local/bin/vey`** — a script written
locally (cannot be missing from a release bundle), which `exec`s
`vpn-platformctl "$@"` and neither sources nor evals anything. `menu` is a real
verb, registered in `init()` because the `dispatchTable` literal creates an
initialization cycle (`dispatchTable → cmdMenu → showMenu → menu → runFromMenu →
run → dispatchTable`) — the first build failed exactly there. The banner teaches
`sudo vey` as step 3.

**Corrected my own D-124 claim.** 3X-UI's `-t 0` guards only the **install**
flow; their menu is a separate script with no such guard. The `/dev/tty`
conclusion holds for `bash <(curl …)`, but the attribution was too strong.

| Gate | Result |
|---|---|
| `gofmt` / `go build` / `go vet` | clean / PASS |
| `go test ./...` | **17/17 packages, 0 FAIL** |
| `install.selftest.sh` | **109 PASS / 0 FAIL** (T14 = 11 new) |
| Launcher extracted, `bash -n`, run with no binary | valid; exits 1 with a clear line |
| Negative control | 4 named FAILs, revert green |

**Checked the real release** `janith-15/Veylix-1` v1.0.0: `veylixd-linux-{amd64,
arm64}`, `vpn-platformctl-linux-{amd64,arm64}`, `veylix-deploy.tar.gz`,
`SHA256SUMS` — every asset `install.sh` needs is published, so the one-liner is
complete.

**Not verified.** Still no Linux install.

---

## 2026-11-11 — The Linux install happened. Eleven defects fell out of it.

**What changed in the approach:** the owner supplied SSH access to the real VPS
(`dnj-vm-3`, Ubuntu 24.04, Oracle free tier, 3X-UI already installed and
running). Every decision before D-133 was written by reading code and testing on
Windows. From D-133 onward every one was found by running the installer on that
host. The two methods found completely different things.

### The result

```
curl -Ls .../install.sh | sudo bash        ->  RC=0
install.sh: ports: HTTP 80, app 8080 (127.0.0.1) - no prompt
install.sh: caddy installed: 2.6.2
install.sh: caddy reloaded: serving plain HTTP on 0.0.0.0:80
VEYLIX is installed.   Open: http://140.245.243.28/setup
```

Verified in a real browser over the public internet: the setup form rendered, a
Super Admin was created, and it redirected to `/dashboard` with the full
navigation. `GET /setup` through Caddy returned 200 / 838 bytes with the
security headers applied. 3X-UI stayed `active` on `:2083`/`:443`, untouched.

### The eleven defects, and the shape nine of them shared

| # | Defect | Shape |
|---|---|---|
| D-133.1 | `sudo bash <(curl …)` — sudo closes the `/dev/fd` pipe | no message, exit 127 |
| D-133.2 | `acquire_lock` ran before `need_root` | "Permission denied" on a path the operator never chose |
| D-133.3 | `--http` validated port 443, which 3X-UI owns | refused the host the mode exists for |
| D-134.1 | Caddy reported missing, install continued | **"VEYLIX is installed" beside a dead URL** |
| D-134.2 | backtick in an unquoted heredoc was executed | CLI usage dumped mid-install |
| D-135 | **release bundle older than the installer** | render was a no-op; every check passed |
| D-136 | third `[ ] && die` — false test aborts silently | no message |
| D-137 | `ready_field` polled hardcoded `:8080` | no message |
| D-138 | `grep` returning 1 in a substitution aborts | no message, six instances |
| D-139 | Caddyfile `0600`, unreadable by `caddy` user | validate passed as root, service died |
| D-140 | **`http://0.0.0.0:80` is a Host matcher** | 200 with `Content-Length: 0`, no error |

**The lesson worth keeping:** none of these printed anything useful. Six were
literally silent. Three were masked because a privileged check passed while the
unprivileged consumer failed (`caddy validate` as root vs `caddy` as a service;
`/api/ready` on loopback vs the public listener; `install.sh` reading
`main` vs the installer reading the *release*).

### The gate failures, which matter as much as the code failures

Five gates were written and were **wrong**, each reporting green while the bug
was present:

1. **T20** scanned line-by-line, so a bounded multi-line `curl` looked unbounded.
2. **T21 backtick** matched with `grep '\x60'`, which never matches a backtick
   without `-P`. A negative control caught it.
3. **T21 port** flagged the comment that documented the bug. Over-broad.
4. **T17** excused `&& die` — which is precisely how D-136 shipped.
5. **T17 render** carried its own copy of the installer's `sed` with the buggy
   `0.0.0.0` hardcoded, so it agreed with the bug. It now runs the real
   `install_caddy()` via the new `scripts/t17-render.sh`.

Two negative controls were also broken before they worked, and both said so
rather than claiming a catch. **A negative control that silently does nothing is
worse than no control**, because its green is indistinguishable from proof.

### Gates now

| Gate | Result |
|---|---|
| `install.selftest.sh` | **164 PASS / 0 FAIL** (was 109 at the start of this sequence) |

---

## Session 2026-11-11 (b) — the menu verbs, and four defects behind them

Scope: the owner asked for every menu operation to be exercised on the live host,
plus a check that the app actually opens. Held in plan mode, then approved.

### Stage 2 — does the app open? Yes, and two of my own conclusions were wrong

| Check | Result |
|---|---|
| `GET /dashboard` | 200 — redirects to `/login` when signed out (correct) |
| **15 SPA routes** (`/dashboard` … `/profile`) | **all 200, ≤ 6 ms** |
| `/api/ready`, `/api/health` | 200 (public) |
| every other `/api/*` unauthenticated | 401 — correct |
| Console on load | **2 errors, both benign** |

The two console errors are **not defects**: `Cross-Origin-Opener-Policy … ignored`
appears only because the host serves plain HTTP (it needs a trustworthy origin),
and `401 /api/me` is the unauthenticated probe that redirects to `/login`. Both
were read off the live host, not inferred.

**`403` on sign-in was my mistake, twice.** `/login` is the *customer* portal; a
Super Admin signs in at **`/staff/login`**. Posting to `/login` answers
`403 wrong_portal`, which reads exactly like a permissions bug. Two lessons worth
keeping:

1. **A status code is not a cause.** The first `403` really was CSRF; after fixing
   the env file the login *still* returned `403`, and only printing the **body**
   (`{"error":{"code":"wrong_portal"…}}`) showed it was a different `403`.
2. **Check which portal before diagnosing the auth stack.** Half an hour went into
   CSRF for a page I should not have been on.

Signing in correctly at `/staff/login` → **200 → `/dashboard`** with full nav.

### Four defects the verb walk-through found

| # | Defect | Shape |
|---|---|---|
| D-141 | `doctor` exits 1 on a fresh install — `.prev` absent is normal | a benign condition wired to the failure branch |
| D-142 | `--http` writes `:80` into the public base URL; browsers omit it | a string that can never match |
| D-143 | `vpn-platformctl` never reads `/etc/veylix/veylix.env` | a value written for the daemon, invisible to the CLI |
| D-144 | `ports` prints `https://<ip>` on a host with no TLS | a scheme inferred from a port number |

**D-143 is the one that mattered.** `vey versions` said
`repo: your-org/veylix` + "the release feed was not found" while `vey status`
said v1.0.1 installed — two contradictory facts on one screen. Two layers: a
placeholder default, *and* a CLI that read only `os.Getenv` while the daemon got
the file from systemd. **Proof it was the second layer:** the same binary worked
with `VEYLIX_REPO=…` exported by hand and failed without it, on a host whose env
file already held the right value. `update` and `downgrade` were dead on every
host that did not export the variable manually.

### Gates now

| Gate | Result |
|---|---|
| `install.selftest.sh` | **169 PASS / 0 FAIL** (+5, was 164) |
| `go build` / `go vet` / `go test ./...` | clean / clean / **17/17 packages** |
| `npm run lint` / `build` | **0 errors** / built in 4.41s |
| `npm run audit` / `audit:selftest` | OK / 8 positive + 6 negative |

**Every new gate was verified to fail.** The four base-URL gates were confirmed
red by deliberately re-introducing `:80` in `install.sh` and running the suite,
then restored. A green gate that cannot go red proves nothing — that mistake has
already been made five times in this project (see the previous session).

### Still not executed — state it plainly

`update`, `downgrade`, `uninstall`/`reinstall`, HTTPS/ACME, the Cloudflare
DNS-01 path, and `domain-set` have **not** run end to end. Their design is in
place and the release feed now resolves, but `vey versions` listing v1.0.0 is not
the same as downgrading to it — and `downgrade` needs a database restore, because
migrations are forward-only. `vey cert` correctly reports no certificate for a
bare IP: Let's Encrypt does not issue one. **TLS needs a domain, which is the
owner's decision to make.**

| `bash -n install.sh` / `common.sh` / selftest / `t17-render.sh` | clean |
| Live install, clean host | **RC=0**, port 80, browser sign-in works |
| 3X-UI coexistence | untouched |

### New file

`scripts/t17-render.sh` — renders the Caddyfile by calling install.sh's own
`install_caddy()`, stubbing only root/systemd/`caddy`. Written because a test
that restates the decision cannot detect the decision changing.

### Still open, stated plainly

- **Re-install picks port 8080.** `choose_ports` probes before stopping anything,
  so an install over a running Veylix sees 80 busy. Correct behaviour, but the
  printed URL carries `:8080`. Fixing it means stopping the live service before
  probing — a data-risk decision not taken here.
- **No TLS.** The install is plain HTTP by IP, as designed (D-130), and says so
  loudly at the end. `vey domain-set` is the next step, not part of this.
- **The owner's SSH key was pasted into chat.** It should be rotated. Noted here
  because it is a real credential, not a code issue.

---

## Session 2026-12-05 — the menu, and the reason update could never work

Owner's request, verbatim in substance: *"make the one-liner install exactly what is
on GitHub, be able to uninstall from the menu, and make update / downgrade / every
other action actually work."*

Read that as three claims to test, not three features to add. Two of them were
false in a way nobody had seen.

### What the host said

| Check | Result |
|---|---|
| `veylixd` / `caddy` / `x-ui` | all `active` |
| listeners | `:80` caddy · `:8080` veylixd loopback · `:443` xray · `:2083`/`:2096` x-ui |
| `vey status` | `ready`, schema 29 |
| `v-ui` / `vui` / `veylix` | **missing** |
| `vey list` | **unknown command** |
| `vey versions` | **`repo: your-org/veylix`** |
| `vey update --dry-run` | downloads from **`github.com/your-org/veylix/...`** |
| `vey backup` | **exit 1, service left STOPPED** |
| `vey uninstall --dry-run` | works |

### The finding that mattered

**`deploy/veylix-backup.sh` broke after it succeeded.** It printed
`backup complete`, then exited 1 and left the service **down**:

```
line 1: was_running: unbound variable
EXIT=1
systemctl is-active veylixd  ->  inactive
/api/ready                   ->  unreachable
```

One line: `trap '…if [ "$was_running" -eq 1 ]…' EXIT`, where `was_running` was
`local` to `cmd_backup`. An EXIT trap runs after that scope has gone, so under
`set -u` the trap itself failed — so `systemctl start` never ran, and the trap's
failure became the script's exit status.

**Every `update`, `downgrade` and `rollback` on every host was blocked by it**,
because all three treat a non-zero backup as fatal. The backup was fine. The
report was not. And the command an operator runs *because something is wrong* was
the command that stopped the service.

Fixed at module scope with a status-preserving handler. Verified on the host:

```
backup complete: /var/backups/veylix/20261205T004053Z
EXIT=0            <- was 1
service: active   <- was inactive
readiness=200     <- was unreachable
```

`vey update` then walked past `[2] backup` to `[3] download` — and stopped only on
the placeholder repo, which is D-143.

### The second finding: the whole tree was CRLF

`install.sh` **1891** CRLF lines, `install.selftest.sh` **1472**, `common.sh`
**563**, `veylix-backup.sh` **187**. Copying the fixed script to the host produced
`line 16: $'\r': command not found` and `set: pipefail: invalid option name`.

The one-liner was **not** affected — GitHub serves the committed LF bytes (checked
on the host: 0 CR, `bash -n` clean). The exposure is a release bundle built from a
dirty tree, which is exactly how `veylix-deploy.tar.gz` is built.

A previous session wrote this hazard into `docs/INSTALL.md` and converted two files
by hand. **A comment is not a gate** — it came back inside one session. T25 now
checks it, and was proved red by giving a copy of the tree a CRLF `install.sh`.

### Gates now

| Gate | Result |
|---|---|
| `install.selftest.sh` | **188 PASS / 0 FAIL** (was 169: +8 T23, +5 T24, +3 T22, +3 T25) |
| `scripts/t23-backup-exit.sh` | **8/8**, and 3 go red with the bug restored |
| `go build` / `vet` / `gofmt` | clean |
| `go test ./...` | **17/17 packages** |
| `npm run lint` / `build` / `audit` | 0 errors / built / OK |
| bash `-n` on 6 scripts | clean |

### Still not executed end to end

A real `update` to a **newer** release, a real `downgrade --restore-backup`, and
`uninstall` + reinstall. Each needs `v1.0.2` to exist first — which is the next
step, not a caveat to hide.

### v1.0.2 shipped, and what running it found

Pushed `01e44f3`, tagged **v1.0.2**, release artifacts published. Then ran it on
`dnj-vm-3` for real:

| Verb | Result |
|---|---|
| bundle contents | `veylix-backup.sh`: 0 CR, global `was_running`, `restore_service()`, **no** `local was_running`, `bash -n` OK |
| `vey versions` on **v1.0.1** | still `your-org/veylix` — v1.0.1 has no `loadEnvFile`, exactly as D-143 describes |
| `vey versions` on **v1.0.2** | `repo: janith-15/Veylix-1`, real feed, `v1.0.2 (latest)` |
| `vey update` | **v1.0.1 → v1.0.2 complete**: backup ok, download ok, checksum ok, swap, restart, readiness ok |
| `vey backup` | `EXIT=0`, service `active`, `readiness=200` |
| `sudo vey` menu | box frame, health line `service running · app ready · http (no TLS) · v1.0.2`, `*` on the four dangerous items |
| `vey list` | grouped, works |
| `vui` / `v-ui` / `veylix` | resolve; `x-ui` untouched |
| `vey uninstall --dry-run` | correct, data preserved |
| `vey downgrade v1.0.1 --restore-backup <dir>` | **refused**: "takes exactly one version, got 4" |

### BUG 11 — downgrade rejected its own documented command

Go's `flag` stops at the first non-flag argument, so `parseArgs` handed
`v1.0.1 --restore-backup /dir` through as four positionals. `restore` and
`domain-set` had the same shape. Fixed by splitting flags from positionals before
parsing. Five sub-cases in `TestParseArgsAcceptsFlagsAfterPositional`; reverting
the one-line change turned four of them red. Re-verified live:
`downgrade v1.0.1 --restore-backup <dir> --dry-run` now prints the full plan.

### A gate that was passing for the wrong reason

`TestTruncateVisibleKeepsTheFrameIntact` asserted the ellipsis by comparing against
the bytes **in the test file** — which had been corrupted to `ΓÇª` by a Windows
round-trip. Code and test agreed on the wrong value. The test now checks for
U+2026 explicitly and rejects the mojibake, and the same corruption in `menu.go`
(`Γöé ┬╖ ΓöÇ Γöî ΓöÉ Γöö Γöÿ ΓÇª`) was repaired.


