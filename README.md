<p align="left">
  <img src="assets/sambista.png" alt="Sambista" width="300">
</p>

# Sambista

Samba control for Linux file server, from its terminal or any browser on the LAN.

## What it does

- Share CRUD: path, comment, allowed users, write list, masks, guest access.
- Samba user management: list, add, password reset, disable/enable, remove.
- Live `smbstatus`: connections, open files, locks.
- Host monitor: CPU, memory, load, uptime, per-process CPU/RSS, temperatures.
- Disk usage: used, free and total on Overview; per-share folder sizes on Monitor; measured on demand.
- Share folder owner, group, mode, and current permissions.
- Config test, reload/restart, boot enable/disable, backup restore.
- Every save runs `testparm`, creates a timestamped backup, and reloads `smbd`.

## Install

Requires Linux, Samba 4.x and systemd.

With Homebrew:

```bash
brew install --cask d3uceY/sambista-cask/sambista-cask
sudo sambista
```

From source, with Go 1.27 or newer:

```bash
go build -o sambista ./cmd/sambista
sudo install -m 0755 sambista /usr/local/bin/sambista
sudo sambista
```

The first run prints an admin password and the local and LAN URLs.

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

![Sambista overview with the Host load strip](dev-docs/screenshots/overview.png)

![Sambista resource monitor with CPU, memory, temperatures and processes](dev-docs/screenshots/monitor.png)

## Updates

After sign-in, Sambista checks this repo's latest GitHub release.

If running as root, UI updates download the Linux archive, verify SHA-256, back up the current binary, replace it, and restart `sambista.service`.

Admin password and Samba config stay unchanged. Sessions are memory-only, so sign in again after restart. The browser never asks for root or sudo credentials.

If not running as root, Sambista shows the manual update command.

Releases are published by tags through `.github/workflows/release.yaml`, including Linux archives and `checksums.txt`.

If GitHub API checks are rate-limited, set `SAMBISTA_GITHUB_TOKEN` in the service environment (for example via `systemctl edit sambista`).

## Demo

Try the UI without touching Samba:

```bash
sambista --demo --listen 127.0.0.1:8080
```

Password: `demo`. Changes stay in memory.

## Safety

- Writes require root. Non-root runs are read-only.
- `testparm` must pass before writes.
- Each write backs up config to `<state>/backups` (last 20 kept).
- `smbcontrol all reload-config` applies changes without dropping connections.
- Updates use HTTPS + checksum verification and require a root-run service.
- Auth: one admin password, PBKDF2-SHA256 (210k), HttpOnly SameSite=Strict session, 5-attempt login limit.
- Mutations require JSON; cross-origin requests are rejected.

HTTP is used on the LAN. Put it behind a TLS proxy if the network is not trusted.

See [DEV.md](dev-docs/DEV.md) for the implementation, API, Samba commands and test notes.

## License

[MIT](LICENSE)