package update

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultRepo    = "d3uceY/Sambista"
	DefaultAPIBase = "https://api.github.com"
	defaultTTL     = 6 * time.Hour
	maxChecksum    = 1 << 20
	maxAsset       = 128 << 20
	maxBinary      = 64 << 20
)

var (
	ErrNoUpdate        = errors.New("no update available")
	ErrInstallDisabled = errors.New("automatic updates need root; run sambista as root")
)

type Asset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Size   int64  `json:"size"`
	Digest string `json:"digest,omitempty"`
}

type Release struct {
	TagName     string    `json:"tag_name"`
	HTMLURL     string    `json:"html_url"`
	PublishedAt time.Time `json:"published_at"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	Assets      []Asset   `json:"assets"`
}

type Status struct {
	Current     string     `json:"current"`
	Latest      string     `json:"latest,omitempty"`
	Available   bool       `json:"available"`
	CanInstall  bool       `json:"can_install"`
	Reason      string     `json:"reason,omitempty"`
	ReleaseURL  string     `json:"release_url,omitempty"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	AssetName   string     `json:"asset_name,omitempty"`
	AssetSize   int64      `json:"asset_size,omitempty"`
	RepoURL     string     `json:"repo_url"`
	ReleasesURL string     `json:"releases_url"`
	CheckedAt   time.Time  `json:"checked_at"`
	NoReleases  bool       `json:"no_releases,omitempty"`
	Error       string     `json:"error,omitempty"`
}

type Result struct {
	Version    string `json:"version"`
	AssetName  string `json:"asset_name,omitempty"`
	Backup     string `json:"backup,omitempty"`
	Restarting bool   `json:"restarting"`
}

type Manager struct {
	Repo         string
	APIBase      string
	Current      string
	AllowInstall bool
	Client       *http.Client
	TTL          time.Duration
	Token        string
	GOOS         string
	GOARCH       string
	Executable   func() (string, error)
	Verify       func(context.Context, string, string) error

	now func() time.Time

	fetchMu sync.Mutex
	mu      sync.Mutex
	cached  Status
	release *Release
	at      time.Time

	installMu sync.Mutex
}

func New(current string) *Manager {
	return &Manager{
		Repo:       DefaultRepo,
		APIBase:    DefaultAPIBase,
		Current:    current,
		Client:     &http.Client{Timeout: 2 * time.Minute},
		TTL:        defaultTTL,
		Token:      strings.TrimSpace(os.Getenv("SAMBISTA_GITHUB_TOKEN")),
		GOOS:       runtime.GOOS,
		GOARCH:     runtime.GOARCH,
		Executable: os.Executable,
		Verify:     verifyBinary,
		now:        time.Now,
	}
}

func (m *Manager) Check(ctx context.Context, force bool) Status {
	m.fetchMu.Lock()
	defer m.fetchMu.Unlock()

	if !force {
		m.mu.Lock()
		if !m.at.IsZero() && m.now().Before(m.at.Add(m.cacheTTL(m.cached))) {
			st := m.cached
			m.mu.Unlock()
			return st
		}
		m.mu.Unlock()
	}

	st, rel := m.fetch(ctx)
	m.mu.Lock()
	m.cached = st
	m.release = rel
	m.at = m.now()
	m.mu.Unlock()
	return st
}

func (m *Manager) cacheTTL(st Status) time.Duration {
	switch {
	case st.Error != "":
		return 5 * time.Minute
	case st.NoReleases:
		return 30 * time.Minute
	default:
		return m.TTL
	}
}

