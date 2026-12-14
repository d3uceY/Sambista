//go:build !linux

package samba

import (
	"io"
	"os"
)

// readProcFile reuses buf for the small /proc/<pid> files instead of letting
// os.ReadFile allocate a fresh buffer for every PID.
func readProcFile(path string, buf []byte) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	n, rerr := f.Read(buf)
	cerr := f.Close()
	if rerr != nil && rerr != io.EOF {
		return nil, rerr
	}
	if cerr != nil {
		return nil, cerr
	}
	if n == len(buf) {
		return os.ReadFile(path)
	}
	return buf[:n], nil
}
