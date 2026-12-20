package samba

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Host struct {
	Name       string   "json:\"name\""
	OS         string   "json:\"os\""
	DistroID   string   "json:\"distro_id\""
	DistroLogo string   "json:\"distro_logo\""
	Samba      string   "json:\"samba\""
	Addresses  []string "json:\"addresses\""
	Root       bool     "json:\"root\""
}

type Daemon struct {
	State   string "json:\"state\""
	Active  bool   "json:\"active\""
	Enabled bool   "json:\"enabled\""
}

type Service struct {
	Smbd    Daemon "json:\"smbd\""
	Nmbd    Daemon "json:\"nmbd\""
	Version string "json:\"version\""
}

type Backup struct {
	Name     string    "json:\"name\""
	Modified time.Time "json:\"modified\""
	Size     int64     "json:\"size\""
}

type ConfigInfo struct {
	Path     string    "json:\"path\""
	Modified time.Time "json:\"modified\""
	Valid    bool      "json:\"valid\""
	Warnings []string  "json:\"warnings\""
	Includes []string  "json:\"includes\""
	Backup   string    "json:\"backup\""
	Backups  []Backup  "json:\"backups\""
}

type Counts struct {
	Shares    int "json:\"shares\""
	Users     int "json:\"users\""
	Sessions  int "json:\"sessions\""
	OpenFiles int "json:\"open_files\""
	Locks     int "json:\"locks\""
}

type Session struct {
	User       string   "json:\"user\""
	Group      string   "json:\"group\""
	Machine    string   "json:\"machine\""
	Host       string   "json:\"host\""
	Protocol   string   "json:\"protocol\""
	Encryption string   "json:\"encryption\""
	Signing    string   "json:\"signing\""
	Connected  string   "json:\"connected\""
	Shares     []string "json:\"shares\""
}

type User struct {
	Name     string "json:\"name\""
	FullName string "json:\"full_name\""
	Status   string "json:\"status\""
	Disabled bool   "json:\"disabled\""
}

type ActivityView struct {
	Sessions  []Session "json:\"sessions\""
	OpenFiles int       "json:\"open_files\""
	Locks     int       "json:\"locks\""
	Notice    string    "json:\"notice,omitempty\""
}

type UsersView struct {
	Users  []User "json:\"users\""
	Notice string "json:\"notice,omitempty\""
}

// OverviewSources records whether each read-only data source could be read.
// A false flag means its zero count is unknown, not an empty result.
type OverviewSources struct {
	Shares   bool "json:\"shares\""
	Users    bool "json:\"users\""
	Activity bool "json:\"activity\""
}

type Overview struct {
	Host      Host            "json:\"host\""
	Service   Service         "json:\"service\""
	Config    ConfigInfo      "json:\"config\""
	Counts    Counts          "json:\"counts\""
	Shares    []Share         "json:\"shares\""
	Activity  ActivityView    "json:\"activity\""
	Sources   OverviewSources "json:\"sources\""
	Notices   []string        "json:\"notices,omitempty\""
	CheckedAt time.Time       "json:\"checked_at\""
}

type ConfigCheck struct {
	Valid    bool     "json:\"valid\""
	Warnings []string "json:\"warnings\""
}

// System talks to the host. Demo implements the same surface with sample data.
type System struct {
	ConfigPath       string
	DataDir          string
	Root             bool
	Validator        func(string) ([]string, error)
	resources        resourceSampler
	summaryResources resourceSampler
	backups          backupStore
}

func NewSystem(configPath, dataDir string) *System {
	return &System{
		ConfigPath: configPath, DataDir: dataDir, Root: os.Geteuid() == 0, Validator: testConfig,
		summaryResources: resourceSampler{hostOnly: true},
	}
}

func (s *System) validate(path string) ([]string, error) {
	if s.Validator != nil {
		return s.Validator(path)
	}
	return testConfig(path)
}

func oneLine(err error) string {
	if err == nil {
		return ""
	}
	s := strings.ReplaceAll(err.Error(), "\n", " ")
	if len(s) > 220 {
		s = s[:220] + "..."
	}
	return s
}

func (s *System) Shares(context.Context) ([]Share, error) {
	c, err := loadConfig(s.ConfigPath)
	if err != nil {
		return nil, err
	}
	shares := c.shares()
	for i := range shares {
		shares[i].Folder = folderInfo(shares[i].Path)
	}
	return shares, nil
}

