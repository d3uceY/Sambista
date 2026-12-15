package samba

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleConf = "# keep this\n[global]\n   workgroup = WORKGROUP\n   server string = Test Box\n\n# printers\n[printers]\n   path = /var/tmp\n   printable = yes\n\n[NAS]\n   comment = Home NAS storage\n   path = /srv/nas\n   browseable = yes\n   read only = no\n   valid users = deuce\n\n[Media]\n   path = /srv/media\n   read only = yes\n"

func writeTemp(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "smb.conf")
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestParseShares(t *testing.T) {
	c, err := loadConfig(writeTemp(t, sampleConf))
	if err != nil {
		t.Fatal(err)
	}
	shares := c.shares()
	if len(shares) != 2 {
		t.Fatalf("got %d shares, want 2: %#v", len(shares), shares)
	}
	if shares[0].Name != "NAS" || shares[0].Path != "/srv/nas" || shares[0].ReadOnly || !shares[0].Browseable {
		t.Fatalf("bad NAS: %#v", shares[0])
	}
	if !shares[1].ReadOnly {
		t.Fatalf("Media should be read only: %#v", shares[1])
	}
	if _, ok := c.share("printers"); ok {
		t.Fatal("printers should not be a managed share")
	}
}

func TestUpdateSharePreservesFile(t *testing.T) {
	c, err := loadConfig(writeTemp(t, sampleConf))
	if err != nil {
		t.Fatal(err)
	}
	in := ShareInput{
		Name: "NAS", Path: "/srv/archive", Comment: "Archive",
		Browseable: true, ReadOnly: true, ValidUsers: "deuce, @staff",
		CreateMask: "0664",
	}
	if err := c.upsertShare(in, false); err != nil {
		t.Fatal(err)
	}
	out := c.render()
	for _, want := range []string{"# keep this", "comment = Archive", "path = /srv/archive", "read only = yes", "valid users = deuce, @staff", "create mask = 0664", "[Media]"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "comment = Home NAS storage") {
		t.Error("old comment survived")
	}
}

func TestAddAndDeleteShare(t *testing.T) {
	c, err := loadConfig(writeTemp(t, sampleConf))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.upsertShare(ShareInput{Name: "Docs", Path: "/srv/docs", Browseable: true}, true); err != nil {
		t.Fatal(err)
	}
	out := c.render()
	if !strings.Contains(out, "[Docs]") || !strings.Contains(out, "path = /srv/docs") {
		t.Fatalf("new share missing:\n%s", out)
	}
	if err := c.deleteShare("Docs"); err != nil {
		t.Fatal(err)
	}
	out = c.render()
	if strings.Contains(out, "[Docs]") {
		t.Fatalf("deleted share remains:\n%s", out)
	}
	if !strings.Contains(out, "# printers") {
		t.Fatal("comment between sections was removed")
	}
}

func TestShareValidation(t *testing.T) {
	bad := []ShareInput{
		{Name: "bad name", Path: "/srv/x"},
		{Name: "printers", Path: "/srv/x"},
		{Name: "ok", Path: "relative"},
		{Name: "ok", Path: "/srv/x", ValidUsers: "a\nb"},
		{Name: "ok", Path: "/srv/x", CreateMask: "999"},
		{Name: "ok", Path: "/srv/x", ForceGroup: "bad group"},
	}
	for _, in := range bad {
		if err := validateShare(in); err == nil {
			t.Errorf("expected error for %#v", in)
		}
	}
	if err := validateShare(ShareInput{Name: "Docs", Path: "/srv/docs", Browseable: true}); err != nil {
		t.Fatalf("valid share rejected: %v", err)
	}
}

func TestParsePdbedit(t *testing.T) {
	verbose := "Unix username:        deuce\n" +
		"NT username:\n" +
		"Account Flags:        [U          ]\n" +
		"Full Name:            Deuce Alvarez\n" +
		"\n" +
		"Unix username:        mira\n" +
		"Account Flags:        [DU         ]\n" +
		"Full Name:\n" +
		"\n" +
		"Unix username:        PC$\n" +
		"Account Flags:        [U          ]\n"
	legacy := "deuce:1000:Deuce Alvarez\n\tAccount Flags: [U          ]\nmira:1001:\n\tAccount Flags: [DU         ]\n"
	for name, out := range map[string]string{"verbose": verbose, "legacy": legacy} {
		users := parsePdbedit(out)
		if len(users) != 2 {
			t.Fatalf("%s: got %d users", name, len(users))
		}
		if users[0].Name != "deuce" || users[0].FullName != "Deuce Alvarez" || users[0].Disabled {
			t.Fatalf("%s: bad deuce: %#v", name, users[0])
		}
		if !users[1].Disabled || users[1].Status != "Disabled" {
			t.Fatalf("%s: bad mira: %#v", name, users[1])
		}
	}
}

