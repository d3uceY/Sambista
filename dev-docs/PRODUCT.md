# Sambista

Samba control for one Linux file server, from its terminal or any LAN browser.

## Who

A home-lab or small-office admin who owns the box. Knows enough Samba to fix it from a shell, not enough to enjoy editing smb.conf.

## Job

- See whether smbd is running and the config is valid.
- Create, edit and delete shares.
- Set share folder owner, group and mode.
- Add Samba users, reset passwords, disable access.
- See connections and open files.
- See live host load at a glance on Overview, with the full CPU (physical cores and logical threads), memory, load average, temperature, uptime and per-process detail on Monitor.
- See filesystem used, free and total space; a summary on Overview and folder detail on Monitor.
- Enable boot, restart daemons, restore config backups.
- See whether a newer Sambista release is available and install it when running as root.
- Apply changes without dropping sessions when possible.

## Truth

- Binary runs on the server. smb.conf writes require root.
- Every save is validated with testparm before replacing the live file.
- A timestamped backup is kept before each write.
- UI is embedded: no CDN, build step or browser-side external requests. Host load is read on the server from /proc, temperatures from /sys, and distro marks are bundled, not fetched at runtime.
- Updates are checksum-verified and installed by the root-run service. The browser never handles a sudo password.
- One binary serves CLI and web UI.
- LAN access is HTTP with one admin password. Use a trusted network or TLS proxy.

## Non-goals

Active Directory, printer management, multiple servers, file browsing, terminal access.

## Assumptions

- Linux with Samba 4.x and systemd.
- One admin, no roles or multi-user accounts.
- The admin can read this README and run one command.
