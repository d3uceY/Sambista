package samba

import (
	"context"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"
	"time"
)

// demoFS is a tiny in-memory directory tree for --demo. Only the directories
// the user opens are listed, matching the real service's lazy behaviour.
type demoFS struct {
	mu     sync.Mutex
	dirs   map[string]time.Time
	mounts []MountedDisk
}

const (
	demoGiB = uint64(1024 * 1024 * 1024)
	demoTiB = demoGiB * 1024
)

func newDemoFS() *demoFS {
	f := &demoFS{dirs: map[string]time.Time{}}
	add := func(path string, age time.Duration) {
		parts := strings.Split(strings.Trim(path, "/"), "/")
		cur := "/"
		f.dirs[cur] = time.Now().Add(age)
		for _, part := range parts {
			if part == "" {
				continue
			}
			if cur == "/" {
				cur = "/" + part
			} else {
				cur += "/" + part
			}
			if _, ok := f.dirs[cur]; !ok {
				f.dirs[cur] = time.Now().Add(age)
			}
		}
	}
	for _, p := range []string{"/srv", "/srv/nas", "/srv/documents", "/srv/media", "/srv/dropbox", "/mnt", "/mnt/backup", "/mnt/backup/sambista", "/media", "/media/admin", "/media/admin/Archive"} {
		add(p, -24*time.Hour)
	}
	for _, p := range []string{"/srv/nas/projects", "/srv/nas/photos", "/srv/nas/scans", "/srv/nas/archive", "/srv/nas/projects/Q1 Reports", "/srv/nas/projects/Q2 Reports", "/srv/nas/projects/Templates", "/srv/documents/policies", "/srv/documents/finance", "/srv/documents/contracts", "/mnt/backup/sambista/documents", "/mnt/backup/sambista/media", "/mnt/backup/sambista/nas", "/mnt/backup/sambista/archive-2025", "/mnt/backup/sambista/documents/2025", "/mnt/backup/sambista/documents/2026", "/media/admin/Archive/exports", "/media/admin/Archive/photos"} {
		add(p, -72*time.Hour)
	}
	f.mounts = []MountedDisk{
		{Name: "Root filesystem", Path: "/", Source: "/dev/nvme0n1p2", FSType: "ext4", TotalBytes: 234 * demoGiB, FreeBytes: 52 * demoGiB, UsedPercent: round1(float64(234-52) / 234 * 100)},
		{Name: "Data", Path: "/srv", Source: "/dev/nvme0n1p3", FSType: "ext4", TotalBytes: 3600 * demoGiB, FreeBytes: 1800 * demoGiB, UsedPercent: 50},
		{Name: "Backup Drive", Path: "/mnt/backup", Source: "/dev/sdb1", FSType: "xfs", TotalBytes: 4000 * demoGiB, FreeBytes: 2700 * demoGiB, UsedPercent: round1(float64(4000-2700) / 4000 * 100)},
		{Name: "Archive USB", Path: "/media/admin/Archive", Source: "/dev/sdc1", FSType: "exfat", TotalBytes: 1800 * demoGiB, FreeBytes: 214 * demoGiB, UsedPercent: round1(float64(1800-214) / 1800 * 100)},
	}
	return f
}

func (f *demoFS) ensureDir(path string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ensureLocked(path)
}

func (f *demoFS) ensureLocked(path string) {
	cur := "/"
	if _, ok := f.dirs[cur]; !ok {
		f.dirs[cur] = time.Now()
	}
	for _, part := range strings.Split(strings.Trim(path, "/"), "/") {
		if part == "" {
			continue
		}
		if cur == "/" {
			cur = "/" + part
		} else {
			cur += "/" + part
		}
		if _, ok := f.dirs[cur]; !ok {
			f.dirs[cur] = time.Now()
		}
	}
}

func (f *demoFS) diskFor(path string) *MountedDisk {
	var best *MountedDisk
	for i := range f.mounts {
		m := &f.mounts[i]
		if path == m.Path || strings.HasPrefix(path, strings.TrimRight(m.Path, "/")+"/") {
			if best == nil || len(m.Path) > len(best.Path) {
				best = m
			}
		}
	}
	return best
}

