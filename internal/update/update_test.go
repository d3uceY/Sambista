package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
		ok   bool
	}{
		{"0.1.0", "0.2.0", -1, true},
		{"v0.2.0", "0.1.0", 1, true},
		{"0.2.0", "0.2.0", 0, true},
		{"0.2.0-rc1", "0.2.0", -1, true},
		{"0.2.0", "0.2.0-rc1", 1, true},
		{"1.0", "1.0.0", 0, true},
		{"dev", "0.2.0", 0, false},
	}
	for _, tc := range cases {
		got, ok := compareVersions(tc.a, tc.b)
		if ok != tc.ok || (ok && got != tc.want) {
			t.Errorf("compareVersions(%q, %q) = %d, %v; want %d, %v", tc.a, tc.b, got, ok, tc.want, tc.ok)
		}
	}
}

func TestSelectAsset(t *testing.T) {
	assets := []Asset{
		{Name: "sambista_Linux_arm64.tar.gz"},
		{Name: "sambista_Linux_x86_64.tar.gz"},
		{Name: "checksums.txt"},
	}
	if got := selectAsset(assets, "linux", "amd64"); got == nil || got.Name != "sambista_Linux_x86_64.tar.gz" {
		t.Fatalf("amd64 asset = %#v", got)
	}
	if got := selectAsset(assets, "linux", "arm64"); got == nil || got.Name != "sambista_Linux_arm64.tar.gz" {
		t.Fatalf("arm64 asset = %#v", got)
	}
	if got := selectAsset(assets, "darwin", "amd64"); got != nil {
		t.Fatalf("darwin asset = %#v, want nil", got)
	}
}

func TestChecksumFor(t *testing.T) {
	sum := strings.Repeat("a", 64)
	data := []byte(sum + "  sambista_Linux_x86_64.tar.gz\n")
	got, err := checksumFor(data, "sambista_Linux_x86_64.tar.gz")
	if err != nil || got != sum {
		t.Fatalf("checksumFor = %q, %v", got, err)
	}
	if _, err := checksumFor(data, "other.tar.gz"); err == nil {
		t.Fatal("expected a missing checksum error")
	}
}

func TestCheckNoReleases(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer srv.Close()
	m := New("0.1.0")
	m.APIBase = srv.URL
	m.Client = srv.Client()
	m.GOOS = "linux"
	m.GOARCH = "amd64"
	st := m.Check(context.Background(), true)
	if st.Error != "" || !st.NoReleases || st.Available {
		t.Fatalf("status = %#v", st)
	}
}

func TestCheckRelease(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/d3uceY/Sambista/releases/latest" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(releaseJSON(srvURL(r), "v0.2.0", "archive", "checksums"))
	}))
	defer srv.Close()
	m := New("0.1.0")
	m.APIBase = srv.URL
	m.Client = srv.Client()
	m.AllowInstall = true
	m.GOOS = "linux"
	m.GOARCH = "amd64"
	st := m.Check(context.Background(), true)
	if st.Error != "" || !st.Available || !st.CanInstall || st.Latest != "0.2.0" {
		t.Fatalf("status = %#v", st)
	}
	if st.AssetName != "sambista_Linux_x86_64.tar.gz" || st.ReleaseURL == "" {
		t.Fatalf("asset = %#v", st)
	}
}

func TestInstall(t *testing.T) {
	archive := tarGz(t, "sambista", []byte("new-binary"))
	sum := sha256.Sum256(archive)
	checks := []byte(hex.EncodeToString(sum[:]) + "  sambista_Linux_x86_64.tar.gz\n")

	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/d3uceY/Sambista/releases/latest":
			_ = json.NewEncoder(w).Encode(releaseJSON(srv.URL, "v0.2.0", "/asset.tar.gz", "/checksums.txt"))
		case "/asset.tar.gz":
			_, _ = w.Write(archive)
		case "/checksums.txt":
			_, _ = w.Write(checks)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	target := filepath.Join(dir, "sambista")
	if err := os.WriteFile(target, []byte("old-binary"), 0755); err != nil {
		t.Fatal(err)
	}
	m := New("0.1.0")
	m.APIBase = srv.URL
	m.Client = srv.Client()
	m.AllowInstall = true
	m.GOOS = "linux"
	m.GOARCH = "amd64"
	m.Executable = func() (string, error) { return target, nil }
	m.Verify = func(ctx context.Context, path, version string) error {
		got, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if string(got) != "new-binary" || version != "0.2.0" {
			return fmt.Errorf("unexpected binary %q / version %q", got, version)
		}
		return nil
	}
	res, err := m.Install(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res.Version != "0.2.0" || res.AssetName != "sambista_Linux_x86_64.tar.gz" {
		t.Fatalf("result = %#v", res)
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "new-binary" {
		t.Fatalf("installed binary = %q, %v", got, err)
	}
	if _, err := os.Stat(res.Backup); err != nil {
		t.Fatalf("backup missing: %v", err)
	}
}

func TestInstallChecksumMismatch(t *testing.T) {
	archive := tarGz(t, "sambista", []byte("new-binary"))
	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/d3uceY/Sambista/releases/latest":
			_ = json.NewEncoder(w).Encode(releaseJSON(srv.URL, "v0.2.0", "/asset.tar.gz", "/checksums.txt"))
		case "/asset.tar.gz":
			_, _ = w.Write(archive)
		case "/checksums.txt":
			_, _ = w.Write([]byte(strings.Repeat("0", 64) + "  sambista_Linux_x86_64.tar.gz\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	target := filepath.Join(dir, "sambista")
	if err := os.WriteFile(target, []byte("old-binary"), 0755); err != nil {
		t.Fatal(err)
	}
	m := New("0.1.0")
	m.APIBase = srv.URL
	m.Client = srv.Client()
	m.AllowInstall = true
	m.GOOS = "linux"
	m.GOARCH = "amd64"
	m.Executable = func() (string, error) { return target, nil }
	m.Verify = func(context.Context, string, string) error { return nil }
	if _, err := m.Install(context.Background()); err == nil {
		t.Fatal("expected a checksum error")
	}
	got, _ := os.ReadFile(target)
	if string(got) != "old-binary" {
		t.Fatalf("target changed after failed install: %q", got)
	}
}

func releaseJSON(base, tag, assetPath, checksPath string) map[string]any {
	return map[string]any{
		"tag_name":     tag,
		"html_url":     "https://github.com/d3uceY/Sambista/releases/tag/" + tag,
		"published_at": time.Now().UTC().Format(time.RFC3339),
		"assets": []map[string]any{
			{"name": "sambista_Linux_x86_64.tar.gz", "browser_download_url": base + assetPath, "size": 123},
			{"name": "checksums.txt", "browser_download_url": base + checksPath, "size": 90},
		},
	}
}

func srvURL(r *http.Request) string {
	return "https://" + r.Host
}

func tarGz(t *testing.T, name string, body []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0755, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
