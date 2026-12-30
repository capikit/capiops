#!/bin/sh
# Builds a published release here and compares it with what GitHub published.
# scripts/sign-release.sh runs it, after the key is open.
# Usage: scripts/release-check.sh VERSION FOLDER (SHA256SUMS is left in it)
set -eu
v="$1"
work="$2"
git fetch -q origin tag "$v"
git worktree add -q --detach "$work/src" "$v"
gh release download "$v" --pattern SHA256SUMS --dir "$work" >"$work/log" 2>&1 || { cat "$work/log" >&2; exit 1; }
cd "$work/src"
GOTOOLCHAIN="go$(sed -n 's/^go //p' go.mod)"
export GOTOOLCHAIN
make release VERSION="$v" >"$work/log" 2>&1 || { tail -n 20 "$work/log" >&2; exit 1; }
if ! cmp -s "$work/SHA256SUMS" dist/release/SHA256SUMS; then
	echo "The published files are not the ones this source builds: not signing." >&2
	diff "$work/SHA256SUMS" dist/release/SHA256SUMS >&2 || true
	exit 1
fi
