package samba

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ResourceView is the last sampled view of host CPU, memory and processes.
// CPUPercent is the host average across CPUThreads; CPUCores is the physical
// core count from sysfs, or 0 when topology is unavailable. Each process
// CPUPercent is that process's share of total host CPU capacity, so both use
// the same 0-100 scale. Ready is false on the first sample, when only a
// baseline exists for the deltas.
type ResourceView struct {
	Ready                bool                 `json:"ready"`
	SampledAt            time.Time            `json:"sampled_at"`
	Host                 Host                 `json:"host"`
	CPUPercent           float64              `json:"cpu_percent"`
	CPUCores             int                  `json:"cpu_cores"`
	CPUThreads           int                  `json:"cpu_threads"`
	Load1                float64              `json:"load1"`
	Load5                float64              `json:"load5"`
	Load15               float64              `json:"load15"`
	UptimeSeconds        uint64               `json:"uptime_seconds"`
	MemoryTotalBytes     uint64               `json:"memory_total_bytes"`
	MemoryUsedBytes      uint64               `json:"memory_used_bytes"`
	MemoryAvailableBytes uint64               `json:"memory_available_bytes"`
	SwapTotalBytes       uint64               `json:"swap_total_bytes"`
	SwapUsedBytes        uint64               `json:"swap_used_bytes"`
	Temperatures         []TemperatureReading `json:"temperatures"`
	TemperatureCount     int                  `json:"temperature_count"`
	Processes            []ProcessUsage       `json:"processes"`
	ProcessCount         int                  `json:"process_count"`
	Notice               string               `json:"notice,omitempty"`
}

// ProcessUsage is one readable process at sample time.
type ProcessUsage struct {
	PID         int     `json:"pid"`
	Name        string  `json:"name"`
	CPUPercent  float64 `json:"cpu_percent"`
	MemoryBytes uint64  `json:"memory_bytes"`
}

type procInfo struct {
	name     string
	ticks    uint64
	start    uint64
	rssBytes uint64
}

type procSnapshot struct {
	totalTicks uint64
	idleTicks  uint64
	threads    int
	memTotal   uint64
	memAvail   uint64
	swapTotal  uint64
	swapFree   uint64
	load1      float64
	load5      float64
	load15     float64
	uptime     uint64
	processes  map[int]procInfo
}

type resourceSampler struct {
	mu   sync.Mutex
	prev *procSnapshot
}

// Resources reads the current host load. Linux is read from /proc; other
// platforms get an explicit notice instead of invented values.
func (s *System) Resources(ctx context.Context) (ResourceView, error) {
	host := s.hostBase()
	if runtime.GOOS != "linux" {
		return ResourceView{Host: host, Notice: "Resource usage is only available on Linux."}, nil
	}
	return s.resources.sample(ctx, "/proc", "/sys", host)
}

