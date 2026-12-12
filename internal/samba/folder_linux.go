//go:build linux

package samba

import (
	"fmt"
	"os"
	"os/user"
	"strconv"
	"syscall"
)

func folderInfo(path string) FolderInfo {
	st, err := os.Stat(path)
	if err != nil || !st.IsDir() {
		return FolderInfo{}
	}
	info := FolderInfo{Exists: true, Mode: fmt.Sprintf("%04o", st.Mode().Perm())}
	if sys, ok := st.Sys().(*syscall.Stat_t); ok {
		if u, err := user.LookupId(strconv.Itoa(int(sys.Uid))); err == nil {
			info.Owner = u.Username
		}
		if g, err := user.LookupGroupId(strconv.Itoa(int(sys.Gid))); err == nil {
			info.Group = g.Name
		}
	}
	return info
}

func applyFolder(path, owner, group, mode string) error {
	uid, gid := -1, -1
	if owner != "" {
		u, err := user.Lookup(owner)
		if err != nil {
			return fmt.Errorf("owner %q: %w", owner, err)
		}
		uid, _ = strconv.Atoi(u.Uid)
		if group == "" {
			gid, _ = strconv.Atoi(u.Gid)
		}
	}
	if group != "" {
		g, err := user.LookupGroup(group)
		if err != nil {
			return fmt.Errorf("group %q: %w", group, err)
		}
		gid, _ = strconv.Atoi(g.Gid)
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
	if owner == "" && group == "" {
		return nil
	}
	if err := os.Chown(path, uid, gid); err != nil {
		return fmt.Errorf("chown: %w", err)
	}
	return nil
}
