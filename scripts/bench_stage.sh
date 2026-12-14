set -euo pipefail
NAME=${1:?stage name, e.g. 00-baseline}
REGEX=${2:-^BenchmarkBlur\$}
SUF=${3:-}
COUNT=${COUNT:-5}
PROF_N=${PROF_N:-3}
OUT=results/$NAME
mkdir -p "$OUT"
BIN=$(mktemp -d)/filters.test

go test -c -o "$BIN" ./filters
{
  echo "stage:   $NAME"
  echo "commit:  $(git rev-parse --short HEAD 2>/dev/null || echo n/a)"
  echo "go:      $(go version)"
  echo "cpus:    ${NUMBER_OF_PROCESSORS:-$(nproc 2>/dev/null || echo ?)}"
} > "$OUT/env.txt"

"$BIN" -test.run '^$' -test.bench "$REGEX" -test.benchmem -test.count "$COUNT" | tee "$OUT/bench$SUF.txt"

"$BIN" -test.run '^$' -test.bench "$REGEX" -test.benchtime ${PROF_N}x \
  -test.cpuprofile "$OUT/cpu$SUF.pprof" -test.memprofile "$OUT/mem$SUF.pprof" -test.memprofilerate 4096 >/dev/null

go tool pprof -top -nodecount=25 "$BIN" "$OUT/cpu$SUF.pprof" > "$OUT/cpu_top$SUF.txt" 2>&1 || true
go tool pprof -sample_index=alloc_space -top -nodecount=15 "$BIN" "$OUT/mem$SUF.pprof" > "$OUT/mem_alloc_top$SUF.txt" 2>&1 || true
echo "saved to $OUT"
