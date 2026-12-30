#!/bin/sh
# Signs a published release: asks for the password of the key, builds the same
# version here, checks that GitHub published exactly the same files, signs their
# sums and uploads the signature. The installer takes the release only after this.
# Usage: scripts/sign-release.sh v1.2.3
set -eu
v="${1:?version, such as v1.2.3}"
cd "$(git rev-parse --show-toplevel)"
root="$PWD"
work="$(mktemp -d)"
trap 'cd "$root"; git worktree remove --force "$work/src" 2>/dev/null || true; rm -rf "$work"' EXIT
trap 'exit 130' INT TERM # so that Ctrl+C cleans up too
go run ./scripts/release-sign "$v" "$work/SHA256SUMS" scripts/release-check.sh "$v" "$work"
step() { go run ./scripts/release-sign step "$@"; }
step "Sending the signature" "Signature sent" gh release upload "$v" "$work/SHA256SUMS.minisig" --clobber
# From now on it is the latest one, which the installer takes.
case "$v" in *-*) ;; *) step "Making it the latest version" "It is the latest version" gh release edit "$v" --prerelease=false --latest ;; esac
echo
echo "$v is signed: the installer takes it now."
echo "https://github.com/capikit/capiops/releases/tag/$v"
