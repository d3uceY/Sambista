# Web server, API, auth and updates

Code: `internal/web/`, `internal/update/`.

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
| `GET` | `/api/overview` | host, service, config with backups, counts, shares, activity, and `sources` availability flags |
| `GET` | `/api/shares` | `{shares: [...]}` |
| `POST` | `/api/shares` | share input with owner, group, dir_mode, apply_permissions |
| `PUT` | `/api/shares/{name}` | share input |
| `DELETE` | `/api/shares/{name}` | |
| `GET` | `/api/users` | `{users: [...], notice?}` |
| `GET` | `/api/groups` | `{groups: [...]}` local Unix group names |
| `POST` | `/api/users` | `{name, password, create_unix}` |
| `POST` | `/api/users/{name}/password` | `{password}` |
| `POST` | `/api/users/{name}/disable` | |
| `POST` | `/api/users/{name}/enable` | |
| `DELETE` | `/api/users/{name}` | |
| `GET` | `/api/activity` | sessions, open files, locks, notice? |
| `GET` | `/api/resources` | cached host CPU, memory, load, uptime, thermal sensors, and all readable processes; `?summary=1` omits the process list; auth-guarded (see RESOURCES.md) |
| `GET` | `/api/disk` | fresh filesystem total/used/free and share folder sizes, grouped by filesystem; no cache (see STORAGE.md) |
| `GET` | `/api/fs/disks` | mounted filesystems from `/proc/self/mountinfo` plus statfs; no-store (see FILE-MANAGER.md) |
| `GET` | `/api/fs/list?path=` | immediate child directories of that path only; no-store |
| `POST` | `/api/fs/mkdir` | `{path, name}` → created folder path |
| `GET` | `/api/backup-jobs/current` | current or last share backup job, or `{job:null}`; no-store |
| `POST` | `/api/shares/{name}/backup` | `{destination}` → 202 `{job}`; 409 while another backup runs |
| `POST` | `/api/backup-jobs/current/cancel` | cancel the active share backup |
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

## Updates

The web UI checks `GET /api/update` after sign-in. The server asks the GitHub API for `repos/d3uceY/Sambista/releases/latest`, caches the result for six hours and maps the release archive to the running GOOS/GOARCH (`sambista_Linux_x86_64.tar.gz` on amd64). A newer semver release sets `available`. `can_install` also requires a Linux asset, a checksum asset (`checksums.txt`) and a root-run process.

The install endpoint is deliberately root-only. It downloads the archive over HTTPS, verifies its SHA-256 against the checksum asset, extracts `sambista`, runs `<new> version` as a sanity check, copies the current binary to a timestamped `.bak-*`, atomically renames the new binary over it, and asks systemd to restart `sambista` with `--no-block` after the HTTP response is flushed. The page polls `/api/session` until the new version answers, then reloads to the sign-in screen. The browser never asks for or sends a sudo password; a non-root process returns 403 and the UI points to the manual path.

If no release exists, the API returns `no_releases`; a GitHub failure returns an error string and the rest of the app keeps working. `SAMBISTA_GITHUB_TOKEN` is optional for the API rate limit.
