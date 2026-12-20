package samba

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	backupRunning   = "running"
	backupCompleted = "completed"
	backupFailed    = "failed"
	backupCancelled = "cancelled"
)

// ErrBackupRunning is returned when another share backup is still active.
var ErrBackupRunning = errors.New("A backup is already running")

// BackupJob is the whitelisted state returned to the browser. It never carries
// directory trees, only progress and the two selected paths.
type BackupJob struct {
	ID          string     `json:"id"`
	Share       string     `json:"share"`
	Source      string     `json:"source"`
	Destination string     `json:"destination"`
	Target      string     `json:"target,omitempty"`
	State       string     `json:"state"`
	Phase       string     `json:"phase,omitempty"`
	BytesDone   uint64     `json:"bytes_done"`
	BytesTotal  uint64     `json:"bytes_total"`
	FilesDone   int64      `json:"files_done"`
	FilesTotal  int64      `json:"files_total"`
	StartedAt   time.Time  `json:"started_at"`
	FinishedAt  *time.Time `json:"finished_at,omitempty"`
	Error       string     `json:"error,omitempty"`
}

type BackupStatusView struct {
	Job *BackupJob `json:"job"`
}

// backupStore keeps only the current/last backup. A second concurrent backup
// is rejected; copy work is serialized so it cannot overload the file server.
type backupStore struct {
	mu      sync.Mutex
	job     BackupJob
	has     bool
	running bool
	cancel  context.CancelFunc
}

func snapshotJob(j *BackupJob) *BackupJob {
	if j == nil {
		return nil
	}
	cp := *j
	if j.FinishedAt != nil {
		t := *j.FinishedAt
		cp.FinishedAt = &t
	}
	return &cp
}

func (b *backupStore) snapshot() *BackupJob {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.has {
		return nil
	}
	return snapshotJob(&b.job)
}

func (b *backupStore) get(id string) (BackupJob, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.has || b.job.ID != id {
		return BackupJob{}, false
	}
	cp := *snapshotJob(&b.job)
	return cp, true
}

func (b *backupStore) start(job BackupJob, cancel context.CancelFunc) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.running {
		return ErrBackupRunning
	}
	b.job = job
	b.has = true
	b.running = true
	b.cancel = cancel
	return nil
}

func (b *backupStore) update(id string, fn func(*BackupJob)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.has && b.job.ID == id {
		fn(&b.job)
	}
}

func (b *backupStore) finish(id, state, message string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.has || b.job.ID != id {
		return
	}
	now := time.Now()
	b.job.State = state
	b.job.Phase = ""
	b.job.Error = message
	b.job.FinishedAt = &now
	b.running = false
	b.cancel = nil
}

func (b *backupStore) cancelActive() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.running || b.cancel == nil {
		return errors.New("No backup is running")
	}
	b.job.Phase = "cancelling"
	b.cancel()
	return nil
}