func TestParseGroups(t *testing.T) {
	out := "staff:x:1001:deuce,mira\nmedia:x:1002:\nstaff:x:1001:deuce\n"
	groups := parseGroups(out)
	if strings.Join(groups, ",") != "media,staff" {
		t.Fatalf("groups = %#v", groups)
	}
}

func TestParseActivityByteRangeLocks(t *testing.T) {
	out := []byte("{\"sessions\":{\"1\":{\"username\":\"deuce\",\"remote_machine\":\"LAPTOP\",\"auth_time\":\"2026-12-11T22:00:00Z\"}},\"tcons\":{\"1\":{\"service\":\"Media\",\"session_id\":\"1\"},\"2\":{\"service\":\"NAS\",\"session_id\":\"1\"}},\"open_files\":{\"a\":{}},\"byte_range_locks\":{\"/srv/a.txt\":{\"locks\":[{},{}]},\"/srv/b.txt\":{\"locks\":[{}]}}}")
	act := parseActivity(out)
	if len(act.Sessions) != 1 || act.OpenFiles != 1 || act.Locks != 3 {
		t.Fatalf("bad activity: %#v", act)
	}
	got := strings.Join(act.Sessions[0].Shares, ",")
	if got != "Media,NAS" {
		t.Fatalf("shares = %q, want sorted Media,NAS", got)
	}
}

func TestParseActivityEmpty(t *testing.T) {
	act := parseActivity([]byte("{}"))
	if act.Sessions == nil {
		t.Fatal("sessions should be an empty slice, not nil")
	}
	if len(act.Sessions) != 0 || act.Locks != 0 {
		t.Fatalf("bad empty activity: %#v", act)
	}
}

func TestServiceNeedsRoot(t *testing.T) {
	s := &System{Root: false}
	for name, fn := range map[string]func() error{
		"reload":  func() error { return s.Reload(nil) },
		"restart": func() error { return s.Restart(nil) },
		"boot":    func() error { return s.SetBoot(nil, true) },
	} {
		if err := fn(); err == nil || !strings.Contains(err.Error(), "root") {
			t.Fatalf("%s error = %v, want a root error", name, err)
		}
	}
}

func TestEmptySharesSlice(t *testing.T) {
	c, err := loadConfig(writeTemp(t, "[global]\n   workgroup = WORKGROUP\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.shares() == nil {
		t.Fatal("shares should be an empty slice, not nil")
	}
}

func TestParseActivity(t *testing.T) {
	out := []byte("{\"sessions\":{\"1\":{\"username\":\"deuce\",\"groupname\":\"deuce\",\"remote_machine\":\"LAPTOP\",\"hostname\":\"laptop\",\"session_dialect\":\"SMB3_11\",\"auth_time\":\"2026-12-11T22:00:00Z\",\"encryption\":{\"cipher\":\"AES-128-GCM\",\"degree\":\"full\"},\"signing\":{\"cipher\":\"AES-128-CMAC\",\"degree\":\"partial\"}}},\"tcons\":{\"1\":{\"service\":\"NAS\",\"session_id\":\"1\"}},\"open_files\":{\"a\":{},\"b\":{}},\"locks\":[{},{}]}")
	act := parseActivity(out)
	if len(act.Sessions) != 1 || act.OpenFiles != 2 || act.Locks != 2 {
		t.Fatalf("bad activity: %#v", act)
	}
	s := act.Sessions[0]
	if s.User != "deuce" || s.Machine != "LAPTOP" || s.Encryption != "AES-128-GCM full" {
		t.Fatalf("bad session: %#v", s)
	}
	if len(s.Shares) != 1 || s.Shares[0] != "NAS" {
		t.Fatalf("bad shares: %#v", s.Shares)
	}
}