func (s *System) CreateShare(_ context.Context, in ShareInput) ([]string, error) {
	in = in.normalized()
	if err := validateShare(in); err != nil {
		return nil, err
	}
	if err := s.ensureFolder(in); err != nil {
		return nil, err
	}
	c, err := loadConfig(s.ConfigPath)
	if err != nil {
		return nil, err
	}
	if err := c.upsertShare(in, true); err != nil {
		return nil, err
	}
	return c.save(s.backupDir(), s.validate)
}

func (s *System) UpdateShare(_ context.Context, name string, in ShareInput) ([]string, error) {
	in.Name = name
	in = in.normalized()
	if err := validateShare(in); err != nil {
		return nil, err
	}
	if in.ApplyPerms {
		if err := applyFolder(in.Path, in.Owner, in.Group, in.DirMode); err != nil {
			return nil, err
		}
	}
	c, err := loadConfig(s.ConfigPath)
	if err != nil {
		return nil, err
	}
	if err := c.upsertShare(in, false); err != nil {
		return nil, err
	}
	return c.save(s.backupDir(), s.validate)
}

func (s *System) DeleteShare(_ context.Context, name string) ([]string, error) {
	c, err := loadConfig(s.ConfigPath)
	if err != nil {
		return nil, err
	}
	if err := c.deleteShare(name); err != nil {
		return nil, err
	}
	return c.save(s.backupDir(), s.validate)
}

func (s *System) ensureFolder(in ShareInput) error {
	st, err := os.Stat(in.Path)
	if err != nil {
		if !in.CreateDir {
			return errors.New("path does not exist; tick Create folder")
		}
		if err := os.MkdirAll(in.Path, 0755); err != nil {
			return err
		}
		owner := in.Owner
		if owner == "" {
			owner = defaultOwner(in.ValidUsers)
		}
		mode := in.DirMode
		if mode == "" {
			mode = "0755"
		}
		return applyFolder(in.Path, owner, in.Group, mode)
	}
	if !st.IsDir() {
		return errors.New("path is not a directory")
	}
	if in.ApplyPerms {
		return applyFolder(in.Path, in.Owner, in.Group, in.DirMode)
	}
	return nil
}

func (s *System) backupDir() string {
	return filepath.Join(s.DataDir, "backups")
}

func (s *System) Users(context.Context) (UsersView, error) {
	out, err := exec.Command("pdbedit", "-L", "-v").CombinedOutput()
	if err != nil {
		return UsersView{Users: []User{}, Notice: "Samba users need root. Start sambista as root."}, nil
	}
	return UsersView{Users: parsePdbedit(string(out))}, nil
}

func (s *System) Groups(ctx context.Context) ([]string, error) {
	out, err := exec.CommandContext(ctx, "getent", "group").Output()
	if err != nil {
		return nil, fmt.Errorf("list groups: %w", err)
	}
	return parseGroups(string(out)), nil
}

func parseGroups(out string) []string {
	groups := []string{}
	seen := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(strings.SplitN(line, ":", 2)[0])
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		groups = append(groups, name)
	}
	sort.Strings(groups)
	return groups
}

func parsePdbedit(out string) []User {
	users := []User{}
	var cur *User
	verbose := false
	for _, line := range strings.Split(out, "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		if strings.HasPrefix(t, "Unix username:") {
			verbose = true
			name := strings.TrimSpace(strings.TrimPrefix(t, "Unix username:"))
			if name == "" || strings.HasSuffix(name, "$") {
				cur = nil
				continue
			}
			users = append(users, User{Name: name, Status: "Active"})
			cur = &users[len(users)-1]
			continue
		}
		if verbose {
			if cur == nil {
				continue
			}
			switch {
			case strings.HasPrefix(t, "Full Name:"):
				cur.FullName = strings.TrimSpace(strings.TrimPrefix(t, "Full Name:"))
			case strings.HasPrefix(t, "Account Flags:"):
				flags := t[strings.Index(t, "[")+1:]
				if i := strings.Index(flags, "]"); i >= 0 {
					flags = flags[:i]
				}
				if strings.Contains(flags, "D") {
					cur.Disabled = true
					cur.Status = "Disabled"
				}
			}
			continue
		}
		// Old pdbedit -L output: name:uid:full name.
		if line[0] == ' ' || line[0] == '\t' {
			if cur != nil && strings.HasPrefix(t, "Account Flags:") {
				flags := t[strings.Index(t, "[")+1:]
				if i := strings.Index(flags, "]"); i >= 0 {
					flags = flags[:i]
				}
				if strings.Contains(flags, "D") {
					cur.Disabled = true
					cur.Status = "Disabled"
				}
			}
			continue
		}
		parts := strings.SplitN(line, ":", 3)
		if len(parts) < 2 || parts[0] == "" {
			continue
		}
		uid := strings.TrimSpace(parts[1])
		if uid == "" || strings.Trim(uid, "0123456789") != "" {
			continue
		}
		if strings.HasSuffix(parts[0], "$") {
			continue
		}
		users = append(users, User{Name: parts[0], Status: "Active"})
		cur = &users[len(users)-1]
		if len(parts) == 3 {
			cur.FullName = strings.TrimSpace(parts[2])
		}
	}
	sort.Slice(users, func(i, j int) bool { return users[i].Name < users[j].Name })
	return users
}

