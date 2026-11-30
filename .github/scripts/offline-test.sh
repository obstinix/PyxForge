#!/usr/bin/env bash
# offline-test.sh runs a command with the network cut (Phase 16): in a network namespace of its
# own with only the loopback interface up, so the tests' local servers (QMP, the GDB stub, Git,
# update and download servers on 127.0.0.1) work and nothing else is reachable. Before the
# command, it proves the cut: a request to the Go module proxy must fail.
#
#   .github/scripts/offline-test.sh go test ./...
#
# Run what needs the network first (go mod download, building the tests); Go is told not to
# fetch anything here. The namespace is an unprivileged user namespace where the system allows
# one (WSL, most desktops); otherwise (GitHub's Ubuntu runners restrict them) it is made with
# sudo, and the command runs as the calling user again, with its environment.
set -euo pipefail

if [ $# -eq 0 ]; then
  echo "usage: $0 command [args...]" >&2
  exit 2
fi

# Go must not try the network: modules come from the module cache only.
export GOPROXY=off

# What runs first inside the namespace: loopback up, then the proof that nothing else answers.
inner='
  set -eu
  ip link set lo up
  if curl -sS --max-time 5 -o /dev/null https://proxy.golang.org/ 2>/dev/null; then
    echo "offline-test: the network is still reachable" >&2
    exit 97
  fi
  echo "offline-test: network cut (loopback only)"
'
command=$(printf '%q ' "$@")

if unshare -rn true 2>/dev/null; then
  exec unshare -rn bash -c "$inner exec $command"
fi

# With sudo: root makes the namespace, runuser gives the command back to this user (runuser,
# unlike sudo, looks nothing up on the network) with the variables Go and the tests read.
me=$(id -un)
runuser=$(command -v runuser || echo /usr/sbin/runuser)
envs=()
for k in PATH HOME USER GOPATH GOCACHE GOMODCACHE GOROOT GOPROXY GOFLAGS GOTOOLCHAIN \
  TMPDIR RUNNER_TEMP CI GITHUB_ACTIONS; do
  if [ -n "${!k:-}" ]; then envs+=("$k=${!k}"); fi
done
exec sudo unshare --net bash -c "$inner exec $(printf '%q' "$runuser") -u $(printf '%q' "$me") -- env $(printf '%q ' "${envs[@]}") $command"
