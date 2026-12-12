package web

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"sambista/internal/samba"
)

func testClient(t *testing.T) (*httptest.Server, *http.Client) {
	t.Helper()
	auth, _, err := NewAuth("", true)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(NewServer(samba.NewDemo(), auth, true))
	t.Cleanup(srv.Close)
	jar, _ := cookiejar.New(nil)
	return srv, &http.Client{Jar: jar}
}

func request(t *testing.T, client *http.Client, method, target, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, target, bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func decode(t *testing.T, resp *http.Response, v any) {
	t.Helper()
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		t.Fatal(err)
	}
}

func TestAuthAndOverview(t *testing.T) {
	srv, client := testClient(t)

	resp := request(t, client, "GET", srv.URL+"/api/overview", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauth status = %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp = request(t, client, "POST", srv.URL+"/api/login", `{"password":"wrong"}`)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong password status = %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp = request(t, client, "POST", srv.URL+"/api/login", `{"password":"demo"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp = request(t, client, "GET", srv.URL+"/api/overview", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("overview status = %d", resp.StatusCode)
	}
	var ov samba.Overview
	decode(t, resp, &ov)
	if !ov.Service.Smbd.Active || !ov.Service.Nmbd.Active {
		t.Fatalf("both daemons should be active: %#v", ov.Service)
	}
	if len(ov.Config.Backups) == 0 {
		t.Fatal("expected demo backups")
	}
}

func TestServiceAndBackupEndpoints(t *testing.T) {
	srv, client := testClient(t)
	resp := request(t, client, "POST", srv.URL+"/api/login", `{"password":"demo"}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp = request(t, client, "POST", srv.URL+"/api/service/disable", `{}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("disable status = %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp = request(t, client, "GET", srv.URL+"/api/overview", "")
	var ov samba.Overview
	decode(t, resp, &ov)
	if ov.Service.Smbd.Enabled || ov.Service.Nmbd.Enabled {
		t.Fatalf("boot should be disabled: %#v", ov.Service)
	}
	if len(ov.Config.Backups) == 0 {
		t.Fatal("expected backups")
	}
	name := url.PathEscape(ov.Config.Backups[0].Name)
	resp = request(t, client, "POST", srv.URL+"/api/backups/"+name+"/restore", `{}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("restore status = %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestCSRFRejected(t *testing.T) {
	srv, client := testClient(t)
	resp := request(t, client, "POST", srv.URL+"/api/login", `{"password":"demo"}`)
	resp.Body.Close()

	req, _ := http.NewRequest("POST", srv.URL+"/api/shares", strings.NewReader(`{"name":"X","path":"/tmp","browseable":true}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://evil.test")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("csrf status = %d, want 403", resp.StatusCode)
	}
}

func TestUpdateGuards(t *testing.T) {
	srv, client := testClient(t)

	resp := request(t, client, "GET", srv.URL+"/api/update", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauth update status = %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp = request(t, client, "POST", srv.URL+"/api/login", `{"password":"demo"}`)
	resp.Body.Close()

	resp = request(t, client, "POST", srv.URL+"/api/update/install", "{}")
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("demo install status = %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestStaticAndHealth(t *testing.T) {
	srv, _ := testClient(t)
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "Sambista") {
		t.Fatalf("index status %d", resp.StatusCode)
	}
	if !strings.Contains(string(body), "logo.png") {
		t.Fatal("index does not reference the logo")
	}
	resp, err = http.Get(srv.URL + "/logo.png")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("logo status %d, content type %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	resp, err = http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health status = %d", resp.StatusCode)
	}
}
