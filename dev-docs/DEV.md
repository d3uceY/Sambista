# Sambista implementation

One Go binary with two front doors: a CLI and an embedded web UI. Both call `internal/samba`.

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
| `cmd/sambista/main.go` | Command dispatch, flags, usage |
| `cmd/sambista/serve.go` | Server startup, URLs, password prompt |
| `cmd/sambista/commands.go` | status, shares, users, config, service, passwd |
| `internal/samba/config.go` | smb.conf parser, share patch, validation, atomic write |
| `internal/samba/system.go` | Host, daemons, users, sessions, config info |
| `internal/samba/backup.go` | Backup list, restore, safety copy |
| `internal/samba/folder_linux.go` | Owner, group and mode changes on Linux |
| `internal/samba/folder_other.go` | Mode-only fallback for non-Linux development |
| `internal/samba/demo.go` | In-memory data for screenshots and dry runs |
| `internal/samba/manager.go` | Shared Manager interface |
| `internal/web/server.go` | Routes, auth guard, JSON, embedded assets |
| `internal/web/auth.go` | Admin hash, sessions, rate limit, cookies |
| `internal/web/web/` | index.html, app.css, app.js |
| `internal/version/version.go` | Version string |
| `dev-docs/` | This file, PRODUCT.md, DESIGN.md, screenshots |
| `scripts/` | Playwright smoke test and screenshot capture |

No third-party Go modules. Standard library only.

## Samba commands

| Command | Used for |
|---|---|
| `testparm -s --suppress-prompt FILE` | Validate before replace and on demand |
| `smbcontrol all reload-config` | Apply changes without dropping sessions |
| `systemctl restart smbd nmbd` | Restart both daemons |
| `systemctl enable/disable smbd nmbd` | Boot state |
| `systemctl is-active NAME` | Current state |
| `systemctl is-enabled NAME` | Boot state |
| `smbd --version` | Version |
| `pdbedit -L -v` | Samba users and Account Flags |
| `smbpasswd -s -a USER` | Add user, password on stdin twice |
| `smbpasswd -s USER` | Change password |
| `smbpasswd -d/-e/-x USER` | Disable, enable, remove Samba access |
| `useradd`, `chpasswd` | Create the Linux account when requested |
| `smbstatus -j` | Sessions, shares, open files, locks |
| `chown`, `chmod` | Share folder owner, group and mode |

`smbstatus` and `pdbedit` require root. Non-root runs show a notice instead of pretending they are empty.

## Config editing

The parser keeps the original lines and patches only the managed keys:

`path`, `comment`, `browseable`, `read only`, `guest ok`, `valid users`, `write list`, `create mask`, `directory mask`, `force group`.

Comments, ordering and unknown keys survive. A new share appends a block. Deleting a share removes its header and parameters, and leaves the folder on disk.

Save flow:

1. Copy the current file to `<state>/backups/smb.conf.YYYYMMDD-HHMMSS.nnnnnnnnn` (mode 0600).
2. Render the patch into a temp file in the same directory.
3. Run `testparm`. A non-zero exit aborts; the live file is untouched. It exits 0 on unknown keys, so warnings are shown, not treated as failure.
4. Rename the temp file over `smb.conf`.
5. Run `smbcontrol all reload-config`. Failure is reported as a saved-but-not-reloaded warning.

Share names: `^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$`. Paths must be absolute. Masks must match `0?[0-7]{3,4}`. Newlines are rejected. `printers`, `print$` and `ipc$` are never edited.

### Folder permissions

When a share is created with `create_dir`, Sambista:

- uses `0755` unless `dir_mode` is set;
- defaults the owner to the only plain user in `valid users`;
- defaults the group to that user's primary group;
- runs `chmod` and `chown` after creating the folder.

On an existing folder, permissions are only changed when `apply_permissions` is set. The Shares table shows `owner:group mode` or `missing`, and the edit dialog shows the current value.

## Service and boot

`Service` has separate `smbd` and `nmbd` states plus a version. `Restart` restarts both units that exist. `SetBoot` runs `systemctl enable` or `systemctl disable` on the units that exist. Systems without `nmbd` are handled by skipping the missing unit.

`Reload` still uses `smbcontrol all reload-config`, falling back to `systemctl reload smbd`.

## Backups and restore

`listBackups` returns timestamped copies, newest first. The Settings screen shows the latest eight and a Restore button for each.

Restore flow:

1. Validate the backup name against the config basename.
2. Read the backup.
3. Back up the current file first.
4. Write and validate the backup through `writeConfig`, then rename.
5. Reload Samba.

A failed validation leaves the live file untouched. The current file is always copied before a restore, so restoring is reversible.

## Users

`pdbedit -L -v` blocks start with `name:uid:full name`; `Account Flags` containing `D` marks a disabled account. Machine accounts ending in `$` are skipped.

Add user:

