# Resource monitor

How Sambista gets host CPU, memory, load, uptime, temperatures and per-process usage. Standard library only; no external command, no `syscall.Getrusage` (it reports lifetime peak RSS and cumulative CPU for one process, not current usage).

Code: `internal/samba/resources.go`, `internal/samba/temperatures.go`, `internal/samba/procfile_*.go`, `internal/samba/procfd_*.go`, `internal/web/monitor.go`.

## Flow

```
GET /api/resources            → full resourceCache   → System.Resources          (Monitor: 4 s)
GET /api/resources?summary=1  → summary resourceCache → System.ResourcesSummary  (Overview: 4 s)
                                      │
                                      ▼
                    resourceSampler.sample(ctx, "/proc", "/sys", host)
                         ├─ readProcSnapshot  (full, or host-only for summary)
                         ├─ readCPUCores      (cached after the first sample)
                         ├─ readTemperatures  (cached for 15 seconds)
                         └─ diff against the previous snapshot → percentages
```

There are two caches and two samplers with separate CPU baselines. The full sampler reads `/proc/<pid>/stat` per process; the summary sampler only counts PID directories. The roots are parameters, so tests point them at a fake `/proc` and `/sys` tree.

## Files read

| File | Parser | Gives |
|---|---|---|
| `/proc/stat` | `parseProcStatFile` | Aggregate `cpu` ticks, thread count |
| `/proc/meminfo` | `parseMeminfoFile` | Memory and swap |
| `/proc/loadavg` | `parseLoadavgFile` | 1, 5, 15 minute load |
| `/proc/uptime` | `parseUptimeFile` | Uptime seconds |
| `/proc/<pid>/stat` | `parseProcStatBytes` | Process name, utime + stime ticks, start time |
| `/proc/<pid>/statm` | `parseProcStatmPages` | RSS pages |
| `/sys/devices/system/cpu/**` | `readCPUCores` | Physical cores (sampled once per sampler) |
| `/sys/class/hwmon/**`, `/sys/class/thermal/**` | `readTemperatures` | Sensors (sampled at most every 15 seconds) |

The top-level files and sysfs entries use `os.ReadFile`. The full scan lists `/proc` with `File.Readdirnames(-1)` (no sorting or `DirEntry` objects) and reads two per-PID files: `stat` for the name, ticks and start time, and `statm` for RSS pages. Both are parsed directly from bytes; `/proc/<pid>/comm` is not read. A missing or unreadable top-level host file returns an error; a missing per-process or sysfs file is skipped.

On Linux the full scan keeps one open descriptor per PID per file in `procFDCache` and reads each with `pread(fd, buf, 0)` every sample. Existing processes cost one syscall per file per tick instead of open/read/close. A failed read (the process exited or the PID was reused) closes and reopens the path. At the end of a complete scan, descriptors for PIDs that are no longer present are closed. Each cache is capped at 384 descriptors (one for `stat`, one for `statm`); extra PIDs fall back to `readProcFile` (open/read/close with a reusable 8 KiB buffer). Other platforms use the same stateless fallback. Summary scans call `Readdirnames` only and count numeric PID directories without opening any per-process file.

## Host CPU

`/proc/stat` begins with an aggregate line:

```
cpu  user nice system idle iowait irq softirq steal ...
cpu0 ...
cpu1 ...
```

- `total` is the sum of fields 1-8 (capped at 8 values; guest columns are already inside `user`/`nice`).
- `idle` is `idle` + `iowait`.
- `CPUThreads` is the count of `cpuN` lines (`isCPUName` accepts `cpu` followed only by digits); it falls back to `runtime.NumCPU()` if none exist.

The counters are cumulative since boot, so one reading says nothing about current load. The sampler keeps the previous snapshot (`resourceSampler.prev`) and computes:

```
totalDelta = total - prev.total
idleDelta  = idle  - prev.idle
CPUPercent = (totalDelta - idleDelta) / totalDelta * 100     (rounded to 1 decimal)
```

