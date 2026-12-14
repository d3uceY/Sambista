//go:build linux

package samba

import (
	"os"
	"syscall"
)

// readProcFile reuses buf for the small /proc/<pid> files. Raw syscalls avoid
// an os.File allocation on the hottest sampling path; a file that fills buf
// falls back to os.ReadFile.
func readProcFile(path string, buf []byte) ([]byte, error) {
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	var n int
	for {
		n, err = syscall.Read(fd, buf)
		if err != syscall.EINTR {
			break
		}
	}
	cerr := syscall.Close(fd)
	if err != nil {
		return nil, err
	}
	if cerr != nil {
		return nil, cerr
	}
	if n == len(buf) {
		return os.ReadFile(path)
	}
	return buf[:n], nil
}
