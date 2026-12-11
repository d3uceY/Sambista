# Sambista

Samba control for one Linux file server, from its terminal or any browser on the LAN.

## Who

A home-lab or small-office admin who owns the box. They know Samba enough to fix it from a shell, but not enough to enjoy editing smb.conf by hand.

## Job

- See whether smbd is running and the config is valid.
- Create, edit, and delete shares.
- Set the share folder owner, group and mode.
- Add Samba users, reset passwords, disable access.
- See who is connected and what they have open.
- Enable Samba at boot, restart both daemons, restore a config backup.
- Apply a change without restarting sessions when possible.

## Truth

- The binary runs on the server. Writes to smb.conf require root.
- Every save is validated with testparm before it replaces the live file.
- A timestamped backup is kept before each write.
- The UI is embedded. No CDN, no build step, no external requests.
- The same binary serves the CLI and the web UI.
- LAN access uses HTTP with one admin password. Use a trusted network or a TLS proxy.

## Non-goals

Active Directory, printer management, multiple servers, file browsing, terminal access.

## Assumptions

- Linux with Samba 4.x and systemd.
- One admin. No roles or multi-user accounts.
- The admin can read this README and run one command.
