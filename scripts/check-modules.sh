#!/bin/sh
# Compares the official modules with the ones of main: what changed needs a new
# version, even if it was only pkg/sdk or the version of Go.
# Usage: scripts/check-modules.sh check|raise [BASE, which is origin/main]
set -eu
what="${1:?check or raise}"
base="${2:-origin/main}"
cd "$(git rev-parse --show-toplevel)"
root="$PWD"
work="$(mktemp -d)"
trap 'cd "$root"; git worktree remove --force "$work/base" 2>/dev/null || true; rm -rf "$work"' EXIT
trap 'exit 130' INT TERM
git worktree add -q --detach "$work/base" "$(git merge-base "$base" HEAD)"
GOTOOLCHAIN="go$(sed -n 's/^go //p' go.mod)" go run ./scripts/modules "$what" "$work/base"
