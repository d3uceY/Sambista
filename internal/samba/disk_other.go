//go:build !linux

package samba

func statFS(string) (fsUsage, error) {
	return fsUsage{}, errDiskUnsupported
}
