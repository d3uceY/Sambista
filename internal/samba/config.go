package samba

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Share is the managed subset of a Samba share section.
type FolderInfo struct {
	Exists bool   "json:\"exists\""
	Owner  string "json:\"owner\""
	Group  string "json:\"group\""
	Mode   string "json:\"mode\""
}

type Share struct {
	Name          string     "json:\"name\""
	Path          string     "json:\"path\""
	Comment       string     "json:\"comment\""
	Browseable    bool       "json:\"browseable\""
	ReadOnly      bool       "json:\"read_only\""
	GuestOK       bool       "json:\"guest_ok\""
	ValidUsers    string     "json:\"valid_users\""
	WriteList     string     "json:\"write_list\""
	CreateMask    string     "json:\"create_mask\""
	DirectoryMask string     "json:\"directory_mask\""
	ForceGroup    string     "json:\"force_group\""
	Folder        FolderInfo "json:\"folder\""
}

type ShareInput struct {
	Name          string "json:\"name\""
	Path          string "json:\"path\""
	Comment       string "json:\"comment\""
	Browseable    bool   "json:\"browseable\""
	ReadOnly      bool   "json:\"read_only\""
	GuestOK       bool   "json:\"guest_ok\""
	ValidUsers    string "json:\"valid_users\""
	WriteList     string "json:\"write_list\""
	CreateMask    string "json:\"create_mask\""
	DirectoryMask string "json:\"directory_mask\""
	ForceGroup    string "json:\"force_group\""
	CreateDir     bool   "json:\"create_dir\""
	Owner         string "json:\"owner\""
	Group         string "json:\"group\""
	DirMode       string "json:\"dir_mode\""
	ApplyPerms    bool   "json:\"apply_permissions\""
}

type param struct {
	Key   string
	Value string
	Line  int
}

type section struct {
	Name   string
	Header int
	Params []param
}

// configFile keeps the original lines so edits preserve comments and ordering.
type configFile struct {
	Path     string
	Lines    []string
	Sections []*section
	Mode     os.FileMode
}

var (
	shareNameRE  = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$")
	maskRE       = regexp.MustCompile("^0?[0-7]{3,4}$")
	unixNameRE   = regexp.MustCompile("^[a-z_][a-z0-9_-]{0,31}$")
	systemShares = map[string]bool{"global": true, "printers": true, "print$": true, "ipc$": true}
)

func loadConfig(path string) (*configFile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	mode := os.FileMode(0644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	text := strings.ReplaceAll(string(b), "\r\n", "\n")
	c := &configFile{Path: path, Lines: strings.Split(text, "\n"), Mode: mode}
	c.parse()
	return c, nil
}

func (c *configFile) parse() {
	c.Sections = nil
	var cur *section
	for i, line := range c.Lines {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, ";") {
			continue
		}
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
			name := strings.TrimSpace(t[1 : len(t)-1])
			cur = &section{Name: name, Header: i}
			c.Sections = append(c.Sections, cur)
			continue
		}
		if cur == nil {
			continue
		}
		if eq := strings.Index(t, "="); eq > 0 {
			cur.Params = append(cur.Params, param{
				Key:   strings.TrimSpace(t[:eq]),
				Value: strings.TrimSpace(t[eq+1:]),
				Line:  i,
			})
		}
	}
}

func (c *configFile) find(name string) *section {
	for _, s := range c.Sections {
		if strings.EqualFold(s.Name, name) {
			return s
		}
	}
	return nil
}

func (c *configFile) shares() []Share {
	out := []Share{}
	for _, s := range c.Sections {
		if systemShares[strings.ToLower(s.Name)] {
			continue
		}
		out = append(out, c.shareFrom(s))
	}
	return out
}

func (c *configFile) share(name string) (Share, bool) {
	s := c.find(name)
	if s == nil || systemShares[strings.ToLower(s.Name)] {
		return Share{}, false
	}
	return c.shareFrom(s), true
}

func (c *configFile) shareFrom(s *section) Share {
	sh := Share{Name: s.Name, Browseable: true, ReadOnly: true}
	for _, p := range s.Params {
		switch strings.ToLower(p.Key) {
		case "path":
			sh.Path = p.Value
		case "comment":
			sh.Comment = p.Value
		case "browseable", "browsable":
			sh.Browseable = boolValue(p.Value, true)
		case "read only":
			sh.ReadOnly = boolValue(p.Value, true)
		case "guest ok", "public":
			sh.GuestOK = boolValue(p.Value, false)
		case "valid users":
			sh.ValidUsers = p.Value
		case "write list":
			sh.WriteList = p.Value
		case "create mask":
			sh.CreateMask = p.Value
		case "directory mask":
			sh.DirectoryMask = p.Value
		case "force group":
			sh.ForceGroup = p.Value
		}
	}
	return sh
}

func boolValue(v string, def bool) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "yes", "true", "1", "on":
		return true
	case "no", "false", "0", "off":
		return false
	}
	return def
}

