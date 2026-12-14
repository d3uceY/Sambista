//go:build !linux

package samba

import "path/filepath"

// procFDCache is a no-op outside Linux; each sample opens and closes the file.
type procFDCache struct{}

func (c *procFDCache) beginScan() {}

func (c *procFDCache) read(_ int, root, dirName, fileName string, buf []byte) ([]byte, error) {
	return readProcFile(filepath.Join(root, dirName, fileName), buf)
}

func (c *procFDCache) endScan() {}
