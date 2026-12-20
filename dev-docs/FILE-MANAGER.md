# Folder picker and share backups

Code: `internal/samba/fsbrowse.go`, `sharebackup.go`, `demofiles.go`; `internal/web/server.go`; `internal/web/web/app.js`, `app.css`, `index.html`.

## Shape

- Any `PathField` gets a 40px folder-icon button beside its input. It opens one shared folder picker: Choose share folder or Choose backup folder.
- The picker uses `/proc/self/mountinfo` and `statfs` for mounted disks. It never runs `lsblk`, `fdisk`, `blkid` or another subprocess.
- Only the current directory is listed: entries are immediate child directories of the path the user opened. No recursive list, no files, no directory tree is sent to the browser.
- New folder is an inline row inside the picker. Creating it opens the new empty folder; choosing it is the normal confirm action.
- Shares has a Backup column. A row button opens the same picker in backup mode. One share backup runs at a time.
- A top-bar chip reports the current or last job on every route. Shares adds a banner and an in-row progress control. Mobile moves the chip to a 46px strip under the header.

## Disk discovery

`System.MountedDisks` reads `/proc/self/mountinfo` directly. It parses mount point, filesystem type, source, and the `ro` option from mount or super options. Octal escapes such as `\040` are decoded.

Filtered out: `proc`, `sysfs`, `devtmpfs`, `tmpfs`, most kernel virtual filesystems, `squashfs`, `/dev/loop*` sources, `/snap/` paths, and mounts under `/proc`, `/sys`, `/dev`, `/run`. `overlay` is kept only at `/`. Each remaining mount gets one `statfs` reading and a display label: `Root filesystem` for `/`, otherwise the last path component.

The picker lists the filtered mounts, not every block device. A partition that is detected under `/sys/block` but not mounted is not a browsable destination. Mounts are refreshed when the picker opens and when a failed disk list is retried. There is no udev watcher or background polling.

`GET /api/fs/disks` → `{disks: [{name, path, source, fs_type, total_bytes, free_bytes, used_percent, read_only}], notice?}`.

On non-Linux hosts the endpoint returns an empty list and the notice `Mounted disks are only available on Linux.` The app's real target is Linux; demo data still works everywhere.

## Lazy browsing and new folders

`GET /api/fs/list?path=/srv/nas` → `{path, parent, entries: [{name, modified}], truncated?, read_only, total_bytes, free_bytes}`.

`System.Browse` does `os.Stat`, one `statfs`, and one `os.ReadDir` for that path. It keeps directories only, sorts by name, and stops at 400 directories (`truncated: true`). Files, grandchildren and symlinked directories are not returned. `parent` is omitted at `/`.

Errors are returned before a list: non-absolute path, missing folder, file instead of folder, or permission denied. The picker shows the error, keeps the path in its breadcrumb, and offers Retry or Go to parent.

`POST /api/fs/mkdir` with `{path, name}` returns `201 {ok, path}`. The name is trimmed; empty names, `.`/`..`, slashes, NUL and names over 255 bytes are rejected. The server calls `os.Mkdir(path/name, 0755)`. An existing name returns 400 with `A folder named "…" already exists`; the browser keeps the input and error inline. A read-only mount disables New folder in the picker.

## Share backup jobs

`POST /api/shares/{name}/backup` with `{destination}` returns `202 {job}`. `GET /api/backup-jobs/current` returns `{job|null}`. `POST /api/backup-jobs/current/cancel` returns `{ok:true}`. All are auth-guarded; mutations also require JSON.

Job shape: `id`, `share`, `source`, `destination`, `target?`, `state`, `phase?`, `bytes_done`, `bytes_total`, `files_done`, `files_total`, `started_at`, `finished_at?`, `error?`.

States: `running` → `completed` | `failed` | `cancelled`. Phases while running: `preparing`, `copying`, `cancelling`.

### Start checks

- Share name must exist in `smb.conf`; its path must resolve to a readable directory.
- Destination must be an existing directory after resolving symlinks.
- Destination must not be the share folder or below it.
- A second start while one job is running returns 409.

