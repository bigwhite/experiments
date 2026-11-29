#!/bin/bash
# 集中执行剩余测量：CPU profile、RSS、生命周期、Dlopen 成本、构建对比。
# 所有原始输出保存到 bench-results/。
set -e
cd "$(dirname "$0")"
R=bench-results
PATH="$PATH:/root/.bin/go1.27.3/bin"
mkdir -p "$R"

echo "=== [1] CPU profiles ==="
CGO_ENABLED=1 go test -run='^$' -bench=BenchmarkNativeAbs -benchtime=10s \
    -cpuprofile="$R/cgo.cpu" -o "$R/cgo.test" >/dev/null 2>&1
CGO_ENABLED=0 go test -run='^$' -bench=BenchmarkNativeAbs -benchtime=10s \
    -cpuprofile="$R/purego.cpu" -o "$R/purego.test" >/dev/null 2>&1
CGO_ENABLED=0 go test -run='^$' -bench=BenchmarkPuregoSyscallNAbs -benchtime=10s \
    -cpuprofile="$R/purego-syscalln.cpu" >/dev/null 2>&1
echo "cpu profiles done"

echo "=== [2] RSS: startup footprint (benchtime=1x) ==="
for bin in cgo.test purego.test; do
    for i in 1 2 3 4 5; do
        /usr/bin/time -v "$R/$bin" -test.run='^$' -test.bench=BenchmarkNativeAbs \
            -test.benchtime=1x 2>&1 |
            grep -E "Maximum resident set size" |
            sed "s|^|$bin |"
    done
done | tee "$R/rss-startup.txt"

echo "=== [3] RSS: during 10s abs benchmark ==="
for bin in cgo.test purego.test; do
    for i in 1 2 3 4 5; do
        /usr/bin/time -v "$R/$bin" -test.run='^$' -test.bench=BenchmarkNativeAbs \
            -test.benchtime=10s 2>&1 |
            grep -E "Maximum resident set size" |
            sed "s|^|$bin |"
    done
done | tee "$R/rss-bench.txt"

echo "=== [4] mem lifecycle ==="
CGO_ENABLED=1 go test -run TestNativeMemLifecycle -v 2>&1 | tee "$R/memlifecycle-cgo.txt"
CGO_ENABLED=0 go test -run TestNativeMemLifecycle -v 2>&1 | tee "$R/memlifecycle-purego.txt"

echo "=== [5] dlopen/register/first-call cost ==="
CGO_ENABLED=0 go build -o /tmp/dlopencost ./dlopencost
for i in 1 2 3 4 5; do /tmp/dlopencost; done | tee "$R/dlopencost.txt"

echo "=== [6] process startup time (10 runs each) ==="
CGO_ENABLED=1 go build -o cgo-app
CGO_ENABLED=0 go build -o purego-app
for bin in cgo-app purego-app; do
    t0=$(date +%s%N)
    for i in {1..10}; do "./$bin" >/dev/null 2>&1; done
    t1=$(date +%s%N)
    echo "$bin: $(( (t1 - t0) / 10 / 1000 )) us/launch avg"
done | tee "$R/startup-time.txt"

echo "=== [7] binary size & linking ==="
ls -l cgo-app purego-app | awk '{print $9, $5}' | tee "$R/binary-size.txt"
file cgo-app purego-app | tee -a "$R/binary-size.txt"
echo "--- cgo-app dynamic deps:" | tee -a "$R/binary-size.txt"
readelf -d cgo-app 2>/dev/null | grep -E "NEEDED" | tee -a "$R/binary-size.txt"
readelf -V cgo-app 2>/dev/null | grep -m2 GLIBC | tee -a "$R/binary-size.txt"
echo "--- purego-app dynamic deps:" | tee -a "$R/binary-size.txt"
readelf -d purego-app 2>/dev/null | grep -E "NEEDED" || echo "(no dynamic section - static binary)" | tee -a "$R/binary-size.txt"

echo "=== [8] cross compile ==="
echo "--- cgo -> linux/arm64 (expected failure):" | tee "$R/crosscompile.txt"
CGO_ENABLED=1 GOOS=linux GOARCH=arm64 go build -o /tmp/cgo-app-arm64 2>&1 | head -8 | tee -a "$R/crosscompile.txt" || true
echo "--- purego -> linux/arm64:" | tee -a "$R/crosscompile.txt"
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o purego-app-arm64 2>&1 | tee -a "$R/crosscompile.txt"
ls -l purego-app-arm64 | awk '{print $9, $5}' | tee -a "$R/crosscompile.txt"
file purego-app-arm64 | tee -a "$R/crosscompile.txt"

echo "=== [9] incremental build time (5 runs each) ==="
MARKER="zz-build-probe"
for mode in 1 0; do
    for i in 1 2 3 4 5; do
        echo "// $MARKER" >> direct.go
        t0=$(date +%s%N)
        CGO_ENABLED=$mode go build -o /tmp/build-time-probe
        t1=$(date +%s%N)
        echo "CGO_ENABLED=$mode incremental: $(( (t1 - t0) / 1000000 )) ms"
    done
done | tee "$R/buildtime.txt"
sed -i "/\/\/ $MARKER/d" direct.go
go build -o /tmp/build-time-probe && rm -f /tmp/build-time-probe

echo "=== all measurements done ==="
