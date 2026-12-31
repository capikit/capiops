#!/bin/sh
# Publishes the official modules of main: builds them here, checks that GitHub
# has exactly the same files, shows what changes in the list, asks for the
# password of the key, signs the list and sends it. From then on, `cops module`
# sees them. It runs after the workflow Modules has sent the files.
# Usage: scripts/sign-modules.sh
set -eu
cd "$(git rev-parse --show-toplevel)"
root="$PWD"
work="$(mktemp -d)"
trap 'cd "$root"; git worktree remove --force "$work/src" 2>/dev/null || true; rm -rf "$work"' EXIT
trap 'exit 130' INT TERM # so that Ctrl+C cleans up too
git fetch -q origin main
git worktree add -q --detach "$work/src" origin/main
cd "$work/src"
GOTOOLCHAIN="go$(sed -n 's/^go //p' go.mod)"
export GOTOOLCHAIN
scripts/module-places.sh >"$work/places"
echo "Building the modules of main here, to compare them with what GitHub has..."
go run ./scripts/modules list "$work/out" "$work/places"
echo
go run ./scripts/release-sign modules "$work/out/modules.txt"
go run ./scripts/modules pack "$work/out"
step() { go run ./scripts/release-sign step "$@"; }
gh release view modules >/dev/null 2>&1 || step "Making the place of the list" "The place of the list is made" \
	gh release create modules --prerelease --latest=false --target "$(git rev-parse HEAD)" --title "Official modules" \
	--notes "The signed list of the official modules, that \`cops module\` reads. For a place with no internet, capiops-modules.tar.gz has all of them: \`cops module install NAME --from capiops-modules.tar.gz\`. This is not a version of capiops."
step "Sending the file for who has no internet" "The file for who has no internet is there" gh release upload modules "$work/out/capiops-modules.tar.gz" --clobber
# The last one: it is what makes the new modules exist.
step "Sending the signed list" "The signed list is there" gh release upload modules "$work/out/modules.json" --clobber
echo
echo "Done. See them with \`cops module list --available\`"
