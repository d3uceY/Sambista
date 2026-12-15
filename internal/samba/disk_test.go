package samba

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMeasureDiskUsageGroupsSharesByFilesystem(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "a")
	b := filepath.Join(root, "b")
	c := filepath.Join(root, "c")
	writeSized(t, filepath.Join(a, "one.bin"), 100)
	writeSized(t, filepath.Join(a, "sub", "two.bin"), 50)
	writeSized(t, filepath.Join(b, "three.bin"), 200)
	writeSized(t, filepath.Join(c, "four.bin"), 40)

	shares := []Share{
		{Name: "Beta", Path: b},
		{Name: "Alpha", Path: a},
		{Name: "Other", Path: c},
		{Name: "Missing", Path: filepath.Join(root, "missing")},
		{Name: "NoPath"},
	}
	stat := func(path string) (fsUsage, error) {
		switch path {
		case a, b:
			return fsUsage{ID: 7, TotalBytes: 1000, UsedBytes: 600, FreeBytes: 400}, nil
		case c:
			return fsUsage{ID: 9, TotalBytes: 500, UsedBytes: 300, FreeBytes: 200}, nil
		default:
			return fsUsage{}, os.ErrNotExist
		}
	}

	view, err := measureDiskUsage(context.Background(), shares, stat)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Filesystems) != 2 {
		t.Fatalf("filesystems = %d, want 2", len(view.Filesystems))
	}
	first := view.Filesystems[0]
	if first.TotalBytes != 1000 || first.UsedBytes != 600 || first.FreeBytes != 400 || first.UsedPercent != 60 {
		t.Fatalf("first filesystem = %#v", first)
	}
	if len(first.Folders) != 2 || first.Folders[0].Name != "Beta" || first.Folders[0].UsedBytes != 200 || first.Folders[1].Name != "Alpha" || first.Folders[1].UsedBytes != 150 {
		t.Fatalf("first folders = %#v", first.Folders)
	}
	if first.OtherBytes != 250 {
		t.Fatalf("other bytes = %d, want 250", first.OtherBytes)
	}
	second := view.Filesystems[1]
	if len(second.Folders) != 1 || second.Folders[0].Name != "Other" || second.Folders[0].UsedBytes != 40 || second.OtherBytes != 260 {
		t.Fatalf("second filesystem = %#v", second)
	}
	if !strings.Contains(view.Notice, "Missing") || !strings.Contains(view.Notice, "NoPath") {
		t.Fatalf("notice = %q", view.Notice)
	}
	if strings.Count(view.Notice, "Alpha") != 0 {
		t.Fatalf("measured share named in notice: %q", view.Notice)
	}
}

func TestMeasureDiskUsageUnsupported(t *testing.T) {
	shares := []Share{{Name: "Alpha", Path: t.TempDir()}}
	stat := func(string) (fsUsage, error) { return fsUsage{}, errDiskUnsupported }
	view, err := measureDiskUsage(context.Background(), shares, stat)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Filesystems) != 0 || !strings.Contains(view.Notice, "Linux") {
		t.Fatalf("view = %#v", view)
	}
}

func TestMeasureDiskUsageCancelled(t *testing.T) {
	shares := []Share{{Name: "Alpha", Path: t.TempDir()}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	stat := func(string) (fsUsage, error) { return fsUsage{ID: 1, TotalBytes: 10, FreeBytes: 5, UsedBytes: 5}, nil }
	if _, err := measureDiskUsage(ctx, shares, stat); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context canceled", err)
	}
}

func TestDirSizeSumsRegularFiles(t *testing.T) {
	root := t.TempDir()
	writeSized(t, filepath.Join(root, "a.bin"), 3)
	writeSized(t, filepath.Join(root, "nested", "b.bin"), 5)
	writeSized(t, filepath.Join(root, "nested", "deeper", "c.bin"), 7)
	got, err := dirSize(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if got != 15 {
		t.Fatalf("dir size = %d, want 15", got)
	}
}

func writeSized(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}
