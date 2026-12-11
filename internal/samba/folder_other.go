//go:build !linux

package samba

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func folderInfo(path string) FolderInfo {
	st, err := os.Stat(path)
	if err != nil || !st.IsDir() {
		return FolderInfo{}
	}
	return FolderInfo{Exists: true, Mode: fmt.Sprintf("%04o", st.Mode().Perm())}
}

func applyFolder(path, owner, group, mode string) error {
	if owner != "" || group != "" {
		return errors.New("owner and group changes need Linux")
	}
	if mode != "" {
		perm, err := strconv.ParseUint(mode, 8, 32)
		if err != nil {
			return fmt.Errorf("folder mode: %w", err)
		}
		if err := os.Chmod(path, os.FileMode(perm)); err != nil {
			return fmt.Errorf("chmod: %w", err)
		}
	}
	return nil
}
