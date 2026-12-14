# Resource monitor

How Sambista gets host CPU, memory, load, uptime, temperatures and per-process usage. Standard library only; no external command, no `syscall.Getrusage` (it reports lifetime peak RSS and cumulative CPU for one process, not current usage).

Code: `internal/samba/resources.go`, `internal/samba/temperatures.go`, `internal/web/monitor.go`.

## Flow

```
monitor.go ticker (3 s)
   └─ System.Resources(ctx)
        ├─ non-Linux → ResourceView{Notice}
        └─ resourceSampler.sample(ctx, "/proc", "/sys", host)
             ├─ readProcSnapshot   → /proc files
             ├─ readCPUCores       → /sys/devices/system/cpu
             ├─ readTemperatures   → /sys/class/hwmon, /sys/class/thermal
             └─ diff against the previous snapshot → percentages
```

The roots are parameters, so tests point them at a fake `/proc` and `/sys` tree.

## Files read

| File | Parser | Gives |
|---|---|---|
| `/proc/stat` | `parseProcStatFile` | Aggregate `cpu` ticks, thread count |
| `/proc/meminfo` | `parseMeminfoFile` | Memory and swap |
| `/proc/loadavg` | `parseLoadavgFile` | 1, 5, 15 minute load |
| `/proc/uptime` | `parseUptimeFile` | Uptime seconds |
| `/proc/<pid>/comm` | `readProcProcesses` | Process name |
| `/proc/<pid>/stat` | `parseProcStat` | utime + stime ticks, start time |
| `/proc/<pid>/statm` | `parseProcStatm` | RSS |
| `/sys/devices/system/cpu/**` | `readCPUCores` | Physical cores |
| `/sys/class/hwmon/**`, `/sys/class/thermal/**` | `readTemperatures` | Sensors |

Each read uses `os.ReadFile`; a missing or unreadable file in the host set returns an error, while a missing per-process or sysfs file is skipped.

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

The first sample has no previous snapshot, so `Ready` is `false` and the UI shows a skeleton. A counter that goes backwards, or a zero delta, also leaves `Ready` false.

## Cores vs threads

`readCPUCores` reads `/sys/devices/system/cpu/online` (a list such as `0-3` or `0,2-5`, parsed by `readCPUList`) and falls back to globbing `cpu[0-9]*`. For each online CPU it reads `topology/physical_package_id` and `topology/core_id` (or `thread_siblings_list` when `core_id` is absent) and counts unique `package|core` pairs. Without topology files it returns 0 instead of guessing.

## Memory and swap

`parseMeminfoFile` splits each `Key: value kB` line and multiplies by 1024.

- Used = `MemTotal - MemAvailable`; if `MemAvailable` is missing (old kernels), available = `MemFree + Buffers + Cached`.
- Available is clamped to total.
- Swap used = `SwapTotal - SwapFree`, with free clamped to total.

## Load and uptime

`loadavg` is `1m 5m 15m running/total lastpid`; the first three fields are parsed as floats. `uptime` is `uptime idle`; the first field is truncated to whole seconds.

## Processes

`readProcProcesses` lists `/proc`, keeps directories whose name is an integer, and reads three files per PID. Any failure (the process exited mid-read, permissions) skips that PID. The context is checked every 32 entries so a cancelled request stops early.

- **Name**: `comm`, trimmed; the PID if empty.
- **Ticks**: `parseProcStat` finds the **last** `)` (the command name can contain spaces and parentheses), then splits the rest. Fields 11 and 12 after it are `utime` and `stime`; their sum is the process's CPU ticks. Field 19 is `starttime`.
- **RSS**: field 2 of `statm` (resident pages) times `os.Getpagesize()`.

Process CPU uses the same host tick delta as the host figure:

```
process % = (ticks - prev.ticks) / totalDelta * 100
```

So it is a share of the whole machine (0-100), not top-style per-core. A process counts only if its PID existed in the previous snapshot with the same `starttime` (this rejects PID reuse) and its ticks increased; otherwise it reports 0. The list is sorted by CPU, then RSS, then PID.

## Temperatures

Values are millidegrees Celsius; `readMilliCelsius` divides by 1000 and rounds to one decimal. Zero and negative values are kept.

1. **hwmon first** (detailed view): for each `/sys/class/hwmon/hwmon*`, the device is `name`; each `temp*_input` is a reading, labelled by the matching `temp*_label` or, failing that, `temp1`, `temp2`, etc. Devices that produced readings are recorded by normalised name.
2. **Thermal zones**: `/sys/class/thermal/thermal_zone*/temp`, named by `type`. A zone is skipped when its normalised type matches an hwmon device that produced readings, or when it is a CPU package zone (`x86_pkg_temp`, `k10temp`, `zenpower`, `cpu-thermal`, ...) and a CPU hwmon driver (`coretemp`, `k10temp`, ...) is present.
3. Results are sorted hottest first, then by device and name.

`normalizeSensorKey` lowercases and strips non-alphanumerics so `x86_pkg_temp` and `x86pkgtemp` compare equal. VMs and containers with no sensors return an empty list.

## Caching and API

`internal/web/monitor.go` owns the only sampler loop: one startup sample for the CPU baseline, then a replacement every 3 seconds on a `time.Ticker`. Requests never read `/proc` themselves; `GET /api/resources` returns the cached `ResourceView`. If a later read fails the previous sample stays; if none ever succeeded, the first view carries a notice. The endpoint is auth-guarded and sends `Cache-Control: no-store`.

`?summary=1` drops the `processes` array (`process_count` stays) for Overview's Host load strip. Both frontend timers poll every 3 seconds only while their route is visible.

Non-Linux builds return a `Notice` instead of invented values. Demo mode reports 2 cores / 4 threads, 7.6 GiB, 12 processes and six sensors with small changes per tick.

## Verification

Linux Mint 22.3 / kernel 7.0.0-44-generic via Wraith: `lscpu` and sysfs reported 2 cores / 4 threads (Intel i5-3437U); `/proc/meminfo` 7,993,776 kB (7.6 GiB). `/api/resources` returned `cpu_cores:2`, `cpu_threads:4`, `memory_total_bytes:8,185,626,624`, 279 processes and 9 hwmon readings (coretemp and acpitz); its sampled time advanced each tick. `?summary=1` omitted the process array while keeping `process_count`.

Unit tests cover the sampler against a fake `/proc` tree, CPU topology, process-stat parsing, thermal/hwmon parsing and dedupe, demo resources, the API and the summary query.
