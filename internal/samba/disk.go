package samba

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var errDiskUnsupported = errors.New("disk usage needs Linux")

// fsUsage is one filesystem reading from statfs, grouped by device ID.
type fsUsage struct {
	ID         uint64
	TotalBytes uint64
	UsedBytes  uint64
	FreeBytes  uint64
}

type statFSFunc func(path string) (fsUsage, error)

// DiskView is a fresh reading of filesystem capacity and share folder sizes.
// It is never cached: each DiskUsage call rescans the shares.
type DiskView struct {
	SampledAt   time.Time        `json:"sampled_at"`
	Filesystems []DiskFilesystem `json:"filesystems"`
	Notice      string           `json:"notice,omitempty"`
}

// DiskFilesystem is one filesystem with the shares that live on it. UsedBytes
// is TotalBytes - FreeBytes, where free is what non-root users can still write
// (statfs f_bavail). OtherBytes is use that no listed share accounts for.
type DiskFilesystem struct {
	TotalBytes  uint64       `json:"total_bytes"`
	UsedBytes   uint64       `json:"used_bytes"`
	FreeBytes   uint64       `json:"free_bytes"`
	UsedPercent float64      `json:"used_percent"`
	OtherBytes  uint64       `json:"other_bytes"`
	Folders     []DiskFolder `json:"folders"`
}

// DiskFolder is the apparent size of one share folder. Error is set when the
// walk failed; UsedBytes is then zero rather than a partial count.
type DiskFolder struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	UsedBytes uint64 `json:"used_bytes"`
	Error     string `json:"error,omitempty"`
}

// DiskUsage measures the current filesystem and share folder usage. Shares on
// the same filesystem are grouped so the sizes add up to that filesystem once.
func (s *System) DiskUsage(ctx context.Context) (DiskView, error) {
	shares, err := s.Shares(ctx)
	if err != nil {
		return DiskView{}, err
	}
	return measureDiskUsage(ctx, shares, statFS)
}

func measureDiskUsage(ctx context.Context, shares []Share, stat statFSFunc) (DiskView, error) {
	view := DiskView{SampledAt: time.Now(), Filesystems: []DiskFilesystem{}}
	byDevice := make(map[uint64]int)
	var unmeasured []string

	for _, share := range shares {
		if err := ctx.Err(); err != nil {
			return DiskView{}, err
		}
		if share.Path == "" {
			unmeasured = append(unmeasured, share.Name)
			continue
		}
		usage, err := stat(share.Path)
		if err != nil {
			if errors.Is(err, errDiskUnsupported) {
				return DiskView{SampledAt: time.Now(), Filesystems: []DiskFilesystem{}, Notice: "Disk usage is only available on Linux."}, nil
			}
			unmeasured = append(unmeasured, share.Name)
			continue
		}
		index, ok := byDevice[usage.ID]
		if !ok {
			index = len(view.Filesystems)
			byDevice[usage.ID] = index
			used := usage.UsedBytes
			if usage.FreeBytes >= usage.TotalBytes {
				used = 0
			}
			view.Filesystems = append(view.Filesystems, DiskFilesystem{
				TotalBytes: usage.TotalBytes,
				UsedBytes:  used,
				FreeBytes:  usage.FreeBytes,
				Folders:    []DiskFolder{},
			})
		}
		folder := DiskFolder{Name: share.Name, Path: share.Path}
		size, err := dirSize(ctx, share.Path)
		if ctx.Err() != nil {
			return DiskView{}, ctx.Err()
		}
		if err != nil {
			folder.Error = oneLine(err)
		} else {
			folder.UsedBytes = size
		}
		view.Filesystems[index].Folders = append(view.Filesystems[index].Folders, folder)
	}

	var notes []string
	if len(unmeasured) > 0 {
		notes = append(notes, "Could not measure "+strings.Join(unmeasured, ", ")+".")
	}
	for i := range view.Filesystems {
		f := &view.Filesystems[i]
		sort.Slice(f.Folders, func(a, b int) bool {
			fa, fb := f.Folders[a], f.Folders[b]
			if (fa.Error == "") != (fb.Error == "") {
				return fa.Error == ""
			}
			if fa.UsedBytes != fb.UsedBytes {
				return fa.UsedBytes > fb.UsedBytes
			}
			return fa.Name < fb.Name
		})
		var measured uint64
		for _, folder := range f.Folders {
			measured += folder.UsedBytes
		}
		if measured > f.UsedBytes {
			notes = append(notes, "Folder sizes exceed reported filesystem use.")
		} else {
			f.OtherBytes = f.UsedBytes - measured
		}
		if f.TotalBytes > 0 {
			f.UsedPercent = round1(float64(f.UsedBytes) / float64(f.TotalBytes) * 100)
		}
	}
	view.Notice = strings.Join(notes, " ")
	return view, nil
}

// dirSize sums regular file sizes below root without following symlinks. This
// is apparent size, the same measure as du --apparent-size, not disk blocks.
func dirSize(ctx context.Context, root string) (uint64, error) {
	// WalkDir uses Lstat on the root, so a share path that is itself a symlink
	// would be treated as a non-directory and silently report zero. Resolve the
	// root only; symlinks below it stay unfollowed.
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return 0, err
	}
	var size uint64
	entries := 0
	err = filepath.WalkDir(resolved, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		entries++
		if entries%256 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Size() > 0 {
			size += uint64(info.Size())
		}
		return nil
	})
	return size, err
}