### Worker

1. Walk the source to count files and apparent bytes; expose `preparing` until totals are known.
2. Compare total bytes with destination `statfs` free bytes; fail before copying when space is insufficient.
3. Create `destination/.sambista-backup-*` staging directory and copy there. Copy regular files in 128KiB reads with a cancellation check before each read; copy symlinks as symlinks; reject sockets/devices with an unsupported-file error. Preserve file modes and directory/file modification times.
4. Rename staging to `destination/<safe-share-name>-YYYYMMDD-HHMMSS` (adds `-2`, `-3` on collision). Existing backups are never overwritten.
5. Set `completed`; on any error remove staging and set `failed`; on cancel remove staging and set `cancelled`.

Progress is updated through the job mutex, not by reading the copying files. `bytes_done` advances per read; `files_done` after each file. A finished job stays in memory so the top-bar chip can show completion or failure until another job starts.

### Limits

- One job at a time per server process, in memory. Restarting Sambista clears job status; a hard kill can leave a `.sambista-backup-*` staging folder.
- The generated backup folder appears inside the chosen destination. The confirm label uses the chosen folder; the completion dialog shows the generated target.
- The server's user needs read access to the source and write access to the destination. Root-only shares return a normal permission error.
- No history, dedupe, incremental copy, compression or retention policy.

### Demo mode

`Demo` has four synthetic mounts, an in-memory directory tree under `/srv`, `/mnt/backup` and `/media/admin/Archive`, and the same browse/mkdir contract. `Documents` is 640 GiB. `/media/admin/Archive` has 214 GiB free, so backing Documents up there fails with the low-space path. Demo backups tick through 24 steps in 12 seconds; no files are written.

## Browser

- `#file-modal` is a second native `<dialog>`. It sits above the share form's `#modal`, so closing the picker returns to the form with its values intact.
- The picker fetches disks once on open and one directory per click. Its breadcrumb, Back, disks, rows and new-folder Create call the same list/mkdir APIs.
- `state.backup` is event-driven: one `GET /api/backup-jobs/current` runs after sign-in/boot, on a hash route change and when the tab becomes visible. Only a `running` snapshot starts a 1s poll; completed, failed, cancelled, null or an auth error leaves no timer. Starting a backup or confirming a cancel schedules a 250ms check. A call while a fetch is in flight queues one follow-up; hidden tabs pause and resume with one fresh check; responses from a previous login are ignored. No 5s idle heartbeat exists.
- `syncBackupUI` renders the desktop chip, mobile strip, Shares banner and each Backup cell from one snapshot. Running a job disables other rows' Back up buttons. Completed shows `Backed up …` and Back up again; failed shows Failed and Try again.
- Backup in progress dialog has Hide (dialog only), Cancel backup → confirmation, live stats. Completed and failed dialogs offer Done / Back up again or Choose another folder.
- Share path initial picker location: current input, else `/`. Backup picker starts at the previous job's destination, else `/`.
- Touch: picker fills the viewport under 760px; disks become a horizontal strip and Modified is hidden. Controls are 44px on coarse/small layouts.

## Tests

`go test ./...`, `go vet ./...`, `node --check internal/web/web/app.js`.

New tests: `internal/samba/fsbrowse_test.go` (mountinfo parsing and filtering, most-specific read-only mount, immediate-only listing, 400 cap, mkdir validation, demo tree), `internal/samba/sharebackup_test.go` (real copy, counters, staging cleanup, inside-source block, busy rejection, cancel cleanup, demo completion and low-space), `internal/web/fsbackup_test.go` (auth guard, no-store, lazy list contract, mkdir, 202 status, conflict, cancel, bad destination, JSON requirement).

Linux check: `/api/fs/disks` returned the root ext4 and `/boot/efi` vfat mounts from `/proc/self/mountinfo`; `/api/fs/list` returned only immediate folders; mkdir created a 0755 directory; a real share backup copied the tree byte-for-byte (`diff -r`) and left no staging directory. Chrome against that server opened the edit-share picker, listed real mounts and root folders, then loaded the share path.