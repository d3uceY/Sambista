//go:build linux

package samba

import (
	"errors"
	"path/filepath"
	"syscall"
)

// Keep the persistent descriptor cache well below systemd's usual 1024 fd
// limit. Extra processes fall back to one open/read/close per sample.
const maxCachedProcFiles = 384

type procFD struct {
	fd  int
	gen uint64
}

// procFDCache keeps /proc/<pid>/stat descriptors open across samples. Reading
// a persistent descriptor with pread avoids two syscalls per process per tick;
// an exited process makes the fd fail with ESRCH and is reopened if the PID
// now belongs to a new task. execed tasks keep the same starttime and fd, so
// name/stat changes are still read from the same descriptor.
type procFDCache struct {
	gen   uint64
	files map[int]*procFD
}

func (c *procFDCache) beginScan() {
	c.gen++
}

func (c *procFDCache) read(pid int, root, dirName, fileName string, buf []byte) ([]byte, error) {
	if c.files == nil {
		c.files = make(map[int]*procFD, 256)
	}
	if e := c.files[pid]; e != nil {
		n, err := preadStat(e.fd, buf)
		if err == nil && n > 0 {
			e.gen = c.gen
			return buf[:n], nil
		}
		syscall.Close(e.fd)
		delete(c.files, pid)
	}
	path := filepath.Join(root, dirName, fileName)
	if len(c.files) >= maxCachedProcFiles {
		return readProcFile(path, buf)
	}
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	n, err := preadStat(fd, buf)
	if err != nil || n <= 0 {
		syscall.Close(fd)
		if err != nil {
			return nil, err
		}
		return nil, errors.New("empty process stat")
	}
	c.files[pid] = &procFD{fd: fd, gen: c.gen}
	return buf[:n], nil
}

func (c *procFDCache) endScan() {
	for pid, e := range c.files {
		if e.gen != c.gen {
			syscall.Close(e.fd)
			delete(c.files, pid)
		}
	}
}

func preadStat(fd int, buf []byte) (int, error) {
	for {
		n, err := syscall.Pread(fd, buf, 0)
		if err != syscall.EINTR {
			return n, err
		}
	}
}