func (m *Manager) fetch(ctx context.Context) (Status, *Release) {
	now := m.now()
	st := Status{
		Current:     cleanVersion(m.Current),
		RepoURL:     repoURL(m.Repo),
		ReleasesURL: repoURL(m.Repo) + "/releases",
		CheckedAt:   now,
	}
	if m.GOOS != "linux" {
		st.Reason = "Updates are available for Linux only"
		return st, nil
	}

	url := strings.TrimRight(m.APIBase, "/") + "/repos/" + m.Repo + "/releases/latest"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		st.Error = "Could not check GitHub: " + err.Error()
		return st, nil
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "sambista/"+cleanVersion(m.Current))
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if m.Token != "" {
		req.Header.Set("Authorization", "Bearer "+m.Token)
	}
	resp, err := m.Client.Do(req)
	if err != nil {
		st.Error = "Could not reach GitHub. Check the server network."
		return st, nil
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNotFound:
		st.NoReleases = true
		st.Reason = "No releases published yet"
		return st, nil
	case http.StatusOK:
	default:
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		msg := strings.TrimSpace(string(body))
		if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
			if resp.Header.Get("X-RateLimit-Remaining") == "0" {
				st.Error = "GitHub rate limit reached. Try again later."
				return st, nil
			}
			if msg == "" {
				msg = "GitHub refused the release check."
			}
			st.Error = msg
			return st, nil
		}
		if msg == "" {
			msg = fmt.Sprintf("GitHub returned HTTP %d.", resp.StatusCode)
		}
		st.Error = msg
		return st, nil
	}

	var rel Release
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&rel); err != nil {
		st.Error = "Could not read the GitHub release."
		return st, nil
	}
	if rel.TagName == "" {
		st.Error = "GitHub returned a release without a tag."
		return st, nil
	}
	if rel.Draft {
		st.Error = "The latest release is still a draft."
		return st, nil
	}

	st.Latest = cleanVersion(rel.TagName)
	st.ReleaseURL = rel.HTMLURL
	if !rel.PublishedAt.IsZero() {
		t := rel.PublishedAt
		st.PublishedAt = &t
	}
	asset := selectAsset(rel.Assets, m.GOOS, m.GOARCH)
	checks := checksumAsset(rel.Assets)
	if asset != nil {
		st.AssetName = asset.Name
		st.AssetSize = asset.Size
	}

	cmp, ok := compareVersions(st.Current, st.Latest)
	switch {
	case !ok:
		st.Available = true
		st.Reason = "This build has no release version"
	case cmp < 0:
		st.Available = true
	case cmp == 0:
		st.Reason = "Up to date"
	default:
		st.Reason = "This build is newer than the latest release"
	}

	if st.Available {
		switch {
		case !ok:
			// Keep the version warning.
		case m.GOOS != "linux":
			st.Reason = "Updates are available for Linux only"
		case asset == nil:
			st.Reason = "The release has no build for " + m.GOOS + "/" + m.GOARCH
		case checks == nil:
			st.Reason = "The release has no checksum file"
		case !m.AllowInstall:
			st.Reason = "Run Sambista as root to install updates"
		default:
			st.Reason = ""
			st.CanInstall = true
		}
	}
	return st, &rel
}