1. If the Linux account is missing and `create_unix` is set, run `useradd -M -s /usr/sbin/nologin`, add `-G sambashare` when it exists, then `chpasswd`.
2. Run `smbpasswd -s -a NAME` with the password twice on stdin.

Removing a user runs `smbpasswd -x` and leaves the Linux account. The UI says so before and after.

## Activity

`smbstatus -j` is parsed as sessions, tcons, open_files and locks. A session gets its shares from tcon entries. Encryption and signing accept either a string or `{cipher, degree}`.

## Auth and security

- One admin password. First run generates a 12-character grouped password, prints it once and stores a PBKDF2-SHA256 hash (210,000 rounds, random 16-byte salt). State file mode 0600.
- `sambista passwd` replaces the hash and prints a new password.
- Login limit: 5 failures per IP per 5 minutes; success clears the counter.
- Session: 32 random bytes, `HttpOnly`, `SameSite=Strict`, 12-hour expiry. Sessions live in memory.
- Mutations require `Content-Type: application/json` and, when an `Origin` header is present, a matching host.
- CSP: `default-src 'self'`, no inline script or style, `frame-ancestors 'none'`; plus nosniff, DENY and no-referrer.
- No TLS. Default bind is `0.0.0.0:8080`. Use a trusted LAN or a TLS proxy.

## API

| Method | Path | Body / result |
|---|---|---|
| `GET` | `/api/session` | `authenticated`, `demo`, `version` |
| `POST` | `/api/login` | `{password}` |
| `POST` | `/api/logout` | clears the cookie |
| `GET` | `/api/overview` | host, service, config with backups, counts, shares, activity |
| `GET` | `/api/shares` | `{shares: [...]}` |
| `POST` | `/api/shares` | share input including owner, group, dir_mode, apply_permissions |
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
| `GET` | `/api/health` | `{ok: true}` |

Errors are `{error: "..."}` with 400, 401, 403, 429 or 500.

## UI

One HTML file, one CSS file, one JS file, embedded with `go:embed`. No framework, no web fonts, no images, no external requests. Inline SVG icons at 16px and 1.5 stroke, 18px in empty states.

Paper, ink and one stamp. The overview's service seal is the only saturated moment. The rest uses the neutral ramp and the accent for the primary action and active nav. System serif for titles, system sans for interface, mono for paths and counts.

Layout: 248px rail, 1280px content cap, 24px gutters, 12px panels with hairlines. Native `<dialog>` for forms and confirmations. The mobile rail is a drawer.

User data goes through `textContent`; there is no HTML string interpolation. Loading uses static skeletons.

## Demo mode

`--demo` uses four shares, three users, two sessions, two backups and both daemons. Nothing touches the system. The web admin password is `demo`.

## Testing

```bash
go test ./...
go vet ./...
go build -o sambista ./cmd/sambista
```

Unit tests cover share parsing, updates with comments preserved, add/delete, validation, pdbedit flags, smbstatus JSON and crypto labels. New tests cover owner defaults, folder mode, folder creation, backup restore, rejected invalid config, login, CSRF and the service/backup API.

`scripts/smoke.cjs` covers share create/edit/delete with folder fields, user create/password/toggle/delete, config test, backup restore, boot toggle and reload. `scripts/shoot.cjs` writes screenshots to `dev-docs/screenshots`.

Linux checks on Linux Mint 22.3, Samba 4.19.5:

- `status`, `shares`, `config test` against the real `/etc/samba/smb.conf`.
- Share add/delete against a copy; testparm passed, backups were written, reload correctly reported that it needs root.
- Creating a share folder as non-root produced `0755` and the folder appeared as `deuce:deuce 0755` in `shares`.
- Restoring a backup on a copy reverted the config and wrote a safety backup first.
- Web UI and API on `192.168.100.74:8091`: login worked, both daemons and boot state rendered, folder owner/mode rendered, one non-root notice shown, a save failed with `permission denied; run sambista as root`.

Not run on the real host: creating, changing or disabling users, restarting smbd/nmbd, enabling/disabling boot, and chowning a folder to another owner. Those need root, which was not available. They are implemented and exercised in demo mode and unit tests; the Samba commands are direct and documented above.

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

`StateDirectory=sambista` creates `/var/lib/sambista`. The unit runs as root because Samba config, passdb, folder ownership and service control need it.

## Limits and decisions

- One server, one admin.
- Included smb.conf files are listed but not parsed or edited. Shares defined only in an include are invisible.
- Groups, printers, file browsing and a web terminal are out of scope. `printers` and `print$` are hidden.
- Backups are listed and restorable, but the backup files are not browsable.
- Folder ownership is only applied when creating a folder or when `apply_permissions` is set. Existing files inside are not chmodded.
- Admin password reset is CLI-only.
- Sessions are in memory.
- HTTP only. This is a LAN tool.
