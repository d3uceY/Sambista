package samba

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

// Demo serves sample data for screenshots and for trying the UI without Samba.
type Demo struct {
	mu       sync.Mutex
	shares   []Share
	users    []User
	sessions []Session
	open     int
	locks    int
	boot     bool
	backups  []Backup
}

func NewDemo() *Demo {
	now := time.Now()
	return &Demo{
		shares: []Share{
			{Name: "NAS", Path: "/srv/nas", Comment: "Home NAS storage", Browseable: true, ReadOnly: false, ValidUsers: "deuce", CreateMask: "0664", DirectoryMask: "0775", Folder: FolderInfo{Exists: true, Owner: "deuce", Group: "deuce", Mode: "0755"}},
			{Name: "Documents", Path: "/srv/documents", Comment: "Team documents", Browseable: true, ReadOnly: false, ValidUsers: "@staff", WriteList: "@staff", CreateMask: "0660", DirectoryMask: "0770", Folder: FolderInfo{Exists: true, Owner: "deuce", Group: "staff", Mode: "0770"}},
			{Name: "Media", Path: "/srv/media", Comment: "Films and music", Browseable: true, ReadOnly: true, ValidUsers: "@staff, deuce", Folder: FolderInfo{Exists: true, Owner: "deuce", Group: "media", Mode: "0755"}},
			{Name: "Dropbox", Path: "/srv/dropbox", Comment: "Shared drop folder", Browseable: true, ReadOnly: false, GuestOK: true, CreateMask: "0666", DirectoryMask: "0777", Folder: FolderInfo{Exists: true, Owner: "deuce", Group: "deuce", Mode: "0777"}},
		},
		users: []User{
			{Name: "deuce", FullName: "Deuce Alvarez", Status: "Active"},
			{Name: "mira", FullName: "Mira Chen", Status: "Active"},
			{Name: "studio", FullName: "Studio account", Status: "Disabled", Disabled: true},
		},
		sessions: []Session{
			{User: "deuce", Group: "deuce", Machine: "DEUCE-LAPTOP", Host: "deuce-laptop", Protocol: "SMB3_11", Encryption: "AES-128-GCM", Signing: "AES-128-CMAC", Connected: now.Add(-35 * time.Minute).Format(time.RFC3339), Shares: []string{"NAS"}},
			{User: "mira", Group: "staff", Machine: "STUDIO-PC", Host: "studio-pc", Protocol: "SMB3_02", Encryption: "AES-128-CCM", Signing: "AES-128-CMAC", Connected: now.Add(-2*time.Hour - 10*time.Minute).Format(time.RFC3339), Shares: []string{"Documents", "Media"}},
		},
		open: 9, locks: 3, boot: true,
		backups: []Backup{
			{Name: "smb.conf.20261211-214000.000000000", Modified: now.Add(-2 * time.Hour), Size: 9210},
			{Name: "smb.conf.20261210-193000.000000000", Modified: now.Add(-28 * time.Hour), Size: 9102},
		},
	}
}

func (d *Demo) Shares(context.Context) ([]Share, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := append([]Share(nil), d.shares...)
	for i := range out {
		if out[i].Folder == (FolderInfo{}) {
			out[i].Folder = FolderInfo{Exists: true, Owner: "deuce", Group: "deuce", Mode: "0755"}
		}
	}
	return out, nil
}

func (d *Demo) CreateShare(_ context.Context, in ShareInput) ([]string, error) {
	in = in.normalized()
	if err := validateShare(in); err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, s := range d.shares {
		if s.Name == in.Name {
			return nil, fmt.Errorf("share %q already exists", in.Name)
		}
	}
	owner := in.Owner
	if owner == "" {
		owner = defaultOwner(in.ValidUsers)
	}
	mode := in.DirMode
	if mode == "" {
		mode = "0755"
	}
	group := in.Group
	if group == "" {
		group = owner
	}
	d.shares = append(d.shares, Share{
		Name: in.Name, Path: in.Path, Comment: in.Comment, Browseable: in.Browseable,
		ReadOnly: in.ReadOnly, GuestOK: in.GuestOK, ValidUsers: in.ValidUsers,
		WriteList: in.WriteList, CreateMask: in.CreateMask, DirectoryMask: in.DirectoryMask, ForceGroup: in.ForceGroup,
		Folder: FolderInfo{Exists: true, Owner: owner, Group: group, Mode: mode},
	})
	return nil, nil
}

