# Sambista

Samba control for one Linux file server, from its terminal or any browser on the LAN.

![Overview](dev-docs/screenshots/overview.png)

Screenshots use demo data.

## What it does

- Share CRUD with path, comment, allowed users, write list, masks and guest access.
- Samba user list, add, password reset, disable/enable and remove.
- Live connections, open files and locks from smbstatus.
- Folder owner, group and mode on share creation, with current permissions shown on each share.
- Config check, reload, restart, boot enable/disable and backup restore from the browser or the CLI.
- Every save runs testparm first, keeps a timestamped backup and reloads smbd without dropping sessions.

## Install

Requires Linux, Samba 4.x, systemd and Go 1.24 or newer.

```bash
go build -o sambista ./cmd/sambista
sudo install -m 0755 sambista /usr/local/bin/sambista
sudo sambista
```

The first run prints an admin password and the local and LAN URLs. Save the password.

Default listen: `0.0.0.0:8080`. Default config: `/etc/samba/smb.conf`. State: `/var/lib/sambista` as root, `~/.config/sambista` otherwise.

Reset the web password with:

```bash
sudo sambista passwd
```

## CLI

| Command | Does |
|---|---|
| `sambista` | Start the web UI |
| `sambista status` | Host, service, config, counts |
| `sambista shares` | List shares |
| `sambista share add NAME --path PATH` | Add a share |
| `sambista share add NAME --path PATH --create-dir --owner USER` | Add a share and create the folder with an owner |
| `sambista share rm NAME` | Remove a share |
| `sambista users` | List Samba users |
| `sambista user add NAME` | Add a Linux account and Samba access |
| `sambista user passwd NAME` | Change a Samba password |
| `sambista user disable NAME` | Disable Samba access |
| `sambista user enable NAME` | Enable Samba access |
| `sambista user rm NAME` | Remove Samba access, keep the Linux account |
| `sambista config test` | Run testparm |
| `sambista config backups` | List config backups |
| `sambista config restore NAME` | Restore a backup after validation |
| `sambista service status` | smbd, nmbd and boot state |
| `sambista service reload` | Reload Samba without a restart |
| `sambista service restart` | Restart smbd and nmbd |
| `sambista service enable` | Enable Samba at boot |
| `sambista service disable` | Disable Samba at boot |
| `sambista passwd` | Reset the web admin password |

Commands that touch Samba accept `--config PATH` and `--state-dir DIR`. Passwords are read from the terminal, or from stdin with `--password-stdin`.

## Web UI

1. Start `sambista` on the server.
2. Open the printed LAN URL from any machine on the same network.
3. Sign in with the admin password.

The page is one HTML file, one CSS file and one JS file, embedded in the binary. No CDN, no build step, no external requests. About 65KB uncompressed.

| Overview | Shares |
|---|---|
| ![Overview](dev-docs/screenshots/overview.png) | ![Shares](dev-docs/screenshots/shares.png) |

| Users | Settings |
|---|---|
| ![Users](dev-docs/screenshots/users.png) | ![Settings](dev-docs/screenshots/settings.png) |

![Mobile overview](dev-docs/screenshots/overview-mobile.png)

The share form edits the managed keys and leaves the rest of smb.conf alone.

![Share form](dev-docs/screenshots/share-form.png)

## Demo

Try the UI without touching Samba:

```bash
sambista --demo --listen 127.0.0.1:8080
```

Password: `demo`. Changes stay in memory.

## Safety

- Writes require root. Read-only runs still show the UI, with a notice and clear errors.
- `testparm` gates every save. The live file is replaced only after it passes.
- The previous file is copied to `<state>/backups` before each write; the last 20 are kept and can be restored.
- `smbcontrol all reload-config` applies changes without dropping connections.
- One admin password, PBKDF2-SHA256 with 210k rounds, HttpOnly SameSite=Strict session, 5-attempt login limit.
- Mutations require JSON; cross-origin requests are rejected.

HTTP is used on the LAN. Put it behind a TLS proxy if the network is not trusted.

## Development

```bash
go test ./...
go vet ./...
```

`scripts/shoot.cjs` captures the screenshots and `scripts/smoke.cjs` exercises the UI. Both need Playwright and a running demo server on port 8099. They are development tools, not app dependencies.

See [DEV.md](dev-docs/DEV.md) for the implementation, API, Samba commands and test notes.

## License

[MIT](LICENSE)

## Design

Paper, ink and one stamp. Overview leads with a service seal; the rest stays quiet. The direction is written in [DESIGN.md](dev-docs/DESIGN.md); product truth is in [PRODUCT.md](dev-docs/PRODUCT.md).
