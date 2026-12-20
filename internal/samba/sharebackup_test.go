package samba

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testShareConfig(t *testing.T, source string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "smb.conf")
	body := "[global]\n   workgroup = WORKGROUP\n\n[Docs]\n   path = " + source + "\n   read only = no\n"
	body += "\n[Empty]\n   path = " + filepath.Join(t.TempDir(), "empty") + "\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(filepath.Dir(path), "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func waitForFinishedBackup(t *testing.T, status func() (BackupStatusView, error)) *BackupJob {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		view, err := status()
		if err != nil {
			t.Fatal(err)
		}
		if view.Job != nil && view.Job.State != backupRunning {
			return view.Job
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("backup did not reach a terminal state")
	return nil
}

func TestSystemBackupCopiesTreeAndCleansStaging(t *testing.T) {
	source := t.TempDir()
	dest := t.TempDir()
	if err := os.MkdirAll(filepath.Join(source, "nested"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "hello.txt"), []byte("hello backup"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "nested", "data.bin"), []byte(strings.Repeat("x", 4096)), 0o600); err != nil {
		t.Fatal(err)
	}
	sys := NewSystem(testShareConfig(t, source), t.TempDir())
	job, err := sys.StartBackup(context.Background(), "Docs", dest)
	if err != nil {
		t.Fatal(err)
	}
	final := waitForFinishedBackup(t, func() (BackupStatusView, error) {
		return sys.BackupStatus(context.Background())
	})
	if final.ID != job.ID || final.State != backupCompleted {
		t.Fatalf("final job = %#v", final)
	}
	if final.BytesTotal != uint64(4096+len("hello backup")) || final.FilesTotal != 2 || final.BytesDone != final.BytesTotal || final.FilesDone != final.FilesTotal {
		t.Fatalf("final counters = bytes %d/%d files %d/%d", final.BytesDone, final.BytesTotal, final.FilesDone, final.FilesTotal)
	}
	if !strings.HasPrefix(filepath.Base(final.Target), "Docs-") || !strings.HasPrefix(final.Target, dest) {
		t.Fatalf("target = %q", final.Target)
	}
	data, err := os.ReadFile(filepath.Join(final.Target, "hello.txt"))
	if err != nil || string(data) != "hello backup" {
		t.Fatalf("copied hello.txt = %q %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(final.Target, "nested", "data.bin")); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dest)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".sambista-backup-") {
			t.Fatalf("staging folder left behind: %s", e.Name())
		}
	}
}

func TestSystemBackupRejectsDestinationInsideSource(t *testing.T) {
	source := t.TempDir()
	inside := filepath.Join(source, "backups")
	if err := os.Mkdir(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	sys := NewSystem(testShareConfig(t, source), t.TempDir())
	if _, err := sys.StartBackup(context.Background(), "Docs", inside); err == nil || !strings.Contains(strings.ToLower(err.Error()), "outside") {
		t.Fatalf("inside-source error = %v", err)
	}
	if view, _ := sys.BackupStatus(context.Background()); view.Job != nil {
		t.Fatalf("blocked backup should not create a job: %#v", view.Job)
	}
}

func TestSystemBackupRejectsSecondJobAndCancelsCleanly(t *testing.T) {
	source := t.TempDir()
	dest := t.TempDir()
	large := filepath.Join(source, "large.bin")
	if err := os.WriteFile(large, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(large, 256*1024*1024); err != nil {
		t.Fatal(err)
	}
	sys := NewSystem(testShareConfig(t, source), t.TempDir())
	job, err := sys.StartBackup(context.Background(), "Docs", dest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sys.StartBackup(context.Background(), "Docs", dest); !errors.Is(err, ErrBackupRunning) {
		t.Fatalf("second backup error = %v, want ErrBackupRunning", err)
	}
	if err := sys.CancelBackup(context.Background()); err != nil {
		t.Fatal(err)
	}
	final := waitForFinishedBackup(t, func() (BackupStatusView, error) {
		return sys.BackupStatus(context.Background())
	})
	if final.ID != job.ID || final.State != backupCancelled {
		t.Fatalf("cancelled job = %#v", final)
	}
	entries, _ := os.ReadDir(dest)
	for _, e := range entries {
		t.Fatalf("cancelled backup left a copy in destination: %s", e.Name())
	}
	if err := sys.CancelBackup(context.Background()); err == nil {
		t.Fatal("cancelling when idle should fail")
	}
}

func TestDemoBackupCompletesAndRejectsLowSpace(t *testing.T) {
	d := NewDemo()
	d.backupDuration = 20 * time.Millisecond
	ctx := context.Background()
	if _, err := d.StartBackup(ctx, "Documents", "/mnt/backup/sambista"); err != nil {
		t.Fatal(err)
	}
	final := waitForFinishedBackup(t, func() (BackupStatusView, error) { return d.BackupStatus(ctx) })
	if final.State != backupCompleted || final.Target == "" || final.BytesDone != final.BytesTotal {
		t.Fatalf("demo job = %#v", final)
	}
	if _, err := d.StartBackup(ctx, "Documents", "/media/admin/Archive/exports"); err != nil {
		t.Fatal(err)
	}
	low := waitForFinishedBackup(t, func() (BackupStatusView, error) { return d.BackupStatus(ctx) })
	if low.State != backupFailed || !strings.Contains(low.Error, "free space") {
		t.Fatalf("low-space job = %#v", low)
	}
	if _, err := d.StartBackup(ctx, "Documents", "/srv/documents/backups"); err == nil {
		t.Fatal("demo should reject a destination inside the source")
	}
}
