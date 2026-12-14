package samba

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func writeProcFile(t *testing.T, root, dir, name, content string) {
	t.Helper()
	path := filepath.Join(root, dir, name)
	if dir == "" {
		path = filepath.Join(root, name)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func procStatLine(pid int, name string, utime, stime, start uint64) string {
	return fmt.Sprintf("%d (%s) S 1 1 1 0 -1 4194304 20 0 0 0 %d %d 0 0 20 0 1 0 %d 1000 100 0 0", pid, name, utime, stime, start)
}

func writeFakeProc(t *testing.T, root string, statLine string, appTicks, workerTicks uint64) {
	t.Helper()
	writeProcFile(t, root, "", "stat", statLine+"\ncpu0 55 0 25 420 0 0 0 0 0 0\ncpu1 55 0 25 420 0 0 0 0 0 0\nintr 0\n")
	writeProcFile(t, root, "", "meminfo", "MemTotal:       1000 kB\nMemFree:         200 kB\nMemAvailable:    400 kB\nBuffers:          50 kB\nCached:          150 kB\nSwapTotal:       500 kB\nSwapFree:        300 kB\n")
	writeProcFile(t, root, "", "loadavg", "0.50 0.40 0.30 1/100 1234\n")
	writeProcFile(t, root, "", "uptime", "1234.56 0.00\n")

	writeProcFile(t, root, "100", "stat", procStatLine(100, "app", appTicks, 300, 400)+"\n")
	writeProcFile(t, root, "100", "statm", "1200 300 0 0 0 0 0\n")
	writeProcFile(t, root, "200", "stat", procStatLine(200, "worker", workerTicks, 50, 500)+"\n")
	writeProcFile(t, root, "200", "statm", "1200 100 0 0 0 0 0\n")
}

func TestResourceSamplerReadsProc(t *testing.T) {
	root := t.TempDir()
	sysRoot := t.TempDir()
	writeFakeProc(t, root, "cpu  110 0 50 840 0 0 0 0 0 0", 200, 50)
	writeProcFile(t, sysRoot, "devices/system/cpu", "online", "0-1\n")
	for id := 0; id < 2; id++ {
		dir := fmt.Sprintf("devices/system/cpu/cpu%d/topology", id)
		writeProcFile(t, sysRoot, dir, "physical_package_id", "0\n")
		writeProcFile(t, sysRoot, dir, "core_id", "0\n")
	}

	s := &resourceSampler{}
	host := Host{Name: "test", OS: "Test Linux", DistroLogo: "linux"}
	first, err := s.sample(context.Background(), root, sysRoot, host)
	if err != nil {
		t.Fatal(err)
	}
	if first.Ready {
		t.Fatal("first sample must only establish the CPU baseline")
	}
	if first.CPUPercent != 0 || first.CPUCores != 1 || first.CPUThreads != 2 {
		t.Fatalf("first CPU = %.1f, cores = %d, threads = %d", first.CPUPercent, first.CPUCores, first.CPUThreads)
	}
	if first.MemoryTotalBytes != 1000*1024 || first.MemoryUsedBytes != 600*1024 || first.MemoryAvailableBytes != 400*1024 {
		t.Fatalf("memory = %#v", first)
	}
	if first.SwapTotalBytes != 500*1024 || first.SwapUsedBytes != 200*1024 {
		t.Fatalf("swap = %d total, %d used", first.SwapTotalBytes, first.SwapUsedBytes)
	}
	if first.TemperatureCount != 0 || len(first.Temperatures) != 0 {
		t.Fatalf("empty sys root should have no temperatures: %#v", first.Temperatures)
	}
	if first.Load1 != 0.5 || first.Load5 != 0.4 || first.Load15 != 0.3 || first.UptimeSeconds != 1234 {
		t.Fatalf("load/uptime = %v %v %v %d", first.Load1, first.Load5, first.Load15, first.UptimeSeconds)
	}
	if first.ProcessCount != 2 || len(first.Processes) != 2 {
		t.Fatalf("process count = %d, list = %d", first.ProcessCount, len(first.Processes))
	}
	for _, p := range first.Processes {
		if p.CPUPercent != 0 {
			t.Fatalf("first process CPU = %.1f, want 0", p.CPUPercent)
		}
	}
	if first.Host.OS != "Test Linux" || first.Host.DistroLogo != "linux" {
		t.Fatalf("host = %#v", first.Host)
	}

	// Advance both host and process ticks by 80/60/40. Aggregate host CPU is
	// therefore 30/80 = 37.5%; app uses 40/80 = 50% of total capacity and
	// worker uses 60/80 = 75%.
	writeFakeProc(t, root, "cpu  130 0 60 890 0 0 0 0 0 0", 240, 110)
	second, err := s.sample(context.Background(), root, sysRoot, host)
	if err != nil {
		t.Fatal(err)
	}
	if !second.Ready {
		t.Fatal("second sample should be ready")
	}
	if second.CPUPercent != 37.5 {
		t.Fatalf("host CPU = %.1f, want 37.5", second.CPUPercent)
	}
	if len(second.Processes) != 2 {
		t.Fatalf("processes = %#v", second.Processes)
	}
	if second.Processes[0].Name != "worker" || second.Processes[0].CPUPercent != 75 {
		t.Fatalf("top process = %#v", second.Processes[0])
	}
	if second.Processes[1].Name != "app" || second.Processes[1].CPUPercent != 50 {
		t.Fatalf("second process = %#v", second.Processes[1])
	}
	if second.Processes[0].MemoryBytes != 100*uint64(os.Getpagesize()) {
		t.Fatalf("worker memory = %d", second.Processes[0].MemoryBytes)
	}
}

func TestReadCPUCores(t *testing.T) {
	root := t.TempDir()
	writeProcFile(t, root, "devices/system/cpu", "online", "0-3\n")
	for id, core := range []int{0, 0, 1, 1} {
		dir := fmt.Sprintf("devices/system/cpu/cpu%d/topology", id)
		writeProcFile(t, root, dir, "physical_package_id", "0\n")
		writeProcFile(t, root, dir, "core_id", fmt.Sprintf("%d\n", core))
	}
	if got := readCPUCores(root); got != 2 {
		t.Fatalf("cores for 4 threads = %d, want 2", got)
	}
	if got := readCPUCores(t.TempDir()); got != 0 {
		t.Fatalf("missing topology = %d, want 0", got)
	}
}

func TestReadCPUList(t *testing.T) {
	root := t.TempDir()
	writeProcFile(t, root, "", "online", "0,2-3\n")
	ids, ok := readCPUList(filepath.Join(root, "online"))
	if !ok || len(ids) != 3 || ids[0] != 0 || ids[1] != 2 || ids[2] != 3 {
		t.Fatalf("online list = %v, %v", ids, ok)
	}
	if _, ok := readCPUList(filepath.Join(root, "missing")); ok {
		t.Fatal("missing online list should not parse")
	}
}

func TestParseProcStat(t *testing.T) {
	name, ticks, start, err := parseProcStatBytes([]byte(procStatLine(7, "with (space)", 12, 34, 99)))
	if err != nil {
		t.Fatal(err)
	}
	if name != "with (space)" || ticks != 46 || start != 99 {
		t.Fatalf("name = %q, ticks = %d, start = %d", name, ticks, start)
	}
	if _, _, _, err := parseProcStatBytes([]byte("short (x) S 1")); err == nil {
		t.Fatal("short stat should fail")
	}
}

func TestReadTemperatures(t *testing.T) {
	root := t.TempDir()
	writeProcFile(t, root, "class/hwmon/hwmon0", "name", "coretemp\n")
	writeProcFile(t, root, "class/hwmon/hwmon0", "temp1_input", "55000\n")
	writeProcFile(t, root, "class/hwmon/hwmon0", "temp1_label", "Package id 0\n")
	writeProcFile(t, root, "class/hwmon/hwmon0", "temp2_input", "54000\n")
	writeProcFile(t, root, "class/hwmon/hwmon0", "temp2_label", "Core 0\n")

	writeProcFile(t, root, "class/hwmon/hwmon1", "name", "acpitz\n")
	writeProcFile(t, root, "class/hwmon/hwmon1", "temp1_input", "48000\n")
	writeProcFile(t, root, "class/hwmon/hwmon1", "temp2_input", "0\n")

	// These two are the same hardware in thermal-zone form and must be skipped.
	writeProcFile(t, root, "class/thermal/thermal_zone0", "type", "x86_pkg_temp\n")
	writeProcFile(t, root, "class/thermal/thermal_zone0", "temp", "54000\n")
	writeProcFile(t, root, "class/thermal/thermal_zone1", "type", "acpitz\n")
	writeProcFile(t, root, "class/thermal/thermal_zone1", "temp", "48000\n")
	writeProcFile(t, root, "class/thermal/thermal_zone2", "type", "iwlwifi_1\n")
	writeProcFile(t, root, "class/thermal/thermal_zone2", "temp", "43000\n")

	got := readTemperatures(root)
	if len(got) != 5 {
		t.Fatalf("got %d readings: %#v", len(got), got)
	}
	want := []TemperatureReading{
		{Name: "Package id 0", Device: "coretemp", Source: "hwmon", Celsius: 55},
		{Name: "Core 0", Device: "coretemp", Source: "hwmon", Celsius: 54},
		{Name: "temp1", Device: "acpitz", Source: "hwmon", Celsius: 48},
		{Name: "iwlwifi_1", Device: "thermal_zone2", Source: "thermal", Celsius: 43},
		{Name: "temp2", Device: "acpitz", Source: "hwmon", Celsius: 0},
	}
	for i, wantReading := range want {
		if got[i] != wantReading {
			t.Errorf("reading %d = %#v, want %#v", i, got[i], wantReading)
		}
	}
}

func TestReadTemperaturesThermalFallback(t *testing.T) {
	root := t.TempDir()
	writeProcFile(t, root, "class/thermal/thermal_zone0", "type", "x86_pkg_temp\n")
	writeProcFile(t, root, "class/thermal/thermal_zone0", "temp", "52000\n")
	writeProcFile(t, root, "class/thermal/thermal_zone1", "type", "acpitz\n")
	writeProcFile(t, root, "class/thermal/thermal_zone1", "temp", "45000\n")
	writeProcFile(t, root, "class/thermal/thermal_zone2", "temp", "not-a-number\n")

	got := readTemperatures(root)
	if len(got) != 2 {
		t.Fatalf("got %#v", got)
	}
	if got[0].Name != "x86_pkg_temp" || got[0].Source != "thermal" || got[0].Celsius != 52 {
		t.Fatalf("first thermal reading = %#v", got[0])
	}
	if got[1].Name != "acpitz" || got[1].Celsius != 45 {
		t.Fatalf("second thermal reading = %#v", got[1])
	}
	if got := readTemperatures(t.TempDir()); len(got) != 0 {
		t.Fatalf("empty sys root = %#v", got)
	}
}

func TestResourceSamplerRequiresProcFiles(t *testing.T) {
	if _, err := (&resourceSampler{}).sample(context.Background(), t.TempDir(), t.TempDir(), Host{}); err == nil {
		t.Fatal("missing /proc/stat should return an error")
	}
}

func TestResourceSamplerRebaselinesAfterIdleGap(t *testing.T) {
	root := t.TempDir()
	sysRoot := t.TempDir()
	writeFakeProc(t, root, "cpu  110 0 50 840 0 0 0 0 0 0", 200, 50)
	s := &resourceSampler{}
	host := Host{}
	if _, err := s.sample(context.Background(), root, sysRoot, host); err != nil {
		t.Fatal(err)
	}

	writeFakeProc(t, root, "cpu  130 0 60 890 0 0 0 0 0 0", 240, 110)
	s.prevAt = time.Now().Add(-2 * resourceStaleAfter)
	stale, err := s.sample(context.Background(), root, sysRoot, host)
	if err != nil {
		t.Fatal(err)
	}
	if stale.Ready || stale.CPUPercent != 0 {
		t.Fatalf("sample after an idle gap must only rebaseline: %#v", stale)
	}

	writeFakeProc(t, root, "cpu  150 0 70 940 0 0 0 0 0 0", 280, 170)
	fresh, err := s.sample(context.Background(), root, sysRoot, host)
	if err != nil {
		t.Fatal(err)
	}
	if !fresh.Ready || fresh.CPUPercent != 37.5 {
		t.Fatalf("sample after rebaseline = ready %v, cpu %.1f", fresh.Ready, fresh.CPUPercent)
	}
	if len(fresh.Processes) != 2 || fresh.Processes[0].Name != "worker" || fresh.Processes[0].CPUPercent != 75 {
		t.Fatalf("fresh processes = %#v", fresh.Processes)
	}
}

func TestResourceSamplerSummarySkipsProcessFiles(t *testing.T) {
	root := t.TempDir()
	sysRoot := t.TempDir()
	writeFakeProc(t, root, "cpu  110 0 50 840 0 0 0 0 0 0", 200, 50)
	for _, pid := range []string{"100", "200"} {
		for _, name := range []string{"stat", "statm"} {
			if err := os.Remove(filepath.Join(root, pid, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "not-a-pid"), 0o755); err != nil {
		t.Fatal(err)
	}

	s := &resourceSampler{hostOnly: true}
	view, err := s.sample(context.Background(), root, sysRoot, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if view.ProcessCount != 2 || view.Processes != nil {
		t.Fatalf("summary count = %d, processes = %#v", view.ProcessCount, view.Processes)
	}
	if view.CPUThreads != 2 || view.Load1 != 0.5 {
		t.Fatalf("summary host fields = %#v", view)
	}

	writeFakeProc(t, root, "cpu  130 0 60 890 0 0 0 0 0 0", 240, 110)
	second, err := s.sample(context.Background(), root, sysRoot, Host{})
	if err != nil {
		t.Fatal(err)
	}
	if !second.Ready || second.CPUPercent != 37.5 || second.Processes != nil {
		t.Fatalf("second summary sample = %#v", second)
	}
}

func TestResourceSamplerCachesTemperatures(t *testing.T) {
	root := t.TempDir()
	sysRoot := t.TempDir()
	writeFakeProc(t, root, "cpu  110 0 50 840 0 0 0 0 0 0", 200, 50)
	writeProcFile(t, sysRoot, "class/hwmon/hwmon0", "name", "coretemp\n")
	writeProcFile(t, sysRoot, "class/hwmon/hwmon0", "temp1_input", "55000\n")

	s := &resourceSampler{}
	host := Host{}
	first, err := s.sample(context.Background(), root, sysRoot, host)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Temperatures) != 1 || first.Temperatures[0].Celsius != 55 {
		t.Fatalf("first temperatures = %#v", first.Temperatures)
	}

	writeProcFile(t, sysRoot, "class/hwmon/hwmon0", "temp1_input", "60000\n")
	second, err := s.sample(context.Background(), root, sysRoot, host)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Temperatures) != 1 || second.Temperatures[0].Celsius != 55 {
		t.Fatalf("temperature refreshed before its cadence: %#v", second.Temperatures)
	}

	s.tempsAt = time.Now().Add(-resourceTemperatureInterval)
	third, err := s.sample(context.Background(), root, sysRoot, host)
	if err != nil {
		t.Fatal(err)
	}
	if len(third.Temperatures) != 1 || third.Temperatures[0].Celsius != 60 {
		t.Fatalf("temperature was not refreshed after the cadence: %#v", third.Temperatures)
	}
}

func benchmarkResources(b *testing.B, summary bool) {
	if runtime.GOOS != "linux" {
		b.Skip("reads the host's real /proc and /sys")
	}
	s := &System{summaryResources: resourceSampler{hostOnly: true}}
	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var err error
		if summary {
			_, err = s.ResourcesSummary(ctx)
		} else {
			_, err = s.Resources(ctx)
		}
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkResourcesFull(b *testing.B)    { benchmarkResources(b, false) }
func BenchmarkResourcesSummary(b *testing.B) { benchmarkResources(b, true) }

func TestDistroLogoMatching(t *testing.T) {
	cases := []struct {
		release string
		want    string
	}{
		{"ID=linuxmint\nPRETTY_NAME=\"Linux Mint 22.3\"", "linuxmint"},
		{"ID=ubuntu\nPRETTY_NAME=\"Ubuntu 24.04.1 LTS\"", "ubuntu"},
		{"ID=ubuntu\nNAME=\"Kubuntu\"\nPRETTY_NAME=\"Kubuntu 24.04\"", "kubuntu"},
		{"ID=ubuntu\nNAME=\"Ubuntu MATE\"\nPRETTY_NAME=\"Ubuntu MATE 24.04\"", "ubuntumate"},
		{"ID=pop\nPRETTY_NAME=\"Pop!_OS 22.04 LTS\"", "popos"},
		{"ID=arch\nPRETTY_NAME=\"Arch Linux\"", "archlinux"},
		{"ID=opensuse-leap\nPRETTY_NAME=\"openSUSE Leap 15.6\"", "opensuse"},
		{"ID=rhel\nPRETTY_NAME=\"Red Hat Enterprise Linux 9.4\"", "redhat"},
		{"ID=neon\nPRETTY_NAME=\"KDE neon 6.0\"", "kdeneon"},
		{"ID=rocky\nPRETTY_NAME=\"Rocky Linux 9.4\"", "rockylinux"},
		{"ID=raspbian\nPRETTY_NAME=\"Raspbian GNU/Linux 12\"", "raspberrypi"},
		{"ID=parrot\nPRETTY_NAME=\"Parrot 6.0\"", "parrotsecurity"},
		{"ID=kali\nPRETTY_NAME=\"Kali GNU/Linux Rolling\"", "kalilinux"},
		{"ID=unknown\nPRETTY_NAME=\"Mystery Linux\"", "linux"},
		{"", "linux"},
	}
	for _, tc := range cases {
		if got := distroLogo(parseOSRelease(tc.release)); got != tc.want {
			t.Errorf("distroLogo(%q) = %q, want %q", tc.release, got, tc.want)
		}
	}
}

func TestOSDisplayName(t *testing.T) {
	if got := osDisplayName(parseOSRelease("PRETTY_NAME=\"Linux Mint 22.3\"")); got != "Linux Mint 22.3" {
		t.Fatalf("pretty name = %q", got)
	}
	if got := osDisplayName(parseOSRelease("NAME=\"Debian\"\nVERSION_ID=\"12\"")); got != "Debian 12" {
		t.Fatalf("name + version = %q", got)
	}
	if got := osDisplayName(parseOSRelease("")); got != "Linux" {
		t.Fatalf("fallback = %q", got)
	}
}

func TestDistroLogoAssetsExist(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test file")
	}
	dir := filepath.Join(filepath.Dir(file), "..", "web", "web", "distros")
	known := make(map[string]bool, len(distroLogos))
	for _, slug := range distroLogos {
		known[slug] = true
		if _, err := os.Stat(filepath.Join(dir, slug+".svg")); err != nil {
			t.Errorf("missing distro asset %s: %v", slug, err)
		}
	}
	for id, slug := range distroLogoByID {
		if !known[slug] {
			t.Errorf("distro ID %q points at unknown logo %q", id, slug)
		}
	}
	for _, alias := range distroLogoAliases {
		if !known[alias.slug] {
			t.Errorf("distro alias %q points at unknown logo %q", alias.needle, alias.slug)
		}
	}
}

func TestDemoResources(t *testing.T) {
	d := NewDemo()
	v, err := d.Resources(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !v.Ready || v.ProcessCount != len(v.Processes) || v.ProcessCount == 0 {
		t.Fatalf("demo resources = %#v", v)
	}
	if v.Host.OS != "Linux Mint 22.3" || v.Host.DistroLogo != "linuxmint" {
		t.Fatalf("demo host = %#v", v.Host)
	}
	if v.CPUCores != 2 || v.CPUThreads != 4 {
		t.Fatalf("demo CPU topology = %d cores, %d threads", v.CPUCores, v.CPUThreads)
	}
	if v.MemoryTotalBytes != uint64(7993776)*1024 {
		t.Fatalf("demo memory total = %d", v.MemoryTotalBytes)
	}
	if v.TemperatureCount == 0 || v.TemperatureCount != len(v.Temperatures) || v.Temperatures[0].Celsius < v.Temperatures[len(v.Temperatures)-1].Celsius {
		t.Fatalf("demo temperatures = %#v", v.Temperatures)
	}
	for i := 1; i < len(v.Processes); i++ {
		if v.Processes[i].CPUPercent > v.Processes[i-1].CPUPercent {
			t.Fatalf("processes are not sorted by CPU: %#v", v.Processes)
		}
	}
}
