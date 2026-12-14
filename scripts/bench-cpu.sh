#!/usr/bin/env bash
# Strict CPU budget for the Monitor poll. Starts a throwaway Sambista on
# loopback, polls /api/resources like the Monitor page, and fails if the
# process's share of all cores exceeds the budget.
#
# Usage: scripts/bench-cpu.sh /path/to/sambista [budget-percent]
# Defaults: budget 0.070% of all cores, 30s window, one poll every 10s.
# Optional: SAMBISTA_BENCH_PORT, SAMBISTA_BENCH_WINDOW, SAMBISTA_BENCH_POLL_MS.
set -euo pipefail

BIN=${1:-./sambista}
BUDGET=${2:-0.070}
PORT=${SAMBISTA_BENCH_PORT:-8099}
WINDOW=${SAMBISTA_BENCH_WINDOW:-30}
POLL_MS=${SAMBISTA_BENCH_POLL_MS:-10000}

[ -x "$BIN" ] || { echo "usage: $0 /path/to/sambista [budget-percent]" >&2; exit 2; }
[ "$WINDOW" -ge 10 ] || { echo "window must be at least 10 seconds" >&2; exit 2; }

TMP=$(mktemp -d)
JAR="$TMP/cookies"
LOG="$TMP/server.log"
PID=""
cleanup() {
  if [ -n "$PID" ] && kill -0 "$PID" 2>/dev/null; then
    kill "$PID" 2>/dev/null || true
    wait "$PID" 2>/dev/null || true
  fi
  rm -rf "$TMP"
}
trap cleanup EXIT

"$BIN" --listen "127.0.0.1:$PORT" --state-dir "$TMP/state" >"$LOG" 2>&1 &
PID=$!
for _ in $(seq 1 40); do
  curl -fsS --max-time 2 "http://127.0.0.1:$PORT/api/health" >/dev/null 2>&1 && break
  sleep 0.25
done
curl -fsS --max-time 2 "http://127.0.0.1:$PORT/api/health" >/dev/null
ADMIN=$(sed -n 's/^Admin password: //p' "$LOG" | head -1)
[ -n "$ADMIN" ] || { echo "could not read the admin password from the server log" >&2; cat "$LOG" >&2; exit 1; }
curl -fsS --max-time 5 -c "$JAR" -H 'Content-Type: application/json' \
  -d "{\"password\":\"$ADMIN\"}" "http://127.0.0.1:$PORT/api/login" >/dev/null

POLL_S=$((POLL_MS / 1000))
[ "$POLL_S" -ge 1 ] || { echo "poll interval must be at least 1000ms" >&2; exit 2; }
POLLS=$((WINDOW / POLL_S))
[ "$POLLS" -ge 1 ] || { echo "window must contain at least one poll" >&2; exit 2; }

# Prime so the wake-up baseline sample falls outside the measured window.
curl -fsS --max-time 10 -b "$JAR" "http://127.0.0.1:$PORT/api/resources" >/dev/null
sleep 1
TICKS1=$(awk '{print $14 + $15}' "/proc/$PID/stat")
T1=$(date +%s.%N)
for _ in $(seq 1 "$POLLS"); do
  sleep "$POLL_S"
  curl -fsS --max-time 10 -b "$JAR" "http://127.0.0.1:$PORT/api/resources" >/dev/null
done
TICKS2=$(awk '{print $14 + $15}' "/proc/$PID/stat")
T2=$(date +%s.%N)

HZ=$(getconf CLK_TCK)
CORES=$(nproc)
awk -v t1="$TICKS1" -v t2="$TICKS2" -v s1="$T1" -v s2="$T2" -v hz="$HZ" -v cores="$CORES" -v budget="$BUDGET" 'BEGIN {
  dt = s2 - s1
  dtick = t2 - t1
  pct = dtick / (dt * hz * cores) * 100
  printf "Monitor poll: %.4f%% of all %d cores over %.2fs (%d ticks, %.0fHz; budget %.3f%%)\n", pct, cores, dt, dtick, hz, budget
  if (pct > budget) { print "FAIL: CPU budget exceeded"; exit 1 }
  print "PASS: within CPU budget"
}'
