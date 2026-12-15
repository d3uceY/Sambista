//go:build linux

package samba

import (
	"fmt"
	"syscall"
)

func statFS(path string) (fsUsage, error) {
	var st syscall.Stat_t
	if err := syscall.Stat(path, &st); err != nil {
		return fsUsage{}, fmt.Errorf("stat %s: %w", path, err)
	}
	var sf syscall.Statfs_t
	if err := syscall.Statfs(path, &sf); err != nil {
		return fsUsage{}, fmt.Errorf("statfs %s: %w", path, err)
	}
	blockSize := uint64(sf.Frsize)
	if blockSize == 0 {
		blockSize = uint64(sf.Bsize)
	}
	total := sf.Blocks * blockSize
	free := sf.Bavail * blockSize
	if free > total {
		free = total
	}
	return fsUsage{
		ID:         uint64(st.Dev),
		TotalBytes: total,
		UsedBytes:  total - free,
		FreeBytes:  free,
	}, nil
}
