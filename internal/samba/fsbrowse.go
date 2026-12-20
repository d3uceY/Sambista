package samba

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// dirPageSize bounds one Browse response. Only immediate child directories
// of the entered directory are read; nothing below it is returned.
const dirPageSize = 400

// MountedDisk is one user-relevant mounted filesystem shown in the folder
// picker. Size information comes from statfs, read-only state from the mount.
type MountedDisk struct {
	Name        string  `json:"name"`
	Path        string  `json:"path"`
	Source      string  `json:"source,omitempty"`
	FSType      string  `json:"fs_type,omitempty"`
	TotalBytes  uint64  `json:"total_bytes"`
	FreeBytes   uint64  `json:"free_bytes"`
	UsedPercent float64 `json:"used_percent"`
	ReadOnly    bool    `json:"read_only"`
}

type MountedDisksView struct {
	Disks  []MountedDisk `json:"disks"`
	Notice string        `json:"notice,omitempty"`
}

// BrowseEntry is one immediate child directory. Files are intentionally not
// part of the folder picker's contract.
type BrowseEntry struct {
	Name     string    `json:"name"`
	Modified time.Time `json:"modified"`
}

// DirectoryView is the current folder only. Parent is empty at /.
type DirectoryView struct {
	Path       string        `json:"path"`
	Parent     string        `json:"parent,omitempty"`
	Entries    []BrowseEntry `json:"entries"`
	Truncated  bool          `json:"truncated,omitempty"`
	ReadOnly   bool          `json:"read_only"`
	TotalBytes uint64        `json:"total_bytes"`
	FreeBytes  uint64        `json:"free_bytes"`
}

// mountRecord is the subset of /proc/self/mountinfo the picker needs.
type mountRecord struct {
	MountPoint string
	FSType     string
	Source     string
	ReadOnly   bool
}

// parseMountInfo parses the space-separated mountinfo format. Optional fields
// between the mount options and the "-" separator are ignored.
func parseMountInfo(data string) []mountRecord {
	var out []mountRecord
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		left, right, ok := strings.Cut(line, " - ")
		if !ok {
			continue
		}
		lf := strings.Fields(left)
		rf := strings.Fields(right)
		if len(lf) < 6 || len(rf) < 2 {
			continue
		}
		opts := lf[5]
		readOnly := optionHas(opts, "ro") || (len(rf) > 2 && optionHas(rf[2], "ro"))
		out = append(out, mountRecord{
			MountPoint: unescapeMount(lf[4]),
			FSType:     rf[0],
			Source:     unescapeMount(rf[1]),
			ReadOnly:   readOnly,
		})
	}
	return out
}

func optionHas(options, want string) bool {
	for _, option := range strings.Split(options, ",") {
		if option == want {
			return true
		}
	}
	return false
}

// unescapeMount decodes the octal escapes used by /proc/self/mountinfo.
func unescapeMount(value string) string {
	if !strings.Contains(value, "\\") {
		return value
	}
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		if value[i] == '\\' && i+3 < len(value) {
			if n, err := octal3(value[i+1 : i+4]); err == nil {
				b.WriteByte(byte(n))
				i += 3
				continue
			}
		}
		b.WriteByte(value[i])
	}
	return b.String()
}

func octal3(value string) (int, error) {
	n := 0
	for i := 0; i < 3; i++ {
		c := value[i]
		if c < '0' || c > '7' {
			return 0, errors.New("not octal")
		}
		n = n*8 + int(c-'0')
	}
	return n, nil
}

func mountVisible(r mountRecord) bool {
	if r.MountPoint == "" {
		return false
	}
	if r.MountPoint == "/" {
		return true
	}
	for _, prefix := range []string{"/proc", "/sys", "/dev", "/run"} {
		if r.MountPoint == prefix || strings.HasPrefix(r.MountPoint, prefix+"/") {
			return false
		}
	}
	if strings.Contains(r.MountPoint, "/snap/") || strings.HasPrefix(r.Source, "/dev/loop") {
		return false
	}
	switch r.FSType {
	case "proc", "sysfs", "devtmpfs", "devpts", "tmpfs", "cgroup", "cgroup2", "pstore",
		"securityfs", "debugfs", "tracefs", "configfs", "fusectl", "mqueue", "hugetlbfs",
		"rpc_pipefs", "bpf", "autofs", "binfmt_misc", "nsfs", "selinuxfs", "efivarfs", "squashfs":
		return false
	case "overlay":
		return r.MountPoint == "/"
	}
	return true
}

func diskLabel(mountPoint string) string {
	if mountPoint == "/" {
		return "Root filesystem"
	}
	name := filepath.Base(mountPoint)
	if name == "." || name == string(filepath.Separator) || name == "" {
		return mountPoint
	}
	return name
}

