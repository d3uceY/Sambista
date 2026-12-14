# Samba management

Config editing, folders, service, backups, users and activity. Code: `internal/samba/`.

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

## Folder permissions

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

## Verified on hardware

Linux Mint 22.3 / Samba 4.19.5: real `status`, `shares` and `config test`; share add/delete on a copy (testparm, backups, root-only reload); non-root folder `0755` shown as `deuce:deuce 0755`; restore reverted the config plus a safety backup; UI/API on `192.168.100.74:8091` (login, daemons/boot, owner/mode, non-root notice, save denied with `permission denied; run sambista as root`).

Root-only paths not run: user create/change/disable, daemon restart, boot enable/disable, chown to another owner. Covered in demo/unit tests.
