#!/usr/bin/env bash
# Complete, runnable version of the article's dockerd example.
#
# It starts `golinux dockerd` in this process, points DOCKER_HOST at it,
# and then uses the ordinary docker CLI exactly as the article does.
# No Docker daemon is running: every container is a go-linux machine of
# the golinux process below.
#
# Build golinux once:
#   go build -o /tmp/golinux github.com/goccy/go-linux/cmd/golinux
# Then run:
#   GOLINUX=/tmp/golinux ./dockerd.sh
set -euo pipefail

GOLINUX="${GOLINUX:-golinux}"
ADDR="${DOCKER_ADDR:-127.0.0.1:2375}"
REDIS_PORT="${REDIS_PORT:-6379}"

export DOCKER_HOST="tcp://${ADDR}"

"$GOLINUX" dockerd -H "$DOCKER_HOST" &
daemon=$!
cleanup() {
	kill "$daemon" 2>/dev/null || true
	wait "$daemon" 2>/dev/null || true
}
trap cleanup EXIT

# Wait for the Engine API to answer (golinux dockerd has no --wait).
ready=
for _ in $(seq 1 100); do
	if curl -fsS "http://${ADDR}/_ping" >/dev/null 2>&1; then
		ready=1
		break
	fi
	sleep 0.1
done
if [ -z "$ready" ]; then
	echo "golinux dockerd did not start on ${ADDR}" >&2
	exit 1
fi

echo "== docker version =="
docker version

echo "== docker run --rm alpine:3.22 echo hello =="
docker run --rm alpine:3.22 echo hello

echo "== docker run -d --name cache -p ${REDIS_PORT}:6379 redis:7-alpine =="
docker run -d --name cache -p "${REDIS_PORT}:6379" redis:7-alpine

# Wait for the in-guest Redis to accept commands.
ready=
for _ in $(seq 1 300); do
	if docker exec cache redis-cli ping >/dev/null 2>&1; then
		ready=1
		break
	fi
	sleep 0.1
done
if [ -z "$ready" ]; then
	echo "redis did not become ready" >&2
	docker logs cache || true
	exit 1
fi

echo "== docker exec cache redis-cli ping =="
docker exec cache redis-cli ping

echo "== docker logs cache (tail) =="
docker logs cache | tail -5

echo "== docker stop cache && docker rm cache =="
docker stop cache
docker rm cache

echo "OK"