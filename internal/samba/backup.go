package samba

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func listBackups(dir, prefix string) ([]Backup, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []Backup{}, nil
		}
		return nil, err
	}
	out := []Backup{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), prefix+".") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, Backup{Name: e.Name(), Modified: info.ModTime(), Size: info.Size()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name > out[j].Name })
	return out, nil
}

func restoreBackup(configPath, dir, name string, validate func(string) ([]string, error)) ([]string, error) {
	prefix := filepath.Base(configPath)
	if name == "" || name != filepath.Base(name) || strings.ContainsAny(name, "/\\") || !strings.HasPrefix(name, prefix+".") {
		return nil, errors.New("invalid backup name")
	}
	src := filepath.Join(dir, name)
	data, err := os.ReadFile(src)
	if err != nil {
		return nil, err
	}
	mode := os.FileMode(0644)
	if st, err := os.Stat(configPath); err == nil {
		mode = st.Mode().Perm()
	}
	if err := backupFile(configPath, dir); err != nil {
		return nil, fmt.Errorf("backup current config: %w", err)
	}
	warnings, err := writeConfig(configPath, data, mode, validate)
	if err != nil {
		return warnings, err
	}
	if err := reloadConfig(); err != nil {
		warnings = append(warnings, "Restored. Samba reload failed: "+err.Error())
	}
	return warnings, nil
}

// Backups lists timestamped smb.conf copies, newest first.
func (s *System) Backups(context.Context) ([]Backup, error) {
	return listBackups(s.backupDir(), filepath.Base(s.ConfigPath))
}

// RestoreBackup replaces smb.conf with a named backup after validation.
func (s *System) RestoreBackup(_ context.Context, name string) ([]string, error) {
	return restoreBackup(s.ConfigPath, s.backupDir(), name, s.validate)
}
