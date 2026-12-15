# Disk usage

Code: `internal/samba/disk.go`, `disk_linux.go`, `disk_other.go`; `internal/web/server.go`; `internal/web/web/app.js`.

## On demand

`GET /api/disk` is auth-guarded and has no cache, sampler or background tick. Each request reloads the share list, reads the filesystems, walks every share folder and returns the result. The browser fetches it when Overview or Monitor opens, when Monitor's Refresh is pressed, and when the current route is re-rendered. The 4-second `/api/resources` poll never calls it, so the sampled time is the time of the last request.

Overview sums all filesystems into one used/free donut with used, free and total figures plus a link to Monitor. Monitor shows each filesystem separately with its folder legend.

Demo mode returns one 4 TB filesystem with Media, NAS, Documents and Dropbox folder sizes plus other use and free space; it does not scan the host.

## Filesystem figures

On Linux each share path gets `syscall.Stat` for its device ID and `syscall.Statfs` for capacity:

- total = `f_blocks` × `f_frsize` (`f_bsize` when `f_frsize` is zero)
- free = `f_bavail` × block size, clamped to total
- used = total − free

Free is what non-root users can still write, so used includes root-reserved blocks. Shares with the same device ID form one filesystem group, so the capacity is counted once. `used_percent` is used / total, one decimal.

## Folder sizes

`filepath.WalkDir` sums the sizes of regular files below each share path. This is apparent file size, not allocated disk blocks: sparse files look small, hard links count once per path, and symlinks below the share root are not followed (a share path that is itself a symlink is resolved first). A failed walk marks that folder with `error` and reports no partial size; a share whose path is missing or unreadable to statfs is named in `notice`.

`other_bytes` is `used_bytes` minus the measured folder sizes, or zero when that is negative. When folder sizes exceed reported filesystem use, the API adds a notice and the chart scales its slices rather than drawing more than a full circle.

## API

```json
{
  "sampled_at": "2026-12-15T16:32:03Z",
  "filesystems": [{
    "total_bytes": 1000,
    "used_bytes": 600,
    "free_bytes": 400,
    "used_percent": 60,
    "other_bytes": 100,
    "folders": [
      {"name": "Media", "path": "/srv/media", "used_bytes": 500},
      {"name": "Broken", "path": "/srv/broken", "used_bytes": 0, "error": "permission denied"}
    ]
  }],
  "notice": "optional"
}
```

The panel draws a donut from measured folders, other use and free space, with used, free and total figures beside it. Folders with errors stay listed as unreadable. Non-Linux builds return the notice "Disk usage is only available on Linux." Demo mode bypasses the platform code.

Tests cover folder size sums, grouping by filesystem, other use, missing shares, cancellation, Linux statfs and the endpoint's fresh fetch on each request without resource-poll scans.