func (d *Demo) UpdateShare(_ context.Context, name string, in ShareInput) ([]string, error) {
	in = in.normalized()
	in.Name = name
	if err := validateShare(in); err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for i, s := range d.shares {
		if s.Name == name {
			folder := s.Folder
			if in.ApplyPerms {
				owner := in.Owner
				if owner == "" {
					owner = defaultOwner(in.ValidUsers)
				}
				mode := in.DirMode
				if mode == "" {
					mode = "0755"
				}
				group := in.Group
				if group == "" {
					group = owner
				}
				folder = FolderInfo{Exists: true, Owner: owner, Group: group, Mode: mode}
			}
			d.shares[i] = Share{
				Name: name, Path: in.Path, Comment: in.Comment, Browseable: in.Browseable,
				ReadOnly: in.ReadOnly, GuestOK: in.GuestOK, ValidUsers: in.ValidUsers,
				WriteList: in.WriteList, CreateMask: in.CreateMask, DirectoryMask: in.DirectoryMask, ForceGroup: in.ForceGroup,
				Folder: folder,
			}
			return nil, nil
		}
	}
	return nil, fmt.Errorf("share %q not found", name)
}

func (d *Demo) DeleteShare(_ context.Context, name string) ([]string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i, s := range d.shares {
		if s.Name == name {
			d.shares = append(d.shares[:i], d.shares[i+1:]...)
			return nil, nil
		}
	}
	return nil, fmt.Errorf("share %q not found", name)
}

func (d *Demo) Users(context.Context) (UsersView, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return UsersView{Users: append([]User(nil), d.users...)}, nil
}

func (d *Demo) CreateUser(_ context.Context, name, password string, _ bool) error {
	if err := validateUser(name, password); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, u := range d.users {
		if u.Name == name {
			return errors.New("user already exists")
		}
	}
	d.users = append(d.users, User{Name: name, Status: "Active"})
	sort.Slice(d.users, func(i, j int) bool { return d.users[i].Name < d.users[j].Name })
	return nil
}

func (d *Demo) SetPassword(_ context.Context, name, password string) error {
	if err := validateUser(name, password); err != nil {
		return err
	}
	for _, u := range d.users {
		if u.Name == name {
			return nil
		}
	}
	return errors.New("user not found")
}

func (d *Demo) SetUserEnabled(_ context.Context, name string, enabled bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i, u := range d.users {
		if u.Name == name {
			d.users[i].Disabled = !enabled
			if enabled {
				d.users[i].Status = "Active"
			} else {
				d.users[i].Status = "Disabled"
			}
			return nil
		}
	}
	return errors.New("user not found")
}

func (d *Demo) DeleteUser(_ context.Context, name string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i, u := range d.users {
		if u.Name == name {
			d.users = append(d.users[:i], d.users[i+1:]...)
			return nil
		}
	}
	return errors.New("user not found")
}

func (d *Demo) Activity(context.Context) (ActivityView, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return ActivityView{
		Sessions:  append([]Session(nil), d.sessions...),
		OpenFiles: d.open,
		Locks:     d.locks,
	}, nil
}

func (d *Demo) Overview(context.Context) (Overview, error) {
	shares, _ := d.Shares(context.Background())
	users, _ := d.Users(context.Background())
	act, _ := d.Activity(context.Background())
	return Overview{
		Host: Host{
			Name: "deuce-HP-EliteBook", OS: "Linux Mint 22.3", Samba: "4.19.5",
			Addresses: []string{"192.168.100.74"}, Root: true,
		},
		Service: Service{
			Smbd:    Daemon{State: "active", Active: true, Enabled: d.boot},
			Nmbd:    Daemon{State: "active", Active: true, Enabled: d.boot},
			Version: "4.19.5",
		},
		Config: ConfigInfo{
			Path: "/etc/samba/smb.conf", Modified: time.Now().Add(-2 * time.Hour), Valid: true,
			Warnings: []string{"WARNING: The 'netbios name' is too long (max. 15 chars)."},
			Backup:   "/var/lib/sambista/backups/smb.conf.20261211-214000.000000000",
			Backups:  append([]Backup(nil), d.backups...),
		},
		Counts: Counts{
			Shares: len(shares), Users: len(users.Users), Sessions: len(act.Sessions),
			OpenFiles: act.OpenFiles, Locks: act.Locks,
		},
		Shares: shares, Activity: act, CheckedAt: time.Now(),
	}, nil
}

func (d *Demo) TestConfig(context.Context) (ConfigCheck, error) {
	return ConfigCheck{Valid: true, Warnings: []string{"WARNING: The 'netbios name' is too long (max. 15 chars)."}}, nil
}

func (d *Demo) Reload(context.Context) error  { return nil }
func (d *Demo) Restart(context.Context) error { return nil }

func (d *Demo) SetBoot(_ context.Context, enabled bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.boot = enabled
	return nil
}

func (d *Demo) RestoreBackup(_ context.Context, name string) ([]string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, b := range d.backups {
		if b.Name == name {
			return nil, nil
		}
	}
	return nil, errors.New("backup not found")
}