func (m *Manager) Install(ctx context.Context) (Result, error) {
	m.installMu.Lock()
	defer m.installMu.Unlock()

	if !m.AllowInstall {
		return Result{}, ErrInstallDisabled
	}
	st := m.Check(ctx, false)
	if st.Error != "" {
		return Result{}, errors.New(st.Error)
	}
	if !st.Available {
		return Result{}, ErrNoUpdate
	}
	if !st.CanInstall {
		if st.Reason != "" {
			return Result{}, errors.New(st.Reason)
		}
		return Result{}, errors.New("this release cannot be installed automatically")
	}

	m.mu.Lock()
	rel := m.release
	m.mu.Unlock()
	if rel == nil {
		return Result{}, errors.New("the release details are no longer available; check again")
	}
	asset := selectAsset(rel.Assets, m.GOOS, m.GOARCH)
	checks := checksumAsset(rel.Assets)
	if asset == nil || checks == nil {
		return Result{}, errors.New("this release cannot be installed automatically")
	}

	exe, err := m.Executable()
	if err != nil {
		return Result{}, fmt.Errorf("find the running binary: %w", err)
	}
	exe, err = filepath.Abs(exe)
	if err != nil {
		return Result{}, err
	}
	if target, err := filepath.EvalSymlinks(exe); err == nil {
		exe = target
	}
	if info, err := os.Stat(exe); err != nil || !info.Mode().IsRegular() {
		return Result{}, fmt.Errorf("%s is not a regular file", exe)
	}
	dir := filepath.Dir(exe)

	sums, err := m.downloadBytes(ctx, checks.URL, maxChecksum)
	if err != nil {
		return Result{}, fmt.Errorf("download checksums: %w", err)
	}
	want, err := checksumFor(sums, asset.Name)
	if err != nil {
		return Result{}, err
	}

	archive, err := os.CreateTemp(dir, ".sambista-update-*.tar.gz")
	if err != nil {
		return Result{}, fmt.Errorf("create a temporary file in %s: %w", dir, err)
	}
	archivePath := archive.Name()
	archive.Close()
	defer os.Remove(archivePath)

	got, err := m.downloadFile(ctx, asset.URL, archivePath, maxAsset)
	if err != nil {
		return Result{}, fmt.Errorf("download %s: %w", asset.Name, err)
	}
	if !strings.EqualFold(got, want) {
		return Result{}, errors.New("checksum mismatch; the update was not installed")
	}

	binary, err := os.CreateTemp(dir, ".sambista-update-*")
	if err != nil {
		return Result{}, fmt.Errorf("create a temporary file in %s: %w", dir, err)
	}
	binaryPath := binary.Name()
	binary.Close()
	defer os.Remove(binaryPath)

	if err := extractBinary(archivePath, binaryPath); err != nil {
		return Result{}, err
	}
	if err := os.Chmod(binaryPath, 0755); err != nil {
		return Result{}, fmt.Errorf("set the new binary mode: %w", err)
	}
	if m.Verify != nil {
		if err := m.Verify(ctx, binaryPath, st.Latest); err != nil {
			return Result{}, err
		}
	}

	backup := exe + ".bak-" + m.now().Format("20060102-150405")
	for i := 1; ; i++ {
		if _, err := os.Stat(backup); os.IsNotExist(err) {
			break
		}
		backup = exe + ".bak-" + m.now().Format("20060102-150405") + "-" + strconv.Itoa(i)
	}
	if err := copyFile(exe, backup, 0755); err != nil {
		return Result{}, fmt.Errorf("back up the current binary: %w", err)
	}
	if err := replaceFile(binaryPath, exe); err != nil {
		return Result{}, fmt.Errorf("replace %s: %w", exe, err)
	}

	return Result{Version: st.Latest, AssetName: asset.Name, Backup: backup}, nil
}

func (m *Manager) downloadBytes(ctx context.Context, rawURL string, max int64) ([]byte, error) {
	body, err := m.openDownload(ctx, rawURL, max)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	out, err := io.ReadAll(io.LimitReader(body, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(out)) > max {
		return nil, errors.New("download is too large")
	}
	return out, nil
}

func (m *Manager) downloadFile(ctx context.Context, rawURL, path string, max int64) (string, error) {
	body, err := m.openDownload(ctx, rawURL, max)
	if err != nil {
		return "", err
	}
	defer body.Close()
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(body, max+1))
	if err != nil {
		return "", err
	}
	if n > max {
		return "", errors.New("download is too large")
	}
	if err := f.Sync(); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func (m *Manager) openDownload(ctx context.Context, rawURL string, max int64) (io.ReadCloser, error) {
	if !strings.HasPrefix(rawURL, "https://") {
		return nil, errors.New("release asset URL is not HTTPS")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "sambista/"+cleanVersion(m.Current))
	resp, err := m.Client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GitHub returned HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > max {
		resp.Body.Close()
		return nil, errors.New("download is too large")
	}
	return resp.Body, nil
}

func checksumAsset(assets []Asset) *Asset {
	for i := range assets {
		if strings.EqualFold(assets[i].Name, "checksums.txt") {
			return &assets[i]
		}
	}
	for i := range assets {
		name := strings.ToLower(assets[i].Name)
		if strings.Contains(name, "checksum") && strings.HasSuffix(name, ".txt") {
			return &assets[i]
		}
	}
	return nil
}

func checksumFor(data []byte, name string) (string, error) {
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 2 {
			continue
		}
		file := strings.TrimPrefix(fields[1], "*")
		if file == name {
			sum := strings.ToLower(fields[0])
			if len(sum) != 64 {
				return "", errors.New("checksum file has an invalid SHA-256 value")
			}
			if _, err := hex.DecodeString(sum); err != nil {
				return "", errors.New("checksum file has an invalid SHA-256 value")
			}
			return sum, nil
		}
	}
	return "", fmt.Errorf("checksum file has no entry for %s", name)
}