A sample more than 15 seconds after the previous one (`resourceStaleAfter`) only re-establishes the baseline: its `Ready` is false and no percentage is computed, preventing an idle gap from being averaged into a "live" reading. The wake-up sequence takes a quick second sample 300 ms later so a valid delta appears immediately. The first sample and a counter that goes backwards or has zero delta also leave `Ready` false.

## Cores vs threads

`readCPUCores` reads `/sys/devices/system/cpu/online` (a list such as `0-3` or `0,2-5`, parsed by `readCPUList`) and falls back to globbing `cpu[0-9]*`. For each online CPU it reads `topology/physical_package_id` and `topology/core_id` (or `thread_siblings_list` when `core_id` is absent) and counts unique `package|core` pairs. Without topology files it returns 0 instead of guessing. Topology is read once per sampler and reused.

## Memory and swap

`parseMeminfoFile` splits each `Key: value kB` line and multiplies by 1024.

- Used = `MemTotal - MemAvailable`; if `MemAvailable` is missing (old kernels), available = `MemFree + Buffers + Cached`.
- Available is clamped to total.
- Swap used = `SwapTotal - SwapFree`, with free clamped to total.

## Load and uptime

`loadavg` is `1m 5m 15m running/total lastpid`; the first three fields are parsed as floats. `uptime` is `uptime idle`; the first field is truncated to whole seconds.

## Processes

The full sampler lists `/proc`, keeps names that parse as an integer PID, and reads two files per PID (`stat` and `statm`). Any failure (the process exited mid-read, permissions) skips that PID. The context is checked every 32 entries so a cancelled request stops early.

- **Name**: between the first `(` and the last `)` in `stat`, trimmed; the PID if empty. This keeps names with spaces or parentheses.
- **Ticks**: `parseProcStatBytes` tokenizes the bytes after the last `)`. Fields 11 and 12 after it are `utime` and `stime`; their sum is the process's CPU ticks. Field 19 is `starttime`.
- **RSS**: field 2 of `statm` (resident pages) times `os.Getpagesize()`.

Process CPU uses the same host tick delta as the host figure:

```
process % = (ticks - prev.ticks) / totalDelta * 100
```

So it is a share of the whole machine (0-100), not top-style per-core. A process counts only if its PID existed in the previous snapshot with the same `starttime` (this rejects PID reuse) and its ticks increased; otherwise it reports 0. The list is sorted by CPU, then RSS, then PID. Summary scans skip all of this and report `process_count` from the PID directories, with no `processes` array.

## Temperatures

Values are millidegrees Celsius; `readMilliCelsius` divides by 1000 and rounds to one decimal. Zero and negative values are kept.

1. **hwmon first** (detailed view): for each `/sys/class/hwmon/hwmon*`, the device is `name`; each `temp*_input` is a reading, labelled by the matching `temp*_label` or, failing that, `temp1`, `temp2`, etc. Devices that produced readings are recorded by normalised name.
2. **Thermal zones**: `/sys/class/thermal/thermal_zone*/temp`, named by `type`. The zone's `type` is read and checked **before** its `temp`: ACPI temperature reads are slow, and a duplicate zone is never read. A zone is skipped when its normalised type matches an hwmon device that produced readings, or when it is a CPU package zone (`x86_pkg_temp`, `k10temp`, `zenpower`, `cpu-thermal`, ...) and a CPU hwmon driver (`coretemp`, `k10temp`, ...) is present.
3. Results are sorted hottest first, then by device and name.

Each sampler caches its readings for 15 seconds (`resourceTemperatureInterval`). `normalizeSensorKey` lowercases and strips non-alphanumerics so `x86_pkg_temp` and `x86pkgtemp` compare equal. VMs and containers with no sensors return an empty list.

## Caching and API