func pathWithin(child, parent string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

func safeBackupName(share string) string {
	var b strings.Builder
	for _, r := range share {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	name := strings.Trim(b.String(), ". ")
	if name == "" {
		return "share"
	}
	if len(name) > 80 {
		name = name[:80]
	}
	return name
}

func backupBytes(n uint64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	units := []string{"KiB", "MiB", "GiB", "TiB", "PiB"}
	value := float64(n)
	i := -1
	for value >= unit && i < len(units)-1 {
		value /= unit
		i++
	}
	return fmt.Sprintf("%.1f %s", value, units[i])
}

func uniqueBackupPath(dest, share string, now time.Time) (string, error) {
	base := safeBackupName(share) + "-" + now.Format("20060102-150405")
	for n := 1; n < 1000; n++ {
		name := base
		if n > 1 {
			name = fmt.Sprintf("%s-%d", base, n)
		}
		candidate := filepath.Join(dest, name)
		_, err := os.Lstat(candidate)
		if errors.Is(err, fs.ErrNotExist) {
			return candidate, nil
		}
		if err != nil {
			return "", err
		}
	}
	return "", errors.New("Could not choose a backup folder name")
}

func resolveExistingDir(raw string) (string, string, error) {
	clean, err := cleanBrowsePath(raw)
	if err != nil {
		return "", "", err
	}
	real, err := filepath.EvalSymlinks(clean)
	if err != nil {
		return "", "", browseError(clean, err)
	}
	info, err := os.Stat(real)
	if err != nil {
		return "", "", browseError(clean, err)
	}
	if !info.IsDir() {
		return "", "", fmt.Errorf("Not a folder: %s", clean)
	}
	return clean, real, nil
}

func (s *System) planShareBackup(ctx context.Context, shareName, rawDest string) (BackupJob, string, error) {
	if err := ctx.Err(); err != nil {
		return BackupJob{}, "", err
	}
	shares, err := s.Shares(ctx)
	if err != nil {
		return BackupJob{}, "", err
	}
	var share *Share
	for i := range shares {
		if strings.EqualFold(shares[i].Name, shareName) {
			share = &shares[i]
			break
		}
	}
	if share == nil {
		return BackupJob{}, "", fmt.Errorf("Share %q not found", shareName)
	}
	if strings.TrimSpace(share.Path) == "" {
		return BackupJob{}, "", fmt.Errorf("Share %q has no folder path", share.Name)
	}
	source, sourceReal, err := resolveExistingDir(share.Path)
	if err != nil {
		return BackupJob{}, "", fmt.Errorf("Share folder is not available: %s", oneLine(err))
	}
	dest, destReal, err := resolveExistingDir(rawDest)
	if err != nil {
		return BackupJob{}, "", err
	}
	if pathWithin(destReal, sourceReal) {
		return BackupJob{}, "", fmt.Errorf("Choose a folder outside %s", share.Name)
	}
	now := time.Now()
	return BackupJob{
		ID: fmt.Sprintf("%d", now.UnixNano()), Share: share.Name, Source: source, Destination: dest,
		State: backupRunning, Phase: "preparing", StartedAt: now,
	}, destReal, nil
}

// StartBackup reserves the single backup slot and starts copying in the
// background. The returned job is the initial state; the browser polls status.
func (s *System) StartBackup(ctx context.Context, shareName, destination string) (BackupJob, error) {
	job, destReal, err := s.planShareBackup(ctx, shareName, destination)
	if err != nil {
		return BackupJob{}, err
	}
	runCtx, cancel := context.WithCancel(context.Background())
	if err := s.backups.start(job, cancel); err != nil {
		cancel()
		return BackupJob{}, err
	}
	go s.runShareBackup(runCtx, job.ID, job.Share, destReal)
	return job, nil
}

func (s *System) BackupStatus(context.Context) (BackupStatusView, error) {
	return BackupStatusView{Job: s.backups.snapshot()}, nil
}

func (s *System) CancelBackup(context.Context) error {
	return s.backups.cancelActive()
}

func (s *System) finishShareBackup(id string, err error) {
	if errors.Is(err, context.Canceled) {
		s.backups.finish(id, backupCancelled, "")
		return
	}
	s.backups.finish(id, backupFailed, oneLine(err))
}

func (s *System) runShareBackup(ctx context.Context, id, shareName, destReal string) {
	job, ok := s.backups.get(id)
	if !ok {
		return
	}
	sourceReal, err := filepath.EvalSymlinks(job.Source)
	if err != nil {
		s.finishShareBackup(id, fmt.Errorf("Share folder is no longer available"))
		return
	}
	if pathWithin(destReal, sourceReal) {
		s.finishShareBackup(id, fmt.Errorf("Choose a folder outside %s", shareName))
		return
	}
	totalBytes, totalFiles, err := scanShareBackup(ctx, sourceReal)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			s.finishShareBackup(id, ctxErr)
			return
		}
		s.finishShareBackup(id, fmt.Errorf("Could not read %s: %s", shareName, oneLine(err)))
		return
	}
	s.backups.update(id, func(j *BackupJob) {
		j.BytesTotal = totalBytes
		j.FilesTotal = totalFiles
		j.Phase = "copying"
	})
	usage, err := statFS(destReal)
	if err != nil && !errors.Is(err, errDiskUnsupported) {
		s.finishShareBackup(id, fmt.Errorf("Could not read the destination: %s", oneLine(err)))
		return
	}
	if err == nil && totalBytes > usage.FreeBytes {
		s.finishShareBackup(id, fmt.Errorf("Not enough free space. Need %s, %s free.", backupBytes(totalBytes), backupBytes(usage.FreeBytes)))
		return
	}
	target, err := uniqueBackupPath(destReal, shareName, time.Now())
	if err != nil {
		s.finishShareBackup(id, fmt.Errorf("Could not name the backup folder: %s", oneLine(err)))
		return
	}
	s.backups.update(id, func(j *BackupJob) { j.Target = target })
	staging, err := os.MkdirTemp(destReal, ".sambista-backup-")
	if err != nil {
		s.finishShareBackup(id, fmt.Errorf("Could not create a staging folder: %s", oneLine(err)))
		return
	}
	copiedFiles := int64(0)
	err = copyBackupTree(ctx, sourceReal, staging,
		func(n int64) {
			if n > 0 {
				s.backups.update(id, func(j *BackupJob) { j.BytesDone += uint64(n) })
			}
		},
		func() {
			copiedFiles++
			s.backups.update(id, func(j *BackupJob) { j.FilesDone = copiedFiles })
		},
	)
	if err == nil {
		if err := ctx.Err(); err != nil {
			_ = os.RemoveAll(staging)
			s.finishShareBackup(id, err)
			return
		}
		if renameErr := os.Rename(staging, target); renameErr != nil {
			err = fmt.Errorf("Could not finish the backup: %s", oneLine(renameErr))
		}
	}
	if err != nil {
		_ = os.RemoveAll(staging)
		s.finishShareBackup(id, err)
		return
	}
	s.backups.update(id, func(j *BackupJob) {
		if j.BytesDone < j.BytesTotal {
			j.BytesDone = j.BytesTotal
		}
		if j.FilesDone < j.FilesTotal {
			j.FilesDone = j.FilesTotal
		}
	})
	s.backups.finish(id, backupCompleted, "")
}

