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
| `internal/samba/resources.go` | /proc sampler for host load and per-process CPU/RSS |
| `internal/samba/temperatures.go` | sysfs thermal/hwmon sensor reader, dedupe and sort |
| `internal/samba/disk.go`, `disk_linux.go`, `disk_other.go` | On-demand filesystem capacity and share-folder sizes; Linux statfs |
| `internal/samba/osrelease.go` | os-release parsing and distro mark matching |
| `internal/samba/backup.go` | Backup list/restore, safety copy |
| `internal/samba/folder_linux.go`, `folder_other.go` | Owner/group/mode on Linux; mode-only fallback |
| `internal/samba/demo.go`, `manager.go` | Demo data; shared Manager interface |
| `internal/web/server.go`, `auth.go` | Routes, auth guard, JSON; hash, sessions, rate limit, cookies |
| `internal/web/monitor.go` | demand-driven resource sampler cache |
| `internal/update/` | GitHub release check, semver, asset selection, checksum verification and atomic binary install |
| `internal/web/web/` | index.html, app.css, app.js, Inter WOFF2 + licence, hat mark, favicon, touch icon; `distros/` holds the Simple Icons marks and their licence |
| `internal/version/`, `assets/`, `dev-docs/`, `scripts/` | Version; logo sources; docs and screenshot; Playwright tools |

No third-party modules: everything, including Linux statfs, uses the standard library.

## Topic docs

| File | Covers |
|---|---|
| [SAMBA.md](SAMBA.md) | Samba commands, config editing, folders, service, backups, users, activity |
| [RESOURCES.md](RESOURCES.md) | How /proc and /sys are read for CPU, memory, load, processes, temperatures |
| [STORAGE.md](STORAGE.md) | On-demand /api/disk: statfs, per-share folder sizes, grouping and donut data |
| [FILE-MANAGER.md](FILE-MANAGER.md) | Lazy folder picker, mount listing, new folders, share backup jobs and progress UI |
| [WEB.md](WEB.md) | Auth, security, API table, updates |
| [UI.md](UI.md) | Embedded UI, layout, views, demo mode |

## Testing

```bash
go test ./...
go vet ./...
go build -o sambista ./cmd/sambista
```

Unit tests cover share parsing and comment preservation, add/delete, validation, pdbedit flags, smbstatus JSON, crypto labels, owner defaults, folder mode/creation, restore, rejected config, login, CSRF, the service/backup API, demo overview source flags, static font/licence serving, asset cache headers, the update version/asset/checksum/install path, the resource sampler against a fake /proc tree, CPU topology parsing, process-stat parsing, temperature parsing and thermal/hwmon dedupe against a fake sys tree, distro mark matching and asset presence, demo resources, the resource API, the summary query, SVG content type, folder-size sums, filesystem grouping, Linux statfs and the on-demand disk API.

`scripts/smoke.cjs` covers the Overview host load, monitor cards, temperature sensors and the distro mark, share create/edit/delete with folder fields, user create/password/toggle/delete, config test, backup restore, boot toggle and reload. `scripts/shoot.cjs` writes the overview and resource-monitor screenshots to `dev-docs/screenshots`.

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
- Group management, printers, file browsing and a web terminal are out of scope. Existing Unix groups are listed in the share form. `printers` and `print$` are hidden.
- Backups are list/restore only; files are not browsable.
- Folder ownership is applied only on create or with `apply_permissions`. Files inside are not chmodded.
- Password reset is CLI-only. Sessions live in memory. HTTP only; LAN tool.
