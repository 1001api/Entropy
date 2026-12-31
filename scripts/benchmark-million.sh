#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# Keep disposable Pebble worlds on the selected disk, even when /tmp is tmpfs.
work=$(mktemp -d "${BENCH_DISK:-$PWD}/entropy-bench.XXXXXXXX")
trap 'rm -rf -- "$work"' EXIT
export TMPDIR="$work" GOMAXPROCS="${GOMAXPROCS:-4}"
go test -c -o "$work/transit.test" ./internal/jobs
export GOMEMLIMIT="${GOMEMLIMIT:-2400MiB}"
go version
uname -srmo
grep -m1 'model name' /proc/cpuinfo
df -Th "$work"
cat /proc/swaps
for ((run=1; run<=${RUNS:-3}; run++)); do
  echo "run=$run GOMAXPROCS=$GOMAXPROCS GOMEMLIMIT=$GOMEMLIMIT overrides=$*"
  "$work/transit.test" -test.run='^$' -test.bench='^BenchmarkTransit$' -test.benchtime=1x -test.benchmem \
    -scenario=examples/transjakarta/entropy.yaml -population=1000000 -speed=1 -hour=7 -seed=94 \
    -warmup=2m -duration=30m -workers=100 -readers=2 "$@"
done
