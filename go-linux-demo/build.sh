#!/usr/bin/env bash
# Build every example with the memory settings the translated kernel
# needs on a small machine. The first build compiles linuxwasm2go
# (about 480 MB of generated Go source in seven packages) and is slow;
# later builds reuse the Go build cache.
set -euo pipefail

cd "$(dirname "$0")"
mkdir -p bin

export GOMAXPROCS="${GOMAXPROCS:-1}"
export GOGC="${GOGC:-40}"
export GOMEMLIMIT="${GOMEMLIMIT:-2800MiB}"

echo "== golinux =="
go build -p 1 -o bin/golinux github.com/goccy/go-linux/cmd/golinux

if [ ! -f embed/alpine.img ]; then
	echo "== alpine.img =="
	bin/golinux save -o embed/alpine.img alpine:3.22
fi

for ex in basic redis programs snapshot; do
	echo "== $ex =="
	go build -p 1 -o "bin/$ex" "./$ex"
done

echo "== embed (CGO_ENABLED=0, static) =="
CGO_ENABLED=0 go build -p 1 -o bin/embed ./embed

echo
echo "built into bin/:"
ls -lh bin/