func validateUser(name, password string) error {
	if !unixNameRE.MatchString(name) {
		return errors.New("username: lowercase letters, digits, dash or underscore")
	}
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	if len(password) > 256 || strings.ContainsAny(password, "\r\n\x00") {
		return errors.New("password is not valid")
	}
	return nil
}

func (s *System) CreateUser(_ context.Context, name, password string, createUnix bool) error {
	if err := validateUser(name, password); err != nil {
		return err
	}
	exists := exec.Command("id", "-u", name).Run() == nil
	if !exists {
		if !createUnix {
			return errors.New("Linux account does not exist")
		}
		args := []string{"-M", "-s", "/usr/sbin/nologin"}
		if exec.Command("getent", "group", "sambashare").Run() == nil {
			args = append(args, "-G", "sambashare")
		}
		args = append(args, name)
		if out, err := exec.Command("useradd", args...).CombinedOutput(); err != nil {
			return commandError("useradd", out, err)
		}
		cmd := exec.Command("chpasswd")
		cmd.Stdin = strings.NewReader(name + ":" + password + "\n")
		if out, err := cmd.CombinedOutput(); err != nil {
			return commandError("chpasswd", out, err)
		}
	}
	return s.setSambaPassword(name, password, true)
}

func (s *System) SetPassword(_ context.Context, name, password string) error {
	if err := validateUser(name, password); err != nil {
		return err
	}
	return s.setSambaPassword(name, password, false)
}

func (s *System) setSambaPassword(name, password string, add bool) error {
	args := []string{"-s"}
	if add {
		args = append(args, "-a")
	}
	args = append(args, name)
	cmd := exec.Command("smbpasswd", args...)
	cmd.Stdin = strings.NewReader(password + "\n" + password + "\n")
	if out, err := cmd.CombinedOutput(); err != nil {
		return commandError("smbpasswd", out, err)
	}
	return nil
}

func (s *System) SetUserEnabled(_ context.Context, name string, enabled bool) error {
	if !unixNameRE.MatchString(name) {
		return errors.New("invalid username")
	}
	flag := "-d"
	if enabled {
		flag = "-e"
	}
	if out, err := exec.Command("smbpasswd", flag, name).CombinedOutput(); err != nil {
		return commandError("smbpasswd", out, err)
	}
	return nil
}

func (s *System) DeleteUser(_ context.Context, name string) error {
	if !unixNameRE.MatchString(name) {
		return errors.New("invalid username")
	}
	if out, err := exec.Command("smbpasswd", "-x", name).CombinedOutput(); err != nil {
		return commandError("smbpasswd", out, err)
	}
	return nil
}

func (s *System) Activity(context.Context) (ActivityView, error) {
	out, err := exec.Command("smbstatus", "-j").Output()
	if err != nil {
		return ActivityView{Sessions: []Session{}, Notice: "Connection details need root. Start sambista as root."}, nil
	}
	return parseActivity(out), nil
}