func (in ShareInput) normalized() ShareInput {
	in.Name = strings.TrimSpace(in.Name)
	in.Path = strings.TrimSpace(in.Path)
	in.Comment = strings.TrimSpace(in.Comment)
	in.ValidUsers = strings.TrimSpace(in.ValidUsers)
	in.WriteList = strings.TrimSpace(in.WriteList)
	in.CreateMask = strings.TrimSpace(in.CreateMask)
	in.DirectoryMask = strings.TrimSpace(in.DirectoryMask)
	in.ForceGroup = strings.TrimSpace(in.ForceGroup)
	in.Owner = strings.TrimSpace(in.Owner)
	in.Group = strings.TrimSpace(in.Group)
	in.DirMode = strings.TrimSpace(in.DirMode)
	return in
}

func isAbsPath(p string) bool {
	return strings.HasPrefix(p, "/") || filepath.IsAbs(p)
}

func validateShare(in ShareInput) error {
	if !shareNameRE.MatchString(in.Name) {
		return errors.New("share name: 1-32 letters, digits, dot, dash or underscore")
	}
	if systemShares[strings.ToLower(in.Name)] {
		return errors.New("that share name is reserved")
	}
	if !isAbsPath(in.Path) {
		return errors.New("path must be absolute")
	}
	for _, v := range []string{in.Path, in.Comment, in.ValidUsers, in.WriteList, in.ForceGroup, in.Owner, in.Group} {
		if strings.ContainsAny(v, "\r\n\x00") {
			return errors.New("values cannot contain line breaks")
		}
	}
	if in.CreateMask != "" && !maskRE.MatchString(in.CreateMask) {
		return errors.New("create mask must look like 0664")
	}
	if in.DirectoryMask != "" && !maskRE.MatchString(in.DirectoryMask) {
		return errors.New("directory mask must look like 0775")
	}
	if in.ForceGroup != "" && !unixNameRE.MatchString(in.ForceGroup) {
		return errors.New("force group is not a valid group name")
	}
	if in.Owner != "" && !unixNameRE.MatchString(in.Owner) {
		return errors.New("owner is not a valid user name")
	}
	if in.Group != "" && !unixNameRE.MatchString(in.Group) {
		return errors.New("group is not a valid group name")
	}
	if in.DirMode != "" && !maskRE.MatchString(in.DirMode) {
		return errors.New("folder mode must look like 0755")
	}
	return nil
}

func (in ShareInput) params() [][2]string {
	yes := func(b bool) string {
		if b {
			return "yes"
		}
		return "no"
	}
	out := [][2]string{
		{"path", in.Path},
		{"browseable", yes(in.Browseable)},
		{"read only", yes(in.ReadOnly)},
		{"guest ok", yes(in.GuestOK)},
	}
	if in.Comment != "" {
		out = append(out, [2]string{"comment", in.Comment})
	}
	if in.ValidUsers != "" {
		out = append(out, [2]string{"valid users", in.ValidUsers})
	}
	if in.WriteList != "" {
		out = append(out, [2]string{"write list", in.WriteList})
	}
	if in.CreateMask != "" {
		out = append(out, [2]string{"create mask", in.CreateMask})
	}
	if in.DirectoryMask != "" {
		out = append(out, [2]string{"directory mask", in.DirectoryMask})
	}
	if in.ForceGroup != "" {
		out = append(out, [2]string{"force group", in.ForceGroup})
	}
	return out
}

func indentOf(line string) string {
	return line[:len(line)-len(strings.TrimLeft(line, " \t"))]
}

func (c *configFile) upsertShare(in ShareInput, create bool) error {
	in = in.normalized()
	if err := validateShare(in); err != nil {
		return err
	}
	want := map[string]string{}
	for _, kv := range in.params() {
		want[strings.ToLower(kv[0])] = kv[1]
	}
	if create {
		if c.find(in.Name) != nil {
			return fmt.Errorf("share %q already exists", in.Name)
		}
		if n := len(c.Lines); n > 0 && strings.TrimSpace(c.Lines[n-1]) != "" {
			c.Lines = append(c.Lines, "")
		}
		c.Lines = append(c.Lines, "["+in.Name+"]")
		for _, kv := range in.params() {
			c.Lines = append(c.Lines, "   "+kv[0]+" = "+kv[1])
		}
		c.parse()
		return nil
	}

	s := c.find(in.Name)
	if s == nil {
		return fmt.Errorf("share %q not found", in.Name)
	}
	present := map[string]bool{}
	for _, p := range s.Params {
		k := strings.ToLower(p.Key)
		v, managed := want[k]
		if !managed {
			continue
		}
		present[k] = true
		c.Lines[p.Line] = indentOf(c.Lines[p.Line]) + p.Key + " = " + v
	}
	var removals []int
	for _, p := range s.Params {
		k := strings.ToLower(p.Key)
		if !isManagedKey(k) {
			continue
		}
		if _, ok := want[k]; !ok {
			removals = append(removals, p.Line)
		}
	}
	for i := len(removals) - 1; i >= 0; i-- {
		c.Lines = append(c.Lines[:removals[i]], c.Lines[removals[i]+1:]...)
	}
	c.parse()

	s = c.find(in.Name)
	if s == nil {
		return fmt.Errorf("share %q not found", in.Name)
	}
	insertAt := s.Header + 1
	if len(s.Params) > 0 {
		insertAt = s.Params[len(s.Params)-1].Line + 1
	}
	var missing []string
	for _, kv := range in.params() {
		if !present[strings.ToLower(kv[0])] {
			missing = append(missing, "   "+kv[0]+" = "+kv[1])
		}
	}
	c.insertLines(insertAt, missing)
	c.parse()
	return nil
}

