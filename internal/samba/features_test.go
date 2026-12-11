package samba

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDefaultOwner(t *testing.T) {
	cases := map[string]string{
		"deuce":         "deuce",
		"@staff":        "",
		"deuce, mira":   "",
		"deuce @staff":  "",
		"":              "",
		"DOMAIN\\deuce": "",
	}
	for in, want := range cases {
		if got := defaultOwner(in); got != want {
			t.Errorf("defaultOwner(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFolderInfoAndMode(t *testing.T) {
	dir := t.TempDir()
	share := filepath.Join(dir, "share")
	if err := os.Mkdir(share, 0755); err != nil {
		t.Fatal(err)
	}
	if err := applyFolder(share, "", "", "0750"); err != nil {
		t.Fatal(err)
	}
	info := folderInfo(share)
	if !info.Exists {
		t.Fatal("folder should exist")
	}
	if runtime.GOOS == "linux" && info.Mode != "0750" {
		t.Fatalf("mode = %q, want 0750", info.Mode)
	}
	if missing := folderInfo(filepath.Join(dir, "missing")); missing.Exists {
		t.Fatal("missing folder reported as existing")
	}
}

func TestCreateShareCreatesFolder(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "smb.conf")
	if err := os.WriteFile(configPath, []byte("[global]\n"), 0644); err != nil {
		t.Fatal(err)
	}
	oldReload := reloadConfig
	reloadConfig = func() error { return nil }
	defer func() { reloadConfig = oldReload }()

	s := NewSystem(configPath, dir)
	s.Validator = func(string) ([]string, error) { return nil, nil }
	sharePath := filepath.Join(dir, "share")
	if _, err := s.CreateShare(nil, ShareInput{Name: "Docs", Path: sharePath, Browseable: true, CreateDir: true, DirMode: "0750"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(sharePath); err != nil {
		t.Fatalf("share folder missing: %v", err)
	}
	raw, _ := os.ReadFile(configPath)
	if !strings.Contains(string(raw), "[Docs]") || !strings.Contains(string(raw), "path = "+sharePath) {
		t.Fatalf("config missing share:\n%s", raw)
	}
}

func TestRestoreBackup(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "smb.conf")
	backupDir := filepath.Join(dir, "backups")
	if err := os.Mkdir(backupDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, []byte("[global]\n server string = old\n"), 0644); err != nil {
		t.Fatal(err)
	}
	name := "smb.conf.20260101-000000.000000000"
	if err := os.WriteFile(filepath.Join(backupDir, name), []byte("[global]\n server string = restored\n"), 0600); err != nil {
		t.Fatal(err)
	}
	oldReload := reloadConfig
	reloadConfig = func() error { return nil }
	defer func() { reloadConfig = oldReload }()

	warnings, err := restoreBackup(configPath, backupDir, name, func(string) ([]string, error) { return nil, nil })
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %#v", warnings)
	}
	raw, _ := os.ReadFile(configPath)
	if !strings.Contains(string(raw), "server string = restored") {
		t.Fatalf("restore did not replace config:\n%s", raw)
	}
	list, err := listBackups(backupDir, "smb.conf")
	if err != nil || len(list) < 2 {
		t.Fatalf("expected safety backup, got %#v, %v", list, err)
	}
	if _, err := restoreBackup(configPath, backupDir, "../"+name, nil); err == nil {
		t.Fatal("path traversal should fail")
	}
	if _, err := restoreBackup(configPath, backupDir, "not-a-backup", nil); err == nil {
		t.Fatal("bad name should fail")
	}
}

func TestWriteConfigRejectsInvalid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "smb.conf")
	if err := os.WriteFile(path, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := writeConfig(path, []byte("new"), 0644, func(string) ([]string, error) {
		return nil, errors.New("bad config")
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != "old" {
		t.Fatalf("live file changed: %q", raw)
	}
}