func parseActivity(out []byte) ActivityView {
	var raw struct {
		Sessions map[string]struct {
			Username   string          "json:\"username\""
			GroupName  string          "json:\"groupname\""
			Machine    string          "json:\"remote_machine\""
			Host       string          "json:\"hostname\""
			Dialect    string          "json:\"session_dialect\""
			AuthTime   string          "json:\"auth_time\""
			Encryption json.RawMessage "json:\"encryption\""
			Signing    json.RawMessage "json:\"signing\""
			SessionID  string          "json:\"session_id\""
		} "json:\"sessions\""
		Tcons map[string]struct {
			Service   string "json:\"service\""
			SessionID string "json:\"session_id\""
		} "json:\"tcons\""
		OpenFiles      map[string]json.RawMessage "json:\"open_files\""
		Locks          []json.RawMessage          "json:\"locks\""
		ByteRangeLocks map[string]struct {
			Locks []json.RawMessage "json:\"locks\""
		} "json:\"byte_range_locks\""
	}
	_ = json.Unmarshal(out, &raw)

	shares := map[string][]string{}
	for _, t := range raw.Tcons {
		shares[t.SessionID] = append(shares[t.SessionID], t.Service)
	}
	for id := range shares {
		sort.Strings(shares[id])
	}
	sessions := []Session{}
	for id, v := range raw.Sessions {
		sessions = append(sessions, Session{
			User:       v.Username,
			Group:      v.GroupName,
			Machine:    v.Machine,
			Host:       v.Host,
			Protocol:   v.Dialect,
			Encryption: cryptoLabel(v.Encryption),
			Signing:    cryptoLabel(v.Signing),
			Connected:  v.AuthTime,
			Shares:     shares[id],
		})
	}
	sort.Slice(sessions, func(i, j int) bool {
		if sessions[i].User == sessions[j].User {
			return sessions[i].Machine < sessions[j].Machine
		}
		return sessions[i].User < sessions[j].User
	})
	locks := len(raw.Locks)
	for _, file := range raw.ByteRangeLocks {
		locks += len(file.Locks)
	}
	return ActivityView{Sessions: sessions, OpenFiles: len(raw.OpenFiles), Locks: locks}
}

func cryptoLabel(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var o struct {
		Cipher string "json:\"cipher\""
		Degree string "json:\"degree\""
	}
	if json.Unmarshal(raw, &o) == nil && o.Cipher != "" {
		if o.Degree != "" && o.Degree != "none" {
			return o.Cipher + " " + o.Degree
		}
		return o.Cipher
	}
	return ""
}

func (s *System) Overview(ctx context.Context) (Overview, error) {
	shares, shareErr := s.Shares(ctx)
	users, _ := s.Users(ctx)
	act, _ := s.Activity(ctx)
	cfg := s.configInfo()
	svc := s.ServiceStatus(ctx)
	host := s.host()
	var notices []string
	if shareErr != nil {
		notices = append(notices, "Config: "+oneLine(shareErr))
	}
	if !s.Root {
		notices = append(notices, "Not running as root. Saves, users, connections, and service actions need root.")
	} else {
		if users.Notice != "" {
			notices = append(notices, users.Notice)
		}
		if act.Notice != "" {
			notices = append(notices, act.Notice)
		}
	}
	return Overview{
		Host: host, Service: svc, Config: cfg,
		Counts: Counts{
			Shares: len(shares), Users: len(users.Users), Sessions: len(act.Sessions),
			OpenFiles: act.OpenFiles, Locks: act.Locks,
		},
		Shares: shares, Activity: act, Notices: notices, CheckedAt: time.Now(),
		Sources: OverviewSources{Shares: shareErr == nil, Users: users.Notice == "", Activity: act.Notice == ""},
	}, nil
}

func (s *System) host() Host {
	h := s.hostBase()
	h.Samba = sambaVersion()
	h.Addresses = LANAddresses()
	return h
}

// hostBase reads only the static identity fields. It is cheap enough to use
// while sampling resources every few seconds; Samba version and addresses are
// added by host().
func (s *System) hostBase() Host {
	name, _ := os.Hostname()
	rel := readOSRelease()
	return Host{
		Name: name, OS: osDisplayName(rel), DistroID: rel.ID,
		DistroLogo: distroLogo(rel), Root: s.Root,
	}
}

func sambaVersion() string {
	out, err := exec.Command("smbd", "--version").Output()
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(out))
	if len(fields) >= 2 {
		return fields[1]
	}
	return strings.TrimSpace(string(out))
}

