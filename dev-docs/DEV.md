# Sambista implementation

One Go binary: a CLI and an embedded web UI, both through `internal/samba`.

```
internal/web (HTTP) ─┐
                     ├── samba.Manager ── System / Demo
cmd/sambista (CLI) ──┘        │
                              ├── smb.conf engine
                              ├── folders and ownership
                              ├── smbpasswd / pdbedit
                              ├── smbstatus / testparm
                              └── systemctl / smbcontrol
```

## Layout

| Path | Role |
|---|---|
| `cmd/sambista/` | `main.go` dispatch, flags, usage; `serve.go` startup, URLs, password; `commands.go` status, shares, users, config, service, passwd |
| `internal/samba/config.go` | smb.conf parser, share patch, validation, atomic write |
| `internal/samba/system.go` | Host, daemons, users, sessions, config info |
| `internal/samba/backup.go` | Backup list/restore, safety copy |
| `internal/samba/folder_linux.go`, `folder_other.go` | Owner/group/mode on Linux; mode-only fallback |
| `internal/samba/demo.go`, `manager.go` | Demo data; shared Manager interface |
| `internal/web/server.go`, `auth.go` | Routes, auth guard, JSON; hash, sessions, rate limit, cookies |
| `internal/update/` | GitHub release check, semver, asset selection, checksum verification and atomic binary install |
| `internal/web/web/` | index.html, app.css, app.js, logo and icons |
| `internal/version/`, `assets/`, `dev-docs/`, `scripts/` | Version; logo sources; docs and screenshot; Playwright tools |

No third-party Go modules. Standard library only.

## Samba commands

| Command | Used for |
|---|---|
| `testparm -s --suppress-prompt FILE` | Validate before replace and on demand |
| `smbcontrol all reload-config` | Apply changes without dropping sessions |
| `systemctl restart smbd nmbd`; `systemctl enable/disable smbd nmbd`; `systemctl is-active/is-enabled NAME` | Restart, boot state, current state |
| `smbd --version` | Version |
| `pdbedit -L -v` | Samba users and Account Flags |
| `smbpasswd -s -a USER`; `-s USER`; `-d/-e/-x USER` | Add, change, disable/enable/remove; password on stdin twice |
| `useradd`, `chpasswd` | Create the Linux account when requested |
| `smbstatus -j` | Sessions, shares, open files, locks |
| `chown`, `chmod` | Share folder owner, group and mode |

`smbstatus` and `pdbedit` require root. Non-root runs show a notice and return empty arrays so the page still renders.

## Config editing

The parser keeps original lines and patches only:

`path`, `comment`, `browseable`, `read only`, `guest ok`, `valid users`, `write list`, `create mask`, `directory mask`, `force group`.

Comments, ordering and unknown keys survive. New shares append a block. Deleting a share removes its header and parameters and leaves the folder.

Save:

1. Copy the current file to `<state>/backups/smb.conf.YYYYMMDD-HHMMSS.nnnnnnnnn` (0600); render the patch into a temp file in the same directory.
2. Run `testparm`. Non-zero aborts and leaves the live file untouched. Unknown keys exit 0, so warnings are not failures.
3. Rename the temp over `smb.conf`; run `smbcontrol all reload-config`. Failure is a saved-but-not-reloaded warning.

Share names: `^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$`. Paths must be absolute. Masks must match `0?[0-7]{3,4}`. Newlines are rejected. `printers`, `print$` and `ipc$` are never edited.

### Folder permissions

With `create_dir`: use `0755` unless `dir_mode` is set; default the owner to the only plain user in `valid users`; default the group to that user's primary group; run `chmod` and `chown` after creating the folder.

Existing folders change only with `apply_permissions`. The Shares table shows `owner:group mode` or `missing`; the edit dialog shows the current value.

## Service and boot

`Service` holds separate `smbd` and `nmbd` states plus the version. `Restart` and `SetBoot` act on units that exist; a missing `nmbd` is skipped. `Reload` uses `smbcontrol all reload-config`, falling back to `systemctl reload smbd`. Non-root service actions return `service control needs root` without calling systemd, and systemctl work is time-limited.

## Backups and restore

`listBackups` returns copies newest first. Settings shows the latest eight, each with Restore.

Restore: validate the name against the config basename; read the backup; copy the current file; write and validate the backup through `writeConfig`, then rename; reload Samba. Failed validation leaves the live file untouched. The safety copy makes restore reversible.

## Users

`pdbedit -L -v` blocks start with `name:uid:full name`. `Account Flags` containing `D` means disabled. Machine accounts ending in `$` are skipped.

Add: if the Linux account is missing and `create_unix` is set, run `useradd -M -s /usr/sbin/nologin`, add `-G sambashare` when the group exists, then `chpasswd`; then run `smbpasswd -s -a NAME` with the password twice on stdin.

Remove runs `smbpasswd -x` and leaves the Linux account. The UI says so before and after.

## Activity

`smbstatus -j` is parsed into sessions, tcons, open_files and locks. Session shares come from tcon entries and are sorted. Locks are counted in `byte_range_locks[*].locks`, with a fallback to a legacy top-level `locks` array. Encryption and signing accept a string or `{cipher, degree}`.

## Updates

The web UI checks `GET /api/update` after sign-in. The server asks the GitHub API for `repos/d3uceY/Sambista/releases/latest`, caches the result for six hours and maps the release archive to the running GOOS/GOARCH (`sambista_Linux_x86_64.tar.gz` on amd64). A newer semver release sets `available`. `can_install` also requires a Linux asset, a checksum asset (`checksums.txt`) and a root-run process.