func isManagedKey(k string) bool {
	switch k {
	case "path", "comment", "browseable", "browsable", "read only", "guest ok", "public",
		"valid users", "write list", "create mask", "directory mask", "force group":
		return true
	}
	return false
}

func (c *configFile) insertLines(at int, lines []string) {
	if len(lines) == 0 {
		return
	}
	if at < 0 {
		at = 0
	}
	if at > len(c.Lines) {
		at = len(c.Lines)
	}
	out := make([]string, 0, len(c.Lines)+len(lines))
	out = append(out, c.Lines[:at]...)
	out = append(out, lines...)
	out = append(out, c.Lines[at:]...)
	c.Lines = out
}

func (c *configFile) deleteShare(name string) error {
	s := c.find(name)
	if s == nil {
		return fmt.Errorf("share %q not found", name)
	}
	if systemShares[strings.ToLower(s.Name)] {
		return errors.New("that share is managed by Samba")
	}
	start, end := s.Header, s.Header
	if len(s.Params) > 0 {
		end = s.Params[len(s.Params)-1].Line
	}
	if start > 0 && strings.TrimSpace(c.Lines[start-1]) == "" {
		start--
	}
	c.Lines = append(c.Lines[:start], c.Lines[end+1:]...)
	c.parse()
	return nil
}

func (c *configFile) render() string {
	lines := c.Lines
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n") + "\n"
}

func (c *configFile) save(backupDir string, validate func(string) ([]string, error)) ([]string, error) {
	if backupDir != "" {
		if err := backupFile(c.Path, backupDir); err != nil {
			return nil, err
		}
	}
	warnings, err := writeConfig(c.Path, []byte(c.render()), c.Mode, validate)
	if err != nil {
		return warnings, err
	}
	if err := reloadConfig(); err != nil {
		warnings = append(warnings, "Saved. Samba reload failed: "+err.Error())
	}
	return warnings, nil
}

// writeConfig validates a temp copy and only then replaces the live file.
func writeConfig(path string, data []byte, mode os.FileMode, validate func(string) ([]string, error)) ([]string, error) {
	if mode == 0 {
		mode = 0644
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".sambista-*.conf")
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return nil, errors.New("permission denied; run sambista as root")
		}
		return nil, err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return nil, err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return nil, err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	if validate == nil {
		validate = testConfig
	}
	warnings, err := validate(tmpName)
	if err != nil {
		return warnings, err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return warnings, err
	}
	return warnings, nil
}

var reloadConfig = reloadSamba

func testConfig(path string) ([]string, error) {
	bin, err := exec.LookPath("testparm")
	if err != nil {
		return nil, errors.New("testparm not found; install samba-common-bin")
	}
	cmd := exec.Command(bin, "-s", "--suppress-prompt", path)
	var errb bytes.Buffer
	cmd.Stderr = &errb
	cmd.Stdout = io.Discard
	if err := cmd.Run(); err != nil {
		msg := cleanParWarnings(errb.String())
		if len(msg) == 0 {
			return nil, fmt.Errorf("testparm rejected the config: %v", err)
		}
		return msg, fmt.Errorf("testparm rejected the config: %s", strings.Join(msg, "; "))
	}
	return cleanParWarnings(errb.String()), nil
}

// cleanParWarnings drops testparm's routine preamble and keeps actionable lines.
func cleanParWarnings(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		low := strings.ToLower(t)
		switch {
		case strings.HasPrefix(low, "load smb config files"),
			strings.HasPrefix(low, "loaded services file"),
			strings.HasPrefix(low, "weak crypto"),
			strings.HasPrefix(low, "server role"),
			strings.HasPrefix(t, "#"):
			continue
		}
		out = append(out, t)
	}
	if len(out) > 12 {
		out = out[:12]
	}
	return out
}

func backupFile(path, dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	name := filepath.Base(path) + "." + time.Now().Format("20060102-150405.000000000")
	dst := filepath.Join(dir, name)
	if err := os.WriteFile(dst, src, 0600); err != nil {
		return err
	}
	pruneBackups(dir, filepath.Base(path), 20)
	return nil
}

func pruneBackups(dir, prefix string, keep int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), prefix+".") {
			names = append(names, e.Name())
		}
	}
	if len(names) <= keep {
		return
	}
	sort.Strings(names)
	for _, n := range names[:len(names)-keep] {
		os.Remove(filepath.Join(dir, n))
	}
}

func latestBackup(dir, prefix string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), prefix+".") {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	return filepath.Join(dir, names[len(names)-1])
}