func (s *System) configInfo() ConfigInfo {
	info := ConfigInfo{Path: s.ConfigPath, Includes: []string{}}
	if st, err := os.Stat(s.ConfigPath); err == nil {
		info.Modified = st.ModTime()
	}
	if c, err := loadConfig(s.ConfigPath); err == nil {
		if g := c.find("global"); g != nil {
			for _, p := range g.Params {
				if strings.EqualFold(p.Key, "include") {
					info.Includes = append(info.Includes, p.Value)
				}
			}
		}
	}
	warnings, err := s.validate(s.ConfigPath)
	info.Valid = err == nil
	info.Warnings = warnings
	if err != nil && len(warnings) == 0 {
		info.Warnings = []string{err.Error()}
	}
	info.Backup = latestBackup(s.backupDir(), filepath.Base(s.ConfigPath))
	info.Backups, _ = listBackups(s.backupDir(), filepath.Base(s.ConfigPath))
	return info
}

func (s *System) TestConfig(context.Context) (ConfigCheck, error) {
	warnings, err := s.validate(s.ConfigPath)
	if err != nil && len(warnings) == 0 {
		return ConfigCheck{Valid: false, Warnings: []string{err.Error()}}, nil
	}
	return ConfigCheck{Valid: err == nil, Warnings: warnings}, nil
}

func (s *System) serviceRoot() error {
	if !s.Root {
		return errors.New("service control needs root; run sambista as root")
	}
	return nil
}

func (s *System) Reload(context.Context) error {
	if err := s.serviceRoot(); err != nil {
		return err
	}
	return reloadSamba()
}

func (s *System) Restart(context.Context) error {
	if err := s.serviceRoot(); err != nil {
		return err
	}
	return runUnits("restart")
}

func (s *System) SetBoot(_ context.Context, enabled bool) error {
	if err := s.serviceRoot(); err != nil {
		return err
	}
	action := "disable"
	if enabled {
		action = "enable"
	}
	return runUnits(action)
}

func (s *System) ServiceStatus(context.Context) Service {
	return Service{
		Smbd:    daemon("smbd"),
		Nmbd:    daemon("nmbd"),
		Version: sambaVersion(),
	}
}

const serviceTimeout = 20 * time.Second

func runOutput(timeout time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}

func commandError(name string, out []byte, err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%s timed out", name)
	}
	msg := strings.TrimSpace(string(out))
	msg = strings.ReplaceAll(msg, name+": ", "")
	if msg == "" {
		return fmt.Errorf("%s: %v", name, err)
	}
	return fmt.Errorf("%s: %s", name, msg)
}

func daemon(name string) Daemon {
	active, _ := runOutput(5*time.Second, "systemctl", "is-active", name)
	enabled, _ := runOutput(5*time.Second, "systemctl", "is-enabled", name)
	state := strings.TrimSpace(string(active))
	if state == "" {
		state = "unknown"
	}
	jen := strings.TrimSpace(string(enabled))
	return Daemon{State: state, Active: state == "active", Enabled: jen == "enabled" || jen == "enabled-runtime"}
}

func runUnits(action string) error {
	var units []string
	for _, name := range []string{"smbd", "nmbd"} {
		if _, err := runOutput(5*time.Second, "systemctl", "cat", name); err == nil {
			units = append(units, name)
		}
	}
	if len(units) == 0 {
		return errors.New("smbd and nmbd are not installed")
	}
	args := append([]string{action}, units...)
	out, err := runOutput(serviceTimeout, "systemctl", args...)
	if err != nil {
		return commandError("systemctl", out, err)
	}
	return nil
}

func reloadSamba() error {
	if os.Geteuid() != 0 {
		return errors.New("service control needs root; run sambista as root")
	}
	var first error
	if bin, err := exec.LookPath("smbcontrol"); err == nil {
		out, err := runOutput(serviceTimeout, bin, "all", "reload-config")
		if err == nil {
			return nil
		}
		first = commandError("smbcontrol", out, err)
	}
	out, err := runOutput(serviceTimeout, "systemctl", "reload", "smbd")
	if err == nil {
		return nil
	}
	second := commandError("systemctl", out, err)
	if first != nil {
		return fmt.Errorf("%v; %v", first, second)
	}
	return second
}

func LANAddresses() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok {
				if ip4 := ipnet.IP.To4(); ip4 != nil && !ip4.IsLoopback() {
					out = append(out, ip4.String())
				}
			}
		}
	}
	sort.Strings(out)
	return out
}