func (s *resourceSampler) sample(ctx context.Context, procRoot, sysRoot string, host Host) (ResourceView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	snap, err := readProcSnapshot(ctx, procRoot)
	if err != nil {
		return ResourceView{}, err
	}

	temperatures := readTemperatures(sysRoot)
	view := ResourceView{
		Host:             host,
		SampledAt:        time.Now(),
		CPUCores:         readCPUCores(sysRoot),
		CPUThreads:       snap.threads,
		Load1:            snap.load1,
		Load5:            snap.load5,
		Load15:           snap.load15,
		UptimeSeconds:    snap.uptime,
		MemoryTotalBytes: snap.memTotal,
		SwapTotalBytes:   snap.swapTotal,
		Temperatures:     temperatures,
		TemperatureCount: len(temperatures),
		ProcessCount:     len(snap.processes),
	}

	avail := snap.memAvail
	if avail > snap.memTotal {
		avail = snap.memTotal
	}
	view.MemoryAvailableBytes = avail
	view.MemoryUsedBytes = snap.memTotal - avail

	swapFree := snap.swapFree
	if swapFree > snap.swapTotal {
		swapFree = snap.swapTotal
	}
	view.SwapUsedBytes = snap.swapTotal - swapFree

	prev := s.prev
	var totalDelta, idleDelta uint64
	ready := false
	if prev != nil && snap.totalTicks >= prev.totalTicks {
		totalDelta = snap.totalTicks - prev.totalTicks
		if snap.idleTicks >= prev.idleTicks {
			idleDelta = snap.idleTicks - prev.idleTicks
		}
		if totalDelta > 0 && idleDelta <= totalDelta {
			busy := totalDelta - idleDelta
			view.CPUPercent = round1(float64(busy) / float64(totalDelta) * 100)
			ready = true
		}
	}
	view.Ready = ready

	procs := make([]ProcessUsage, 0, len(snap.processes))
	for pid, cur := range snap.processes {
		p := ProcessUsage{PID: pid, Name: cur.name, MemoryBytes: cur.rssBytes}
		if ready && prev != nil {
			if old, ok := prev.processes[pid]; ok && old.start == cur.start && cur.ticks > old.ticks {
				p.CPUPercent = round1(float64(cur.ticks-old.ticks) / float64(totalDelta) * 100)
			}
		}
		procs = append(procs, p)
	}
	sort.Slice(procs, func(i, j int) bool {
		if procs[i].CPUPercent != procs[j].CPUPercent {
			return procs[i].CPUPercent > procs[j].CPUPercent
		}
		if procs[i].MemoryBytes != procs[j].MemoryBytes {
			return procs[i].MemoryBytes > procs[j].MemoryBytes
		}
		return procs[i].PID < procs[j].PID
	})
	view.Processes = procs
	s.prev = snap
	return view, nil
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func readProcSnapshot(ctx context.Context, root string) (*procSnapshot, error) {
	statData, err := os.ReadFile(filepath.Join(root, "stat"))
	if err != nil {
		return nil, fmt.Errorf("read host CPU: %w", err)
	}
	total, idle, threads, err := parseProcStatFile(string(statData))
	if err != nil {
		return nil, fmt.Errorf("parse host CPU: %w", err)
	}

	memData, err := os.ReadFile(filepath.Join(root, "meminfo"))
	if err != nil {
		return nil, fmt.Errorf("read host memory: %w", err)
	}
	memTotal, memAvail, swapTotal, swapFree, err := parseMeminfoFile(string(memData))
	if err != nil {
		return nil, fmt.Errorf("parse host memory: %w", err)
	}

	loadData, err := os.ReadFile(filepath.Join(root, "loadavg"))
	if err != nil {
		return nil, fmt.Errorf("read load average: %w", err)
	}
	load1, load5, load15, err := parseLoadavgFile(string(loadData))
	if err != nil {
		return nil, fmt.Errorf("parse load average: %w", err)
	}

	uptimeData, err := os.ReadFile(filepath.Join(root, "uptime"))
	if err != nil {
		return nil, fmt.Errorf("read uptime: %w", err)
	}
	uptime, err := parseUptimeFile(string(uptimeData))
	if err != nil {
		return nil, fmt.Errorf("parse uptime: %w", err)
	}

	processes, err := readProcProcesses(ctx, root)
	if err != nil {
		return nil, err
	}

	return &procSnapshot{
		totalTicks: total,
		idleTicks:  idle,
		threads:    threads,
		memTotal:   memTotal,
		memAvail:   memAvail,
		swapTotal:  swapTotal,
		swapFree:   swapFree,
		load1:      load1,
		load5:      load5,
		load15:     load15,
		uptime:     uptime,
		processes:  processes,
	}, nil
}

func parseProcStatFile(data string) (total, idle uint64, threads int, err error) {
	scanner := bufio.NewScanner(strings.NewReader(data))
	found := false
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 5 {
			continue
		}
		name := fields[0]
		if name == "cpu" {
			limit := len(fields)
			if limit > 9 {
				limit = 9
			}
			for i := 1; i < limit; i++ {
				v, perr := strconv.ParseUint(fields[i], 10, 64)
				if perr != nil {
					return 0, 0, 0, perr
				}
				total += v
			}
			idleVal, perr := strconv.ParseUint(fields[4], 10, 64)
			if perr != nil {
				return 0, 0, 0, perr
			}
			idle = idleVal
			if len(fields) > 5 {
				iowait, perr := strconv.ParseUint(fields[5], 10, 64)
				if perr != nil {
					return 0, 0, 0, perr
				}
				idle += iowait
			}
			found = true
			continue
		}
		if isCPUName(name) {
			threads++
		}
	}
	if serr := scanner.Err(); serr != nil {
		return 0, 0, 0, serr
	}
	if !found {
		return 0, 0, 0, errors.New("no aggregate cpu line")
	}
	if threads == 0 {
		threads = runtime.NumCPU()
	}
	return total, idle, threads, nil
}

// readCPUCores counts unique package/core pairs for online CPUs. If topology
// files are missing, it returns 0 rather than guessing cores from threads.
func readCPUCores(sysRoot string) int {
	cpuDir := filepath.Join(sysRoot, "devices", "system", "cpu")
	ids, ok := readCPUList(filepath.Join(cpuDir, "online"))
	if !ok {
		dirs, _ := filepath.Glob(filepath.Join(cpuDir, "cpu[0-9]*"))
		for _, dir := range dirs {
			if n, err := strconv.Atoi(strings.TrimPrefix(filepath.Base(dir), "cpu")); err == nil {
				ids = append(ids, n)
			}
		}
	}
	seen := make(map[string]bool)
	for _, id := range ids {
		dir := filepath.Join(cpuDir, fmt.Sprintf("cpu%d", id))
		pkg := strings.TrimSpace(readSmallFile(filepath.Join(dir, "topology", "physical_package_id")))
		core := strings.TrimSpace(readSmallFile(filepath.Join(dir, "topology", "core_id")))
		if core == "" {
			core = strings.TrimSpace(readSmallFile(filepath.Join(dir, "topology", "thread_siblings_list")))
		}
		if core != "" {
			seen[pkg+"|"+core] = true
		}
	}
	return len(seen)
}

