# UNINSTALL

Two different things, and the difference is not cosmetic:

| Command | What it removes | What it keeps |
|---|---|---|
| `vpn-platformctl uninstall` | service, unit, `veylixd`, previous `veylixd`, `vpn-platformctl` | database, keys, backups, Caddy block, service account |
| `vpn-platformctl uninstall --purge-data` | **all of the above, plus** database, both keys, backups, the Caddy block, the `veylix` user/group and the install lock | nothing |

**Neither command deletes a 3X-UI client.** Removing Veylix removes *Veylix*.
The VPNs it sold are 3X-UI clients and stay reachable exactly as they were
(D-027.3, Bible §0.3). Say so to the customer before you run a purge.

## Before you purge: back up deliberately

A purge deletes `/var/backups/veylix` too. A purge that leaves a copy of the
database behind is not a purge, and the usual reason to run one is that the
host is being handed back or rebuilt — but that means **the purge is your last
chance to take a copy off the host**:

```bash
# Capture the current state first, then move the file off the machine.
vpn-platformctl backup
scp root@<host>:/var/backups/veylix/<newest>.tar.gz ./veylix-final.tar.gz
```

If you skip this, a purge is unrecoverable.

## Default uninstall — keep the data

```bash
sudo vpn-platformctl uninstall
```

Stops and disables `veylixd`, deletes the unit, `veylixd`, the rollback copy and
`vpn-platformctl`, then `daemon-reload`. It prints exactly what it preserved.

Re-installing afterwards does **not** work: `install.sh` refuses while a
database exists, because silently reinstalling over live data is how a platform
loses its customers. Restore from a backup or purge.

## Purge — remove everything

```bash
sudo vpn-platformctl uninstall --purge-data
```

### Two gates

1. **The flag.** There is no default and no `--yes`.
2. **The domain, typed.** The command reads `VEYLIX_PUBLIC_BASE_URL` from
   `/etc/veylix/veylix.env` and asks you to type it. A domain that does not
   match aborts and deletes nothing.

If no domain is configured at all, the purge **refuses** (`cannot purge: no
VEYLIX_PUBLIC_BASE_URL`). It will not guess.

### What it does, in order

1. Prints the exact list of what it is about to destroy.
2. Stops and disables `veylixd`.
3. Deletes the unit, the binaries and the rollback copy; `daemon-reload`.
4. Deletes `/var/lib/veylix` (database) and `/etc/veylix` (both keys).
5. Deletes `/var/backups/veylix`.
6. Removes the Veylix site from the Caddyfile.
7. Deletes the `veylix` user and group.
8. Deletes `/run/veylix-install.lock`.
9. Prints the re-install one-liner.

### The Caddyfile is edited, never replaced

Other sites on the same host are not Veylix's business.

- If `/etc/caddy/Caddyfile.pre-veylix` exists, the installer made it, and it is
  restored verbatim — that is the honest undo.
- Otherwise only the top-level site block whose address list contains the
  configured domain is cut, by counting braces so nested blocks go with it. The
  rest of the file is returned byte-for-byte.
- The result is run through `caddy validate` **before** `systemctl reload
  caddy`. A Caddyfile that fails validation takes down every site on the host,
  so on failure the original is written back and the command says so.

`--dry-run` prints all of this and changes nothing, including the Caddyfile.

### The service account

`userdel veylix` is best-effort: an operator who ran Veylix as their own account
has no `veylix` user, and a missing account is not a failure. If `userdel`
reports the user still owns files, the files are gone only after step 4, so
re-check and run `userdel veylix` again.

## Afterwards

The purge ends with the command that brings the platform back, with the domain
already filled in:

```bash
bash <(curl -Ls https://raw.githubusercontent.com/janith-15/Veylix-1/main/install.sh) --domain vpn.example.com
```

The database is gone, so the installer takes the fresh-install branch and asks
you to create the Super Admin (D-120).

## Troubleshooting

| Symptom | Cause | Fix |
|---|---|---|
| `cannot purge: no VEYLIX_PUBLIC_BASE_URL` | the env file is missing or has no domain | set the domain in `/etc/veylix/veylix.env`, or uninstall without `--purge-data` |
| `confirmation did not match` | the typed domain differed | re-run and type it exactly; nothing was deleted |
| `caddy rejected the result; the original Caddyfile was restored` | the cut left invalid syntax | inspect `/etc/caddy/Caddyfile`; usually a hand-edited block that `dropSiteBlock` did not recognise as the Veylix site |
| `deleted the veylix user` never appears | no `veylix` user existed, or it still owned files | harmless; verify with `id veylix` |
| `systemctl is not available on this host` | not a systemd host | the rest still ran; stop the process yourself |

## What this is not tested against

A real install/uninstall cycle on a Linux host, and a Caddyfile with a second
live site, have **not** been executed. The logic is unit-tested
(`TestDropSiteBlockKeepsAnotherSite`,
`TestDryRunPurgeTouchesNothingOutsideTheTree`) and the Caddyfile edit is
validated by `caddy validate` before it is reloaded, but treat the first purge
on a shared host as a supervised operation.