func (f *demoFS) browse(raw string) (DirectoryView, error) {
	path, err := cleanBrowsePath(raw)
	if err != nil {
		return DirectoryView{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.dirs[path]; !ok {
		return DirectoryView{}, fmt.Errorf("This folder is no longer available: %s", path)
	}
	view := DirectoryView{Path: path, Entries: []BrowseEntry{}}
	if path != "/" {
		view.Parent = path[:strings.LastIndex(path, "/")]
		if view.Parent == "" {
			view.Parent = "/"
		}
	}
	prefix := path
	if prefix != "/" {
		prefix += "/"
	}
	for p, mod := range f.dirs {
		if p == path || !strings.HasPrefix(p, prefix) {
			continue
		}
		rest := strings.TrimPrefix(p, prefix)
		if rest == "" || strings.Contains(rest, "/") {
			continue
		}
		view.Entries = append(view.Entries, BrowseEntry{Name: rest, Modified: mod})
	}
	sort.Slice(view.Entries, func(i, j int) bool {
		return strings.ToLower(view.Entries[i].Name) < strings.ToLower(view.Entries[j].Name)
	})
	if len(view.Entries) > dirPageSize {
		view.Entries = view.Entries[:dirPageSize]
		view.Truncated = true
	}
	if d := f.diskFor(path); d != nil {
		view.TotalBytes = d.TotalBytes
		view.FreeBytes = d.FreeBytes
		view.ReadOnly = d.ReadOnly
	}
	return view, nil
}

func (f *demoFS) makeDir(rawParent, rawName string) (string, error) {
	parent, err := cleanBrowsePath(rawParent)
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(rawName)
	if name == "" {
		return "", errors.New("Enter a folder name")
	}
	if name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00") {
		return "", errors.New("Folder names cannot contain slashes or dots only")
	}
	if len([]byte(name)) > 255 {
		return "", errors.New("Folder name is too long")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.dirs[parent]; !ok {
		return "", fmt.Errorf("This folder is no longer available: %s", parent)
	}
	target := strings.TrimRight(parent, "/") + "/" + name
	if target[0] != '/' {
		target = "/" + target
	}
	if _, ok := f.dirs[target]; ok {
		return "", fmt.Errorf("A folder named %q already exists", name)
	}
	f.dirs[target] = time.Now()
	return target, nil
}

func (d *Demo) MountedDisks(ctx context.Context) (MountedDisksView, error) {
	if err := ctx.Err(); err != nil {
		return MountedDisksView{}, err
	}
	d.fs.mu.Lock()
	defer d.fs.mu.Unlock()
	return MountedDisksView{Disks: append([]MountedDisk(nil), d.fs.mounts...)}, nil
}

func (d *Demo) Browse(ctx context.Context, path string) (DirectoryView, error) {
	if err := ctx.Err(); err != nil {
		return DirectoryView{}, err
	}
	return d.fs.browse(path)
}

func (d *Demo) MakeDirectory(ctx context.Context, parent, name string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return d.fs.makeDir(parent, name)
}

func demoBackupPlan(share Share) (uint64, int64) {
	switch share.Name {
	case "Documents":
		return 640 * demoGiB, 3910
	case "NAS":
		return 1536 * demoGiB, 12480
	case "Media":
		return 960 * demoGiB, 2180
	case "Dropbox":
		return 64 * demoGiB, 830
	default:
		return 128 * demoGiB, 620
	}
}

func demoWithin(child, parent string) bool {
	c, p := path.Clean(child), path.Clean(parent)
	if p == "/" {
		return true
	}
	return c == p || strings.HasPrefix(c, p+"/")
}

func (d *Demo) StartBackup(ctx context.Context, shareName, destination string) (BackupJob, error) {
	if err := ctx.Err(); err != nil {
		return BackupJob{}, err
	}
	d.mu.Lock()
	var found *Share
	for i := range d.shares {
		if strings.EqualFold(d.shares[i].Name, shareName) {
			s := d.shares[i]
			found = &s
			break
		}
	}
	d.mu.Unlock()
	if found == nil {
		return BackupJob{}, fmt.Errorf("Share %q not found", shareName)
	}
	cleanDest, err := cleanBrowsePath(destination)
	if err != nil {
		return BackupJob{}, err
	}
	d.fs.mu.Lock()
	_, ok := d.fs.dirs[cleanDest]
	d.fs.mu.Unlock()
	if !ok {
		return BackupJob{}, fmt.Errorf("This folder is no longer available: %s", cleanDest)
	}
	if demoWithin(cleanDest, found.Path) {
		return BackupJob{}, fmt.Errorf("Choose a folder outside %s", found.Name)
	}
	total, files := demoBackupPlan(*found)
	now := time.Now()
	job := BackupJob{
		ID: fmt.Sprintf("%d", now.UnixNano()), Share: found.Name, Source: found.Path, Destination: cleanDest,
		Target: cleanDest + "/" + safeBackupName(found.Name) + "-" + now.Format("20060102-150405"),
		State:  backupRunning, Phase: "copying", BytesTotal: total, FilesTotal: files, StartedAt: now,
	}
	runCtx, cancel := context.WithCancel(context.Background())
	if err := d.shareBackup.start(job, cancel); err != nil {
		cancel()
		return BackupJob{}, err
	}
	go d.runDemoBackup(runCtx, job.ID, cleanDest, total, files)
	return job, nil
}

func (d *Demo) runDemoBackup(ctx context.Context, id, dest string, total uint64, files int64) {
	if usage := d.fs.diskFor(dest); usage != nil && total > usage.FreeBytes {
		d.shareBackup.finish(id, backupFailed, fmt.Sprintf("Not enough free space. Need %s, %s free.", backupBytes(total), backupBytes(usage.FreeBytes)))
		return
	}
	duration := d.backupDuration
	if duration <= 0 {
		duration = 12 * time.Second
	}
	const steps = 24
	interval := duration / steps
	if interval < time.Millisecond {
		interval = time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for tick := 1; tick <= steps; tick++ {
		select {
		case <-ctx.Done():
			d.shareBackup.finish(id, backupCancelled, "")
			return
		case <-ticker.C:
			d.shareBackup.update(id, func(j *BackupJob) {
				j.BytesDone = total * uint64(tick) / steps
				j.FilesDone = files * int64(tick) / steps
			})
			if tick == steps {
				if j, ok := d.shareBackup.get(id); ok && j.Target != "" {
					d.fs.ensureDir(j.Target)
				}
				d.shareBackup.finish(id, backupCompleted, "")
				return
			}
		}
	}
}

func (d *Demo) BackupStatus(context.Context) (BackupStatusView, error) {
	return BackupStatusView{Job: d.shareBackup.snapshot()}, nil
}

func (d *Demo) CancelBackup(context.Context) error {
	return d.shareBackup.cancelActive()
}