// scanShareBackup counts files and apparent bytes without sending any of this
// tree data to the browser. Directories are not counted as files.
func scanShareBackup(ctx context.Context, root string) (uint64, int64, error) {
	var bytes uint64
	var files int64
	err := filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		files++
		if info.Mode().IsRegular() {
			bytes += uint64(info.Size())
		}
		return nil
	})
	return bytes, files, err
}

type backupDirMeta struct {
	path string
	mode fs.FileMode
	mod  time.Time
}

func copyBackupFile(ctx context.Context, src, dst string, mode fs.FileMode, buf []byte, onBytes func(int64), onFile func()) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode|0o600)
	if err != nil {
		return err
	}
	for {
		if err := ctx.Err(); err != nil {
			_ = out.Close()
			return err
		}
		n, readErr := in.Read(buf)
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				_ = out.Close()
				return err
			}
			if onBytes != nil {
				onBytes(int64(n))
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			_ = out.Close()
			return readErr
		}
	}
	if err := out.Close(); err != nil {
		return err
	}
	if info, err := in.Stat(); err == nil {
		_ = os.Chmod(dst, mode)
		_ = os.Chtimes(dst, info.ModTime(), info.ModTime())
	}
	if onFile != nil {
		onFile()
	}
	return nil
}

// copyBackupTree copies one source file at a time and checks cancellation
// between reads. The caller removes staging on an error or cancellation.
func copyBackupTree(ctx context.Context, root, dest string, onBytes func(int64), onFile func()) error {
	rootInfo, err := os.Stat(root)
	if err != nil {
		return err
	}
	buf := make([]byte, 128*1024)
	var dirs []backupDirMeta
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if path == root {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		out := filepath.Join(dest, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			if err := os.Mkdir(out, info.Mode().Perm()|0o700); err != nil {
				return err
			}
			dirs = append(dirs, backupDirMeta{out, info.Mode().Perm(), info.ModTime()})
			return nil
		case info.Mode()&os.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			if err := os.Symlink(link, out); err != nil {
				return err
			}
			if onFile != nil {
				onFile()
			}
			return nil
		case info.Mode().IsRegular():
			return copyBackupFile(ctx, path, out, info.Mode().Perm(), buf, onBytes, onFile)
		default:
			return fmt.Errorf("Unsupported file type: %s", rel)
		}
	})
	if err != nil {
		return err
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		_ = os.Chmod(dirs[i].path, dirs[i].mode)
		_ = os.Chtimes(dirs[i].path, dirs[i].mod, dirs[i].mod)
	}
	_ = os.Chtimes(dest, rootInfo.ModTime(), rootInfo.ModTime())
	return nil
}