func extractBinary(archivePath, dest string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("read release archive: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read release archive: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg || filepath.Base(hdr.Name) != "sambista" {
			continue
		}
		if hdr.Size > maxBinary {
			return errors.New("release binary is too large")
		}
		out, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0755)
		if err != nil {
			return err
		}
		n, err := io.Copy(out, io.LimitReader(tr, maxBinary+1))
		cerr := out.Close()
		if err != nil {
			return err
		}
		if cerr != nil {
			return cerr
		}
		if n > maxBinary {
			return errors.New("release binary is too large")
		}
		return nil
	}
	return errors.New("release archive has no sambista binary")
}

func verifyBinary(ctx context.Context, path, version string) error {
	runCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(runCtx, path, "version").CombinedOutput()
	if err != nil {
		return fmt.Errorf("the downloaded binary did not run: %w", err)
	}
	text := strings.TrimSpace(string(out))
	if !strings.Contains(text, version) {
		return fmt.Errorf("the downloaded binary reports %q, expected %s", text, version)
	}
	return nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func replaceFile(src, dst string) error {
	if runtime.GOOS == "windows" {
		_ = os.Remove(dst)
	}
	return os.Rename(src, dst)
}

func SystemdManaged() bool {
	out, err := exec.Command("systemctl", "show", "-p", "MainPID", "--value", "sambista").Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == strconv.Itoa(os.Getpid())
}

func repoURL(repo string) string { return "https://github.com/" + repo }

func cleanVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	if i := strings.IndexByte(v, '+'); i >= 0 {
		v = v[:i]
	}
	return v
}

func selectAsset(assets []Asset, goos, goarch string) *Asset {
	if goos != "linux" {
		return nil
	}
	want := assetName(goos, goarch)
	for i := range assets {
		if assets[i].Name == want {
			return &assets[i]
		}
	}
	arch := archToken(goarch)
	for i := range assets {
		name := strings.ToLower(assets[i].Name)
		if strings.HasSuffix(name, ".tar.gz") && strings.Contains(name, "linux") && strings.Contains(name, arch) {
			return &assets[i]
		}
	}
	return nil
}

func assetName(goos, goarch string) string {
	osName := "Linux"
	if goos == "linux" {
		osName = "Linux"
	}
	return "sambista_" + osName + "_" + archToken(goarch) + ".tar.gz"
}

func archToken(goarch string) string {
	switch goarch {
	case "amd64":
		return "x86_64"
	case "arm64":
		return "arm64"
	case "arm":
		return "armv7"
	case "386":
		return "i386"
	default:
		return goarch
	}
}

func parseVersion(v string) ([]int, string, bool) {
	v = cleanVersion(v)
	if v == "" {
		return nil, "", false
	}
	core := v
	pre := ""
	if i := strings.IndexByte(v, '-'); i >= 0 {
		core, pre = v[:i], v[i+1:]
	}
	parts := strings.Split(core, ".")
	if len(parts) == 0 || len(parts) > 3 {
		return nil, "", false
	}
	nums := make([]int, 3)
	for i, p := range parts {
		if p == "" {
			return nil, "", false
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil, "", false
		}
		nums[i] = n
	}
	return nums, pre, true
}

func compareVersions(a, b string) (int, bool) {
	an, ap, ok := parseVersion(a)
	if !ok {
		return 0, false
	}
	bn, bp, ok := parseVersion(b)
	if !ok {
		return 0, false
	}
	for i := 0; i < 3; i++ {
		if an[i] != bn[i] {
			if an[i] > bn[i] {
				return 1, true
			}
			return -1, true
		}
	}
	switch {
	case ap == "" && bp == "":
		return 0, true
	case ap == "":
		return 1, true
	case bp == "":
		return -1, true
	case ap == bp:
		return 0, true
	case ap > bp:
		return 1, true
	default:
		return -1, true
	}
}
