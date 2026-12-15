//go:build linux

package samba

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestDirSizeFollowsSymlinkedShareRoot(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "target")
	writeSized(t, filepath.Join(target, "a.bin"), 100)
	link := filepath.Join(base, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	got, err := dirSize(context.Background(), link)
	if err != nil {
		t.Fatal(err)
	}
	if got != 100 {
		t.Fatalf("dir size through symlinked root = %d, want 100", got)
	}
}

func TestStatFSReadsUsage(t *testing.T) {
	got, err := statFS(t.TempDir())
	if err != nil {
		t.Skipf("statfs unavailable: %v", err)
	}
	if got.TotalBytes == 0 {
		t.Fatal("total bytes is zero")
	}
	if got.UsedBytes+got.FreeBytes != got.TotalBytes {
		t.Fatalf("used %d + free %d != total %d", got.UsedBytes, got.FreeBytes, got.TotalBytes)
	}
	if got.FreeBytes > got.TotalBytes {
		t.Fatalf("free %d > total %d", got.FreeBytes, got.TotalBytes)
	}
}
