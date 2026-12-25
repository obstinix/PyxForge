#!/usr/bin/env bash
# Runs every test under the race detector, with coverage.
#
#   race-tests.sh <coverage profile>
#
# The window's tests (internal/ui/shell) are split over several processes, one after the other: each
# test opens windows of its own, Fyne's test driver keeps the fonts of all of them until the process ends,
# and the race detector multiplies that, which took more memory than a Windows runner has.
set -euo pipefail
profile=$1
parts=6
shell=./internal/ui/shell
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export GOFLAGS="${GOFLAGS:-} -race"

failed=0
mapfile -t others < <(go list ./... | grep -v '/internal/ui/shell$')
go test -timeout 35m -coverprofile="$work/others.out" -coverpkg=./... "${others[@]}" || failed=1

# The names, dealt out in turn, so that no part gets all the slow ones.
go test -list . "$shell" | tr -d '\r' | grep -E '^(Test|Fuzz|Example)' > "$work/names"
total=0
for ((p = 0; p < parts; p++)); do
	mapfile -t names < <(awk -v n="$parts" -v p="$p" 'NR % n == p' "$work/names")
	total=$((total + ${#names[@]}))
	pattern=$(IFS='|'; echo "${names[*]}")
	echo "== the window's tests, part $((p + 1)) of $parts: ${#names[@]}"
	go test -timeout 20m -run "^($pattern)\$" -coverprofile="$work/shell-$p.out" -coverpkg=./... "$shell" || failed=1
done
[ "$total" -eq "$(wc -l < "$work/names")" ] && [ "$total" -gt 0 ] || { echo "::error::$total tests were run, $(wc -l < "$work/names") are there"; exit 1; }

# One profile of all of them: the first line says how it was counted.
{ head -n 1 "$work/others.out"; for f in "$work"/*.out; do tail -n +2 "$f"; done; } > "$profile" || true
exit "$failed"
