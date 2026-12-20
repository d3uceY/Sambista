package samba

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseMountInfoDecodesEscapesAndOptions(t *testing.T) {
	data := "100 29 0:30 / /proc rw,nosuid - proc proc rw\n" +
		"101 29 8:1 / /mnt/backup\\040drive rw,relatime shared:4 master:2 - ext4 /dev/sdb1 rw\n" +
		"102 29 8:2 / /mnt/ro ro,noatime - xfs /dev/sdc1 rw\n"
	mounts := parseMountInfo(data)
	if len(mounts) != 3 {
		t.Fatalf("mounts = %d", len(mounts))
	}
	if mounts[0].FSType != "proc" || mounts[0].ReadOnly {
		t.Fatalf("first mount = %#v", mounts[0])
	}
	if mounts[1].MountPoint != "/mnt/backup drive" || mounts[1].Source != "/dev/sdb1" || mounts[1].ReadOnly {
		t.Fatalf("escaped mount = %#v", mounts[1])
	}
	if !mounts[2].ReadOnly {
		t.Fatal("read-only mount was parsed writable")
	}
}

func TestBuildMountedDisksFiltersVirtualAndLoopMounts(t *testing.T) {
	data := strings.Join([]string{
		"10 1 0:30 / / rw - ext4 /dev/root rw",
		"11 10 0:31 / /proc rw - proc proc rw",
		"12 10 8:1 / /mnt/data rw - ext4 /dev/sdb1 rw",
		"13 10 8:2 / /mnt/ro ro - xfs /dev/sdc1 rw",
		"14 10 7:0 / /snap/core ro - squashfs /dev/loop0 ro",
		"15 10 0:32 / /run rw - tmpfs tmpfs rw",
		"16 10 8:3 / /mnt/other rw - ext4 /dev/loop7 rw",
	}, "\n")
	usage := map[string]fsUsage{
		"/":          {TotalBytes: 1000, UsedBytes: 400, FreeBytes: 600},
		"/mnt/data":  {TotalBytes: 2000, UsedBytes: 500, FreeBytes: 1500},
		"/mnt/ro":    {TotalBytes: 4000, UsedBytes: 3000, FreeBytes: 1000},
		"/mnt/other": {TotalBytes: 9999, FreeBytes: 1},
	}
	view := buildMountedDisks(data, func(path string) (fsUsage, error) {
		u, ok := usage[path]
		if !ok {
			return fsUsage{}, os.ErrNotExist
		}
		return u, nil
	})
	if len(view.Disks) != 3 {
		t.Fatalf("disks = %#v", view.Disks)
	}
	if view.Disks[0].Path != "/" || view.Disks[0].Name != "Root filesystem" {
		t.Fatalf("root disk = %#v", view.Disks[0])
	}
	if view.Disks[1].Name != "data" || view.Disks[1].UsedPercent != 25 {
		t.Fatalf("data disk = %#v", view.Disks[1])
	}
	if !view.Disks[2].ReadOnly || view.Disks[2].FreeBytes != 1000 {
		t.Fatalf("read-only disk = %#v", view.Disks[2])
	}
	for _, d := range view.Disks {
		if d.Path == "/proc" || d.Path == "/run" || d.Path == "/snap/core" || d.Path == "/mnt/other" {
			t.Fatalf("virtual mount leaked: %#v", d)
		}
	}
}

func TestReadOnlyMountUsesMostSpecificMount(t *testing.T) {
	data := "1 0 8:1 / / ro - ext4 /dev/sda1 ro\n" +
		"2 1 8:2 / /mnt/data rw - ext4 /dev/sdb1 rw\n" +
		"3 1 8:3 / /mnt/ro ro - xfs /dev/sdc1 rw\n"
	if readOnlyMount(data, "/mnt/data/projects") {
		t.Fatal("child rw mount inherited root ro")
	}
	if !readOnlyMount(data, "/mnt/ro/private") {
		t.Fatal("read-only child mount not detected")
	}
	if !readOnlyMount(data, "/somewhere") {
		t.Fatal("root ro mount not detected")
	}
}

func TestBrowseReturnsOnlyImmediateChildDirectories(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"zeta", "alpha", "alpha/inner"} {
		if err := os.MkdirAll(filepath.Join(root, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "notes.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	view, err := (&System{}).Browse(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Entries) != 2 || view.Entries[0].Name != "alpha" || view.Entries[1].Name != "zeta" {
		t.Fatalf("entries = %#v", view.Entries)
	}
	for _, e := range view.Entries {
		if e.Name == "inner" || e.Name == "notes.txt" {
			t.Fatalf("browse was not immediate-only: %#v", view.Entries)
		}
	}
	if view.Parent == "" {
		t.Fatal("non-root folder has no parent")
	}
	if _, err := (&System{}).Browse(context.Background(), filepath.Join(root, "notes.txt")); err == nil {
		t.Fatal("browsing a file should fail")
	}
}

func TestBrowseTruncatesHugeDirectory(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < dirPageSize+3; i++ {
		if err := os.Mkdir(filepath.Join(root, "dir-"+strings.Repeat("x", i%3)+time.Duration(i).String()), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	view, err := (&System{}).Browse(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Entries) != dirPageSize || !view.Truncated {
		t.Fatalf("entries = %d truncated = %v", len(view.Entries), view.Truncated)
	}
}

func TestMakeDirectoryValidatesNameAndCreatesOnce(t *testing.T) {
	root := t.TempDir()
	sys := &System{}
	for _, name := range []string{"", " ", "a/b", "..", "."} {
		if _, err := sys.MakeDirectory(context.Background(), root, name); err == nil {
			t.Fatalf("name %q should be rejected", name)
		}
	}
	created, err := sys.MakeDirectory(context.Background(), root, "Reports")
	if err != nil {
		t.Fatal(err)
	}
	if created != filepath.Join(root, "Reports") {
		t.Fatalf("created = %q", created)
	}
	if _, err := sys.MakeDirectory(context.Background(), root, "Reports"); err == nil {
		t.Fatal("duplicate folder should fail")
	}
	if _, err := os.Stat(created); err != nil {
		t.Fatalf("created folder missing: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := sys.Browse(ctx, root); err == nil {
		t.Fatal("cancelled Browse should fail")
	}
}

func TestDemoFolderPickerIsLazyAndMutable(t *testing.T) {
	d := NewDemo()
	ctx := context.Background()
	view, err := d.MountedDisks(ctx)
	if err != nil || len(view.Disks) != 4 {
		t.Fatalf("demo disks = %#v err = %v", view.Disks, err)
	}
	srv, err := d.Browse(ctx, "/srv")
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(srv.Entries))
	for _, e := range srv.Entries {
		names = append(names, e.Name)
	}
	if got := strings.Join(names, ","); got != "documents,dropbox,media,nas" {
		t.Fatalf("immediate /srv children = %s", got)
	}
	created, err := d.MakeDirectory(ctx, "/srv/nas", "Reports")
	if err != nil || created != "/srv/nas/Reports" {
		t.Fatalf("demo mkdir = %q %v", created, err)
	}
	nas, err := d.Browse(ctx, "/srv/nas")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range nas.Entries {
		if e.Name == "Reports" {
			found = true
		}
	}
	if !found {
		t.Fatal("new demo folder missing from immediate list")
	}
	if _, err := d.MakeDirectory(ctx, "/srv/nas", "Reports"); err == nil {
		t.Fatal("duplicate demo folder should fail")
	}
}