`internal/web/monitor.go` owns the two `resourceCache` instances. Each takes one initial sample at startup, then samples only while a browser is polling:

- An auth-guarded request calls `touch()`, recording the request time and starting the loop if it is stopped.
- The loop samples immediately, takes a second sample 300 ms later (the wake-up baseline), then samples every 4 seconds for both caches (`resourceRefreshInterval` / `monitorRefreshInterval`).
- Before each scheduled sample it checks the last request time. If no request arrived for 8 seconds (`resourceIdleTimeout` / `monitorIdleTimeout`) it clears `running` and exits, so a server with no open page does no `/proc` or `/sys` reads.
- Requests return the latest cached view and never read `/proc` or wait for a scan. If a read fails the previous sample stays; if none ever succeeded, the first view carries a notice.

`GET /api/resources` uses the full cache (4-second sample interval, Monitor). `?summary=1` uses the separate host-only cache (also 4-second sample interval, Overview) and returns `processes: null` plus the directory-based `process_count` for Overview's Host load strip. The endpoint is auth-guarded and sends `Cache-Control: no-store`. The frontend polls Overview (`RESOURCE_POLL_MS`) and Monitor (`MONITOR_POLL_MS`) every 4 seconds, only while the route is visible and the document is not hidden. Hidden or navigated-away pages stop polling, and the server then stops sampling after its 8-second idle timeout.

The Linux descriptor caches are state on the full sampler; they hold one `/proc/<pid>/stat` and one `/proc/<pid>/statm` descriptor per process (up to 384 of each) while the service runs even when sampling is idle. Closed processes are dropped on the next complete scan.

Non-Linux builds return a `Notice` instead of invented values. Demo mode reports 2 cores / 4 threads, 7.6 GiB, 12 processes and six sensors.

## Verification

Unit tests cover the sampler against a fake `/proc` tree, CPU topology, process-stat parsing (including names with spaces and parentheses), statm RSS parsing, thermal/hwmon parsing and dedupe, temperature caching, the idle-gap rebaseline, host-only summary sampling, the demand-driven cache, descriptor reuse/pruning on Linux, demo resources, the API and the summary query. The full suite passes locally; the resource tests and benchmarks also ran with a Linux test binary on the target host.

Benchmarks on Linux Mint 22.3 / Intel i5-3437U, 278 processes, `go1.27.5`:

| Benchmark | Wall | CPU |
|---|---|---|
| `BenchmarkResourcesSummary` | ~1.1 ms/op | ~1.2 ms/op |
| `BenchmarkResourcesFull` | ~3.2 ms/op | ~3.3 ms/op |
| `readTemperatures` (one 15 s refresh) | ~30 ms | ~9 ms |

The full benchmark includes the descriptor-cached `stat` + `statm` reads for every PID and reuses the temperature cache; in steady state the ~30 ms ACPI temperature read adds only the amortized 15-second cost. Before this pass, the full sampler opened, read and closed `comm` + `stat` + `statm` for every PID and took ~15.6 ms per full sample; the original background sampler also took ~60 ms of wall time in `readTemperatures` every 3-second tick (it read duplicate thermal zones before discarding them).

For a hard check, `scripts/bench-cpu.sh /path/to/sambista` starts a throwaway loopback instance, polls `/api/resources` every 10 seconds (the script default; `SAMBISTA_BENCH_POLL_MS` overrides it) for 30 seconds, and exits non-zero if the process exceeds the default **0.070% of all cores** budget. On the target host the final build measured **0.050% of all 4 cores** (6 CPU ticks over 30 seconds) on the throwaway loopback benchmark: PASS. The deployed service, with Monitor descriptors active, measured **0.058% of all cores** over a steady 30-second window. Overview's 4-second summary polling stayed lower still (roughly 0.03–0.05% of all cores in test windows). The earlier fixes measured 0.70% of all cores before any optimization, then 0.191% with only demand gating and the summary path, before the process-scan and cadence work.
