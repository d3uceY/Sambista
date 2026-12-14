//go:build linux

package samba

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestProcFDCacheReusesAndPrunes(t *testing.T) {
	root := t.TempDir()
	statPath := filepath.Join(root, "100", "stat")
	if err := os.MkdirAll(filepath.Dir(statPath), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(ticks uint64) {
		t.Helper()
		if err := os.WriteFile(statPath, []byte(procStatLine(100, "app", ticks, 0, 400)+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(10)

	cache := &procFDCache{}
	buf := make([]byte, 8*1024)
	cache.beginScan()
	first, err := cache.read(100, root, "100", "stat", buf)
	if err != nil {
		t.Fatal(err)
	}
	_, ticks1, _, err := parseProcStatBytes(first)
	if err != nil || ticks1 != 10 {
		t.Fatalf("first = ticks %d err %v", ticks1, err)
	}
	entry := cache.files[100]
	if entry == nil {
		t.Fatal("descriptor was not cached")
	}
	cache.endScan()

	write(12)
	cache.beginScan()
	second, err := cache.read(100, root, "100", "stat", buf)
	if err != nil {
		t.Fatal(err)
	}
	_, ticks2, _, err := parseProcStatBytes(second)
	if err != nil || ticks2 != 12 {
		t.Fatalf("second = ticks %d err %v", ticks2, err)
	}
	if cache.files[100] != entry || cache.files[100].fd != entry.fd {
		t.Fatal("descriptor was not reused across scans")
	}
	cache.endScan()

	// A scan that no longer sees the PID must close its descriptor.
	cache.beginScan()
	cache.endScan()
	if len(cache.files) != 0 {
		t.Fatalf("stale descriptor retained: %#v", cache.files)
	}
	if _, err := syscall.Pread(entry.fd, buf, 0); !errors.Is(err, syscall.EBADF) {
		t.Fatalf("stale descriptor was not closed: %v", err)
	}
}
