#!/usr/bin/env bash
# Generates THIRD_PARTY_NOTICES/ for the release zips: the license text of every
# Go module linked into the binary (go-licenses). Usage: scripts/gen-notices.sh [OUTDIR]
set -euo pipefail
cd "$(dirname "$0")/.."
export GOFLAGS=-tags=nodynamic
out=${1:-THIRD_PARTY_NOTICES}
rm -rf "$out"
# goreleaser builds linux only. License files go-licenses does not detect (see the licenses task in
# mise.toml) are linked into the binary and copied below.
undetected=(github.com/segmentio/asm github.com/cyberphone/json-canonicalization github.com/in-toto/attestation github.com/in-toto/in-toto-golang)
GOOS=linux go-licenses save ./cmd/... --save_path="$out" "${undetected[@]/#/--ignore=}"
for m in "${undetected[@]}"; do
  mkdir -p "$out/$m"
  cp "$(go list -m -f '{{.Dir}}' "$m")/LICENSE" "$out/$m/LICENSE"
done
test -n "$(find "$out" -type f -name 'LICENSE*' | head -n 1)" || { echo "no Go module licenses generated" >&2; exit 1; }
printf 'Third-party notices for any-agents-matrix-connector.\n\nEach directory holds the license texts of a Go module linked into the binary.\n' >"$out/README.txt"