func readCPUList(path string) ([]int, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	var ids []int
	for _, part := range strings.Split(strings.TrimSpace(string(b)), ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		bounds := strings.SplitN(part, "-", 2)
		lo, err := strconv.Atoi(strings.TrimSpace(bounds[0]))
		if err != nil {
			return nil, false
		}
		hi := lo
		if len(bounds) == 2 {
			hi, err = strconv.Atoi(strings.TrimSpace(bounds[1]))
			if err != nil || hi < lo {
				return nil, false
			}
		}
		for n := lo; n <= hi; n++ {
			ids = append(ids, n)
		}
	}
	return ids, len(ids) > 0
}

func isCPUName(name string) bool {
	if len(name) <= 3 || !strings.HasPrefix(name, "cpu") {
		return false
	}
	for _, r := range name[3:] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func parseMeminfoFile(data string) (memTotal, memAvailable, swapTotal, swapFree uint64, err error) {
	values := make(map[string]uint64)
	scanner := bufio.NewScanner(strings.NewReader(data))
	for scanner.Scan() {
		key, rest, ok := strings.Cut(scanner.Text(), ":")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			continue
		}
		n, perr := strconv.ParseUint(fields[0], 10, 64)
		if perr != nil {
			continue
		}
		values[strings.TrimSpace(key)] = n * 1024
	}
	if serr := scanner.Err(); serr != nil {
		return 0, 0, 0, 0, serr
	}
	memTotal, ok := values["MemTotal"]
	if !ok {
		return 0, 0, 0, 0, errors.New("no MemTotal")
	}
	memAvailable, ok = values["MemAvailable"]
	if !ok {
		memAvailable = values["MemFree"] + values["Buffers"] + values["Cached"]
	}
	return memTotal, memAvailable, values["SwapTotal"], values["SwapFree"], nil
}

func parseLoadavgFile(data string) (load1, load5, load15 float64, err error) {
	fields := strings.Fields(data)
	if len(fields) < 3 {
		return 0, 0, 0, errors.New("short loadavg")
	}
	if load1, err = strconv.ParseFloat(fields[0], 64); err != nil {
		return 0, 0, 0, err
	}
	if load5, err = strconv.ParseFloat(fields[1], 64); err != nil {
		return 0, 0, 0, err
	}
	if load15, err = strconv.ParseFloat(fields[2], 64); err != nil {
		return 0, 0, 0, err
	}
	return load1, load5, load15, nil
}

func parseUptimeFile(data string) (uint64, error) {
	fields := strings.Fields(data)
	if len(fields) == 0 {
		return 0, errors.New("empty uptime")
	}
	seconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, err
	}
	if seconds < 0 {
		seconds = 0
	}
	return uint64(seconds), nil
}

func readProcProcesses(ctx context.Context, root string) (map[int]procInfo, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("read process list: %w", err)
	}
	pageSize := uint64(os.Getpagesize())
	processes := make(map[int]procInfo)
	for i, entry := range entries {
		if i%32 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if !entry.IsDir() {
			continue
		}
		pid, perr := strconv.Atoi(entry.Name())
		if perr != nil {
			continue
		}
		dir := filepath.Join(root, entry.Name())

		comm, rerr := os.ReadFile(filepath.Join(dir, "comm"))
		if rerr != nil {
			continue
		}
		stat, rerr := os.ReadFile(filepath.Join(dir, "stat"))
		if rerr != nil {
			continue
		}
		ticks, start, perr := parseProcStat(string(stat))
		if perr != nil {
			continue
		}
		statm, rerr := os.ReadFile(filepath.Join(dir, "statm"))
		if rerr != nil {
			continue
		}
		rssBytes, perr := parseProcStatm(string(statm), pageSize)
		if perr != nil {
			continue
		}
		name := strings.TrimSpace(string(comm))
		if name == "" {
			name = strconv.Itoa(pid)
		}
		processes[pid] = procInfo{name: name, ticks: ticks, start: start, rssBytes: rssBytes}
	}
	return processes, nil
}

func parseProcStat(data string) (ticks, start uint64, err error) {
	closeParen := strings.LastIndexByte(data, ')')
	if closeParen < 0 {
		return 0, 0, errors.New("missing comm")
	}
	fields := strings.Fields(data[closeParen+1:])
	if len(fields) < 20 {
		return 0, 0, errors.New("short process stat")
	}
	utime, err := strconv.ParseUint(fields[11], 10, 64)
	if err != nil {
		return 0, 0, err
	}
	stime, err := strconv.ParseUint(fields[12], 10, 64)
	if err != nil {
		return 0, 0, err
	}
	start, err = strconv.ParseUint(fields[19], 10, 64)
	if err != nil {
		return 0, 0, err
	}
	return utime + stime, start, nil
}

func parseProcStatm(data string, pageSize uint64) (uint64, error) {
	fields := strings.Fields(data)
	if len(fields) < 2 {
		return 0, errors.New("short process statm")
	}
	pages, err := strconv.ParseUint(fields[1], 10, 64)
	if err != nil {
		return 0, err
	}
	return pages * pageSize, nil
}
