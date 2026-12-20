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
	mu             sync.Mutex
	shares         []Share
	users          []User
	sessions       []Session
	open           int
	locks          int
	boot           bool
	backups        []Backup
	resourceTicks  uint64
	created        time.Time
	fs             *demoFS
	shareBackup    backupStore
	backupDuration time.Duration
}

func NewDemo() *Demo {
	now := time.Now()
	return &Demo{
		created:        now,
		fs:             newDemoFS(),
		backupDuration: 12 * time.Second,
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
	d.fs.ensureDir(in.Path)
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

func (d *Demo) Groups(context.Context) ([]string, error) {
	return []string{"deuce", "media", "staff"}, nil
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
		Host: demoHostInfo(),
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
		Sources: OverviewSources{Shares: true, Users: true, Activity: true},
	}, nil
}

func demoHostInfo() Host {
	return Host{
		Name: "deuce-HP-EliteBook", OS: "Linux Mint 22.3",
		DistroID: "linuxmint", DistroLogo: "linuxmint",
		Samba: "4.19.5", Addresses: []string{"192.168.100.74"}, Root: true,
	}
}

// Resources returns plausible sample data for the monitor view. The values
// change slightly on each sample so the live view can be exercised without
// reading the host's /proc.
func (d *Demo) Resources(context.Context) (ResourceView, error) {
	d.mu.Lock()
	tick := d.resourceTicks
	d.resourceTicks++
	d.mu.Unlock()

	type demoProc struct {
		name string
		pid  int
		cpu  float64
		mib  uint64
	}
	base := []demoProc{
		{"immich", 1894, 8.9, 721},
		{"immich-api", 2402, 3.1, 374},
		{"postgres", 34965, 1.6, 131},
		{"cinnamon", 1400, 1.1, 203},
		{"python", 179303, 0.9, 120},
		{"valkey-server", 1878, 0.7, 16},
		{"Xorg", 1080, 0.6, 108},
		{"smbd", 864, 0.4, 24},
		{"pipewire", 1500, 0.2, 14},
		{"sambista", 2100, 0.2, 24},
		{"nmbd", 865, 0.1, 12},
		{"sshd", 900, 0.0, 7},
	}
	factor := 0.96 + float64(tick%5)*0.02
	procs := make([]ProcessUsage, 0, len(base))
	totalCPU := 0.0
	for i, proc := range base {
		cpu := round1(proc.cpu*factor + float64((int(tick)+i)%3)*0.1)
		if cpu < 0 {
			cpu = 0
		}
		totalCPU += cpu
		procs = append(procs, ProcessUsage{
			PID: proc.pid, Name: proc.name, CPUPercent: cpu,
			MemoryBytes: proc.mib * 1024 * 1024,
		})
	}
	sort.Slice(procs, func(i, j int) bool {
		if procs[i].CPUPercent != procs[j].CPUPercent {
			return procs[i].CPUPercent > procs[j].CPUPercent
		}
		return procs[i].MemoryBytes > procs[j].MemoryBytes
	})

	totalMem := uint64(7993776) * 1024
	usedMem := uint64(2*1024*1024*1024) + uint64(900*1024*1024) + uint64(tick%4)*128*1024*1024
	totalSwap := uint64(2 * 1024 * 1024 * 1024)
	usedSwap := uint64(512*1024*1024) + uint64(tick%3)*64*1024*1024
	uptime := uint64(7*3600+48*60) + uint64(time.Since(d.created).Seconds())
	phase := float64(tick % 6)
	temps := []TemperatureReading{
		{Name: "Package id 0", Device: "coretemp", Source: "hwmon", Celsius: round1(55 + phase)},
		{Name: "Core 0", Device: "coretemp", Source: "hwmon", Celsius: round1(54 + phase)},
		{Name: "Core 1", Device: "coretemp", Source: "hwmon", Celsius: round1(53 + phase)},
		{Name: "temp1", Device: "acpitz", Source: "hwmon", Celsius: round1(48 + phase)},
		{Name: "iwlwifi_1", Device: "thermal_zone2", Source: "thermal", Celsius: round1(42 + phase*0.5)},
		{Name: "Composite", Device: "nvme", Source: "hwmon", Celsius: round1(38 + phase*0.5)},
	}
	sort.Slice(temps, func(i, j int) bool { return temps[i].Celsius > temps[j].Celsius })
	return ResourceView{
		Ready:                true,
		SampledAt:            time.Now(),
		Host:                 demoHostInfo(),
		CPUPercent:           round1(totalCPU + 1.3 + phase*0.1),
		CPUCores:             2,
		CPUThreads:           4,
		Load1:                0.40 + phase*0.08,
		Load5:                0.31 + phase*0.06,
		Load15:               0.44 + phase*0.03,
		UptimeSeconds:        uptime,
		MemoryTotalBytes:     totalMem,
		MemoryUsedBytes:      usedMem,
		MemoryAvailableBytes: totalMem - usedMem,
		SwapTotalBytes:       totalSwap,
		SwapUsedBytes:        usedSwap,
		Temperatures:         temps,
		TemperatureCount:     len(temps),
		Processes:            procs,
		ProcessCount:         len(procs),
	}, nil
}

// ResourcesSummary is the host-only shape used by Overview's Host load strip.
func (d *Demo) ResourcesSummary(ctx context.Context) (ResourceView, error) {
	v, err := d.Resources(ctx)
	if err != nil {
		return v, err
	}
	v.Processes = nil
	return v, nil
}

// DiskUsage returns sample storage numbers for the monitor. Like the live
// reading, it describes one filesystem and its share folders.
func (d *Demo) DiskUsage(context.Context) (DiskView, error) {
	const gib = uint64(1) << 30
	total := uint64(4_000_000_000_000)
	free := uint64(1_080_000_000_000)
	used := total - free
	folders := []DiskFolder{
		{Name: "Media", Path: "/srv/media", UsedBytes: 1150 * gib},
		{Name: "NAS", Path: "/srv/nas", UsedBytes: 768 * gib},
		{Name: "Documents", Path: "/srv/documents", UsedBytes: 184 * gib},
		{Name: "Dropbox", Path: "/srv/dropbox", UsedBytes: 64 * gib},
	}
	var measured uint64
	for _, folder := range folders {
		measured += folder.UsedBytes
	}
	var other uint64
	if used > measured {
		other = used - measured
	}
	return DiskView{
		SampledAt: time.Now(),
		Filesystems: []DiskFilesystem{{
			TotalBytes:  total,
			UsedBytes:   used,
			FreeBytes:   free,
			UsedPercent: round1(float64(used) / float64(total) * 100),
			OtherBytes:  other,
			Folders:     folders,
		}},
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
