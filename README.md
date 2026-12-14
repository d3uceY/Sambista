<p align="left">
  <img src="assets/sambista.png" alt="Sambista" width="300">
</p>

# Sambista

Samba control for one Linux file server, from its terminal or any browser on the LAN.

## What it does

- Share CRUD with path, comment, allowed users, write list, masks and guest access.
- Samba user list, add, password reset, disable/enable and remove.
- Live connections, open files and locks from smbstatus.
- Live host monitor: CPU (physical cores and logical threads), memory, load average, uptime and every readable process's CPU and RSS from /proc, plus thermal sensors from /sys, refreshed every 5 seconds on Overview and every 10 seconds on Monitor while a Sambista page is open (temperatures at most every 30 seconds). A compact Host load strip is on Overview; the full detail is on Monitor.
- Folder owner, group and mode on share creation, with current permissions shown on each share.
- Config check, reload, restart, boot enable/disable and backup restore from the browser or the CLI.
- Every save runs testparm first, keeps a timestamped backup and reloads smbd without dropping sessions.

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

The page is one HTML file, one CSS file and one JS file, plus a small felt-hat mark, favicon, touch icon and 42 embedded Linux distro marks. Inter is self-hosted, not fetched from a CDN. Everything is embedded in the binary: no CDN, no build step and no browser-side external assets. Overview and the Monitor page read host CPU (physical cores and logical threads), memory, load, uptime and processes from /proc and temperatures from /sys/class/thermal and /sys/class/hwmon, refreshing every 5 seconds on Overview and every 10 seconds on Monitor while the page is open (thermal sensors every 30 seconds); the Monitor page adds the all-process table, while Overview carries the compact Host load strip. The distro mark is matched from /etc/os-release and falls back to Tux. VMs and containers without exposed thermal sensors show the monitor without those readings. Distro marks come from Simple Icons under CC0; the names and marks remain their owners' trademarks. The source and licence are in [simple-icons.txt](dev-docs/licenses/simple-icons.txt).

![Sambista overview with the Host load strip](dev-docs/screenshots/overview.png)

![Sambista resource monitor with CPU, memory, temperatures and processes](dev-docs/screenshots/monitor.png)

Screenshots use demo data.

The share form edits the managed keys and leaves the rest of smb.conf alone.

## Updates

After sign-in, Sambista checks the latest GitHub release for this repository. The version labels link to the repository and its releases; when a newer release exists, Overview and Settings offer the update.

Installing an update from the UI requires Sambista to run as root, as the systemd unit does. It downloads the Linux archive, verifies the SHA-256 checksum, backs up the current binary, replaces it and restarts `sambista.service`. The admin password and Samba config are untouched; web sessions are in memory, so sign in again after the restart. Sambista never asks for a root or sudo password in the browser. If it is not running as root, it shows the manual command instead.

Releases are built by the tag-driven workflow in `.github/workflows/release.yaml`; push a version tag to publish the Linux archives and `checksums.txt`. Until a release exists, Settings says so.

Set `SAMBISTA_GITHUB_TOKEN` in the service environment (for example with `systemctl edit sambista`) to use a token for GitHub API checks if the server hits the unauthenticated rate limit.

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
- Updates are downloaded over HTTPS, verified against the release checksum and installed only by a root-run service. The browser never receives or sends a sudo password.
- One admin password, PBKDF2-SHA256 with 210k rounds, HttpOnly SameSite=Strict session, 5-attempt login limit.
- Mutations require JSON; cross-origin requests are rejected.

HTTP is used on the LAN. Put it behind a TLS proxy if the network is not trusted.

## Development

```bash
go test ./...
go vet ./...
```

`scripts/shoot.cjs` captures the screenshot and `scripts/smoke.cjs` exercises the UI. Both need Playwright and a running demo server on port 8099. They are development tools, not app dependencies.

See [DEV.md](dev-docs/DEV.md) for the implementation, API, Samba commands and test notes.

## License

[MIT](LICENSE)

## Design

A full-screen app: charcoal rail, full-width white header, grey canvas, four summary cards, a live Host load strip, two insight cards and a clean activity table. The rail and header stay full width while the page content caps at 1200px and centres on broad screens; the totals chart fills its card. Spacing sits on a 4px grid and the interface type scale is 12 to 28px across three weights. The original orange felt hat sits at the top of the rail; the accent is a restrained ochre drawn from the logo, while the canvas and card backgrounds stay neutral. The direction, data contract and operating rules are written in [DESIGN.md](dev-docs/DESIGN.md); product truth is in [PRODUCT.md](dev-docs/PRODUCT.md).