The install endpoint is deliberately root-only. It downloads the archive over HTTPS, verifies its SHA-256 against the checksum asset, extracts `sambista`, runs `<new> version` as a sanity check, copies the current binary to a timestamped `.bak-*`, atomically renames the new binary over it, and asks systemd to restart `sambista` with `--no-block` after the HTTP response is flushed. The page polls `/api/session` until the new version answers, then reloads to the sign-in screen. The browser never asks for or sends a sudo password; a non-root process returns 403 and the UI points to the manual path.

If no release exists, the API returns `no_releases`; a GitHub failure returns an error string and the rest of the app keeps working. `SAMBISTA_GITHUB_TOKEN` is optional for the API rate limit.

## Auth and security

- One admin password. First run generates a 12-character grouped password, prints it once and stores a PBKDF2-SHA256 hash (210,000 rounds, random 16-byte salt). State file mode 0600.
- `sambista passwd` replaces the hash and prints a new password.
- Login limit: 5 failures per IP per 5 minutes; success clears the counter.
- Session: 32 random bytes, `HttpOnly`, `SameSite=Strict`, 12-hour expiry, in memory.
- Mutations require `Content-Type: application/json` and, when `Origin` is present, a matching host.
- CSP: `default-src 'self'`, no inline script or style, `frame-ancestors 'none'`; plus nosniff, DENY and no-referrer.
- No TLS. Default bind `0.0.0.0:8080`. Use a trusted LAN or a TLS proxy.

## API

| Method | Path | Body / result |
|---|---|---|
| `GET` | `/api/session` | `authenticated`, `demo`, `version` |
| `POST` | `/api/login` | `{password}` |
| `POST` | `/api/logout` | clears the cookie |
| `GET` | `/api/overview` | host, service, config with backups, counts, shares, activity |
| `GET` | `/api/shares` | `{shares: [...]}` |
| `POST` | `/api/shares` | share input with owner, group, dir_mode, apply_permissions |
| `PUT` | `/api/shares/{name}` | share input |
| `DELETE` | `/api/shares/{name}` | |
| `GET` | `/api/users` | `{users: [...], notice?}` |
| `POST` | `/api/users` | `{name, password, create_unix}` |
| `POST` | `/api/users/{name}/password` | `{password}` |
| `POST` | `/api/users/{name}/disable` | |
| `POST` | `/api/users/{name}/enable` | |
| `DELETE` | `/api/users/{name}` | |
| `GET` | `/api/activity` | sessions, open files, locks, notice? |
| `POST` | `/api/service/reload` | reload Samba config |
| `POST` | `/api/service/restart` | restart smbd and nmbd |
| `POST` | `/api/service/enable` | enable at boot |
| `POST` | `/api/service/disable` | disable at boot |
| `POST` | `/api/backups/{name}/restore` | restore a backup |
| `POST` | `/api/config/test` | `{valid, warnings}` |
| `GET` | `/api/update` | current/latest release, availability, install permission, optional error |
| `POST` | `/api/update/install` | download, verify and replace the binary; restart the service |
| `GET` | `/api/health` | `{ok: true}` |

Errors are `{error: "..."}` with 400, 401, 403, 429 or 500.

## UI

Embedded with `go:embed`: one HTML file, one CSS file, one JS file and three small PNGs (logo, favicon, touch icon). No framework, web fonts or browser-side external requests. Inline SVG icons at 16px and 1.5 stroke; 18px in empty states. Visual rules: DESIGN.md.

248px rail, 1280px content cap, 24px gutters, 12px hairline panels. Native `<dialog>` for forms and confirmations. Mobile rail is a drawer.

User data goes through `textContent`; there is no HTML interpolation. Loading uses static skeletons.

## Demo mode

`--demo` uses four shares, three users, two sessions, two backups and both daemons. Nothing touches the system. Web password: `demo`.

## Testing

```bash
go test ./...
go vet ./...
go build -o sambista ./cmd/sambista
```

Unit tests cover share parsing and comment preservation, add/delete, validation, pdbedit flags, smbstatus JSON, crypto labels, owner defaults, folder mode/creation, restore, rejected config, login, CSRF, the service/backup API and the update version/asset/checksum/install path.

`scripts/smoke.cjs` covers share create/edit/delete with folder fields, user create/password/toggle/delete, config test, backup restore, boot toggle and reload. `scripts/shoot.cjs` writes the overview screenshot to `dev-docs/screenshots`.

Linux Mint 22.3 / Samba 4.19.5: real `status`, `shares` and `config test`; share add/delete on a copy (testparm, backups, root-only reload); non-root folder `0755` shown as `deuce:deuce 0755`; restore reverted the config plus a safety backup; UI/API on `192.168.100.74:8091` (login, daemons/boot, owner/mode, non-root notice, save denied with `permission denied; run sambista as root`).

Root-only paths not run: user create/change/disable, daemon restart, boot enable/disable, chown to another owner. Covered in demo/unit tests; commands are listed above.

## Deployment

```ini
[Unit]
Description=Sambista
After=network-online.target smbd.service
Wants=network-online.target

[Service]
Type=simple
User=root
ExecStart=/usr/local/bin/sambista serve --listen 0.0.0.0:8080
Restart=on-failure
StateDirectory=sambista

[Install]
WantedBy=multi-user.target
```

`StateDirectory` creates `/var/lib/sambista`. Root is required for config, passdb, folder ownership and service control.

## Limits and decisions

- One server, one admin.
- Included smb.conf files are listed, not parsed or edited. Shares defined only in an include are invisible.
- Groups, printers, file browsing and a web terminal are out of scope. `printers` and `print$` are hidden.
- Backups are list/restore only; files are not browsable.
- Folder ownership is applied only on create or with `apply_permissions`. Files inside are not chmodded.
- Password reset is CLI-only. Sessions live in memory. HTTP only; LAN tool.
