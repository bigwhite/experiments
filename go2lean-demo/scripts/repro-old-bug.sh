#!/usr/bin/env bash
# Reproduce the Port.Unstring bug that Lean found. The old code is in
# testdata/portold; go2lean cannot prove its contract. The script restores
# lean/Verify.lean and moves the generated Portold files to a temp directory.
set -euo pipefail

cd "$(dirname "$0")/.."
export PATH="$HOME/.elan/bin:$PATH"

backup="$(mktemp)"
artifacts="$(mktemp -d)"
cp lean/Verify.lean "$backup"

cleanup() {
  cp "$backup" lean/Verify.lean
  rm -f "$backup"
  for f in lean/Verify/Gen/Portold.lean lean/Verify/Proofs/Portold.lean; do
    if [ -e "$f" ]; then
      mv "$f" "$artifacts/$(basename "$(dirname "$f")")-$(basename "$f")"
    fi
  done
  echo "generated Portold files: $artifacts"
}
trap cleanup EXIT

echo "== go tool go2lean check ./testdata/portold (expected to fail) =="
set +e
output="$(go tool go2lean check ./testdata/portold 2>&1)"
status=$?
set -e
printf '%s\n' "$output"

if [ "$status" -eq 0 ]; then
  echo "unexpected: the old code passed the check" >&2
  exit 1
fi
if ! grep -q "Port.Unstring: the proof of its contract failed" <<<"$output"; then
  echo "unexpected failure: the check did not report the Port.Unstring proof" >&2
  exit 1
fi

echo "expected: Lean failed to prove the contract of the old code"