// buildMountedDisks makes the picker payload from mountinfo data. Tests call it
// with synthetic data and a stat function; System.MountedDisks uses the host.
func buildMountedDisks(data string, stat func(string) (fsUsage, error)) MountedDisksView {
	view := MountedDisksView{Disks: []MountedDisk{}}
	seen := map[string]bool{}
	for _, m := range parseMountInfo(data) {
		if !mountVisible(m) || seen[m.MountPoint] {
			continue
		}
		seen[m.MountPoint] = true
		usage, err := stat(m.MountPoint)
		if err != nil {
			continue
		}
		total := usage.TotalBytes
		free := usage.FreeBytes
		if free > total {
			free = total
		}
		used := total - free
		percent := 0.0
		if total > 0 {
			percent = round1(float64(used) / float64(total) * 100)
		}
		view.Disks = append(view.Disks, MountedDisk{
			Name: diskLabel(m.MountPoint), Path: m.MountPoint, Source: m.Source, FSType: m.FSType,
			TotalBytes: total, FreeBytes: free, UsedPercent: percent, ReadOnly: m.ReadOnly,
		})
	}
	sort.SliceStable(view.Disks, func(i, j int) bool {
		if view.Disks[i].Path == "/" {
			return true
		}
		if view.Disks[j].Path == "/" {
			return false
		}
		return view.Disks[i].Path < view.Disks[j].Path
	})
	return view
}

// MountedDisks lists user-relevant mounted filesystems. It never runs a
// subprocess: /proc/self/mountinfo and statfs are read directly.
func (s *System) MountedDisks(ctx context.Context) (MountedDisksView, error) {
	if err := ctx.Err(); err != nil {
		return MountedDisksView{}, err
	}
	if runtime.GOOS != "linux" {
		return MountedDisksView{Disks: []MountedDisk{}, Notice: "Mounted disks are only available on Linux."}, nil
	}
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return MountedDisksView{Disks: []MountedDisk{}, Notice: "Mounted disks could not be read."}, nil
	}
	return buildMountedDisks(string(data), statFS), nil
}

// readOnlyMount reports whether the most specific mount covering path is
// read-only. Unknown paths default to writable; the filesystem is authoritative.
func readOnlyMount(data, path string) bool {
	bestLen := -1
	readOnly := false
	for _, m := range parseMountInfo(data) {
		if path == m.MountPoint || strings.HasPrefix(path, strings.TrimRight(m.MountPoint, "/")+"/") {
			if len(m.MountPoint) > bestLen {
				bestLen = len(m.MountPoint)
				readOnly = m.ReadOnly
			}
		}
	}
	return readOnly
}

func localMountInfo() string {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return ""
	}
	return string(data)
}

func cleanBrowsePath(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		raw = "/"
	}
	if strings.ContainsRune(raw, 0) {
		return "", errors.New("Invalid folder path")
	}
	if strings.HasPrefix(raw, "/") {
		return path.Clean(raw), nil
	}
	if runtime.GOOS == "windows" && filepath.IsAbs(raw) {
		return filepath.Clean(raw), nil
	}
	return "", errors.New("Choose an absolute folder path")
}

func browseError(path string, err error) error {
	switch {
	case errors.Is(err, fs.ErrPermission):
		return fmt.Errorf("Permission denied for %s", path)
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("This folder is no longer available: %s", path)
	default:
		return fmt.Errorf("Could not open %s: %s", path, oneLine(err))
	}
}

// Browse reads only the directories directly inside path. No recursive scan or
// child listing is performed here; files are omitted.
func (s *System) Browse(ctx context.Context, rawPath string) (DirectoryView, error) {
	if err := ctx.Err(); err != nil {
		return DirectoryView{}, err
	}
	path, err := cleanBrowsePath(rawPath)
	if err != nil {
		return DirectoryView{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return DirectoryView{}, browseError(path, err)
	}
	if !info.IsDir() {
		return DirectoryView{}, fmt.Errorf("Not a folder: %s", path)
	}
	usage, err := statFS(path)
	if err != nil && !errors.Is(err, errDiskUnsupported) {
		return DirectoryView{}, fmt.Errorf("Could not read this disk: %s", oneLine(err))
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return DirectoryView{}, browseError(path, err)
	}
	view := DirectoryView{
		Path: path, ReadOnly: readOnlyMount(localMountInfo(), path),
		TotalBytes: usage.TotalBytes, FreeBytes: usage.FreeBytes, Entries: []BrowseEntry{},
	}
	if path != "/" {
		view.Parent = filepath.Dir(path)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if len(view.Entries) >= dirPageSize {
			view.Truncated = true
			break
		}
		item := BrowseEntry{Name: entry.Name()}
		if info, err := entry.Info(); err == nil {
			item.Modified = info.ModTime()
		}
		view.Entries = append(view.Entries, item)
	}
	sort.Slice(view.Entries, func(i, j int) bool {
		a, b := strings.ToLower(view.Entries[i].Name), strings.ToLower(view.Entries[j].Name)
		if a == b {
			return view.Entries[i].Name < view.Entries[j].Name
		}
		return a < b
	})
	return view, nil
}

// MakeDirectory creates one child directory and returns its path.
func (s *System) MakeDirectory(ctx context.Context, rawParent, rawName string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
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
	info, err := os.Stat(parent)
	if err != nil {
		return "", browseError(parent, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("Not a folder: %s", parent)
	}
	target := filepath.Join(parent, name)
	if err := os.Mkdir(target, 0o755); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return "", fmt.Errorf("A folder named %q already exists", name)
		}
		if errors.Is(err, fs.ErrPermission) {
			return "", errors.New("Permission denied. Choose another folder or ask the server admin.")
		}
		return "", fmt.Errorf("Could not create folder: %s", oneLine(err))
	}
	return target, nil
}
