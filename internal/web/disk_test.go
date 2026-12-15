package web

import (
	"context"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"sambista/internal/samba"
)

type countingDisk struct {
	samba.Manager
	calls atomic.Int64
}

func (m *countingDisk) DiskUsage(ctx context.Context) (samba.DiskView, error) {
	m.calls.Add(1)
	return m.Manager.DiskUsage(ctx)
}

func TestDiskUsageIsFetchedOnlyWhenRequested(t *testing.T) {
	mgr := &countingDisk{Manager: samba.NewDemo()}
	auth, _, err := NewAuth("", true)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(NewServer(mgr, auth, true))
	t.Cleanup(srv.Close)
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}

	resp := request(t, client, "GET", srv.URL+"/api/disk", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauth disk status = %d", resp.StatusCode)
	}
	resp.Body.Close()
	if got := mgr.calls.Load(); got != 0 {
		t.Fatalf("unauth request sampled disk %d times", got)
	}

	if resp := request(t, client, "POST", srv.URL+"/api/login", `{"password":"demo"}`); resp.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d", resp.StatusCode)
	} else {
		resp.Body.Close()
	}

	for i := 0; i < 2; i++ {
		resp := request(t, client, "GET", srv.URL+"/api/disk", "")
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("disk status = %d", resp.StatusCode)
		}
		if resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("disk cache = %q, want no-store", resp.Header.Get("Cache-Control"))
		}
		var view samba.DiskView
		decode(t, resp, &view)
		if len(view.Filesystems) != 1 || view.Filesystems[0].TotalBytes == 0 || len(view.Filesystems[0].Folders) == 0 {
			t.Fatalf("disk view = %#v", view)
		}
	}
	if got := mgr.calls.Load(); got != 2 {
		t.Fatalf("disk calls after two requests = %d, want 2", got)
	}

	resp = request(t, client, "GET", srv.URL+"/api/resources?summary=1", "")
	resp.Body.Close()
	time.Sleep(50 * time.Millisecond)
	if got := mgr.calls.Load(); got != 2 {
		t.Fatalf("resource polling sampled disk: %d calls, want 2", got)
	}
}
