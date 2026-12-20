package web

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"sambista/internal/samba"
)

func loginDemo(t *testing.T, srvURL string, client *http.Client) {
	t.Helper()
	resp := request(t, client, "POST", srvURL+"/api/login", `{"password":"demo"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestFilesystemEndpointsAreLazyAndAuthGuarded(t *testing.T) {
	srv, client := testClient(t)
	for _, path := range []string{"/api/fs/disks", "/api/fs/list?path=/", "/api/backup-jobs/current"} {
		resp := request(t, client, "GET", srv.URL+path, "")
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("unauth %s status = %d", path, resp.StatusCode)
		}
		resp.Body.Close()
	}
	loginDemo(t, srv.URL, client)

	resp := request(t, client, "GET", srv.URL+"/api/fs/disks", "")
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("disks status = %d cache = %q", resp.StatusCode, resp.Header.Get("Cache-Control"))
	}
	var disks samba.MountedDisksView
	decode(t, resp, &disks)
	if len(disks.Disks) != 4 || disks.Disks[0].Path != "/" {
		t.Fatalf("disks = %#v", disks)
	}

	resp = request(t, client, "GET", srv.URL+"/api/fs/list?path=/srv", "")
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("list status = %d cache = %q", resp.StatusCode, resp.Header.Get("Cache-Control"))
	}
	var list samba.DirectoryView
	decode(t, resp, &list)
	got := make([]string, 0, len(list.Entries))
	for _, e := range list.Entries {
		got = append(got, e.Name)
	}
	if strings.Join(got, ",") != "documents,dropbox,media,nas" {
		t.Fatalf("immediate entries = %v", got)
	}
	if list.Parent != "/" {
		t.Fatalf("parent = %q", list.Parent)
	}

	resp = request(t, client, "GET", srv.URL+"/api/fs/list?path=/srv/nas/projects", "")
	decode(t, resp, &list)
	joined := ""
	for _, e := range list.Entries {
		joined += e.Name + ","
	}
	if !strings.Contains(joined, "Templates") || !strings.Contains(joined, "Q1 Reports") || strings.Contains(joined, "documents") {
		t.Fatalf("projects entries = %v", joined)
	}

	resp = request(t, client, "GET", srv.URL+"/api/fs/list?path=relative", "")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("relative path status = %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp = request(t, client, "POST", srv.URL+"/api/fs/mkdir", `{"path":"/srv/nas/projects","name":"New client folder"}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("mkdir status = %d", resp.StatusCode)
	}
	var made struct {
		OK   bool   `json:"ok"`
		Path string `json:"path"`
	}
	decode(t, resp, &made)
	if !made.OK || made.Path != "/srv/nas/projects/New client folder" {
		t.Fatalf("mkdir = %#v", made)
	}
	resp = request(t, client, "GET", srv.URL+"/api/fs/list?path=/srv/nas/projects/New%20client%20folder", "")
	decode(t, resp, &list)
	if len(list.Entries) != 0 {
		t.Fatalf("new folder should be empty: %#v", list.Entries)
	}

	resp = request(t, client, "POST", srv.URL+"/api/fs/mkdir", `{"path":"/srv/nas/projects","name":"New client folder"}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("duplicate mkdir status = %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestBackupEndpointsReportAndCancelAJob(t *testing.T) {
	srv, client := testClient(t)
	loginDemo(t, srv.URL, client)

	resp := request(t, client, "POST", srv.URL+"/api/shares/Documents/backup", `{"destination":"/mnt/backup/sambista"}`)
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("start backup status = %d", resp.StatusCode)
	}
	var started struct {
		Job samba.BackupJob `json:"job"`
	}
	decode(t, resp, &started)
	if started.Job.State != "running" || started.Job.Share != "Documents" {
		t.Fatalf("started job = %#v", started.Job)
	}

	resp = request(t, client, "GET", srv.URL+"/api/backup-jobs/current", "")
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("status code = %d cache = %q", resp.StatusCode, resp.Header.Get("Cache-Control"))
	}
	var status samba.BackupStatusView
	decode(t, resp, &status)
	if status.Job == nil || status.Job.ID != started.Job.ID || status.Job.State != "running" {
		t.Fatalf("current status = %#v", status)
	}

	resp = request(t, client, "POST", srv.URL+"/api/shares/Documents/backup", `{"destination":"/mnt/backup/sambista"}`)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("second backup status = %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp = request(t, client, "POST", srv.URL+"/api/backup-jobs/current/cancel", `{}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("cancel status = %d", resp.StatusCode)
	}
	resp.Body.Close()

	deadline := time.Now().Add(3 * time.Second)
	for {
		resp = request(t, client, "GET", srv.URL+"/api/backup-jobs/current", "")
		decode(t, resp, &status)
		if status.Job != nil && status.Job.State == "cancelled" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("backup did not cancel: %#v", status.Job)
		}
		time.Sleep(50 * time.Millisecond)
	}

	resp = request(t, client, "POST", srv.URL+"/api/fs/mkdir", `{"path":"/srv/documents","name":"backups"}`)
	resp.Body.Close()
	resp = request(t, client, "POST", srv.URL+"/api/shares/Documents/backup", `{"destination":"/srv/documents/backups"}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("inside-source status = %d", resp.StatusCode)
	}
	var apiErr struct {
		Error string `json:"error"`
	}
	decode(t, resp, &apiErr)
	if !strings.Contains(strings.ToLower(apiErr.Error), "outside") {
		t.Fatalf("inside-source error = %q", apiErr.Error)
	}

	resp = request(t, client, "POST", srv.URL+"/api/shares/Documents/backup", `{}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("missing destination status = %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestFilesystemMutationRequiresJSONContentType(t *testing.T) {
	srv, client := testClient(t)
	loginDemo(t, srv.URL, client)
	resp := request(t, client, "POST", srv.URL+"/api/fs/mkdir", "")
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("missing JSON content-type status = %d", resp.StatusCode)
	}
	resp.Body.Close()
}
