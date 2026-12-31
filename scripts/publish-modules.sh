#!/bin/sh
# Sends to GitHub the archives of dist/modules that are not there yet. The
# workflow Modules runs it. Nobody installs one before the list that has it is
# signed (make sign-modules).
#
# An archive is never replaced. They go in releases called modules-1, modules-2...
# since GitHub takes 1000 files in each. None is a version of capiops: all are
# pre-releases, so the latest version goes on being the one of the program.
set -eu
cd "$(git rev-parse --show-toplevel)"
places="$(scripts/module-places.sh)"
for f in dist/modules/*.tar.gz; do
	name="$(basename "$f")"
	if printf '%s\n' "$places" | grep -q " $name\$"; then
		echo "$name is already there"
		continue
	fi
	last="$(printf '%s\n' "$places" | sed -n 's/^modules-\([0-9]*\) .*/\1/p' | sort -n | tail -n 1)"
	n="${last:-1}"
	if [ "$(printf '%s\n' "$places" | grep -c "^modules-$n ")" -ge 900 ]; then n=$((n + 1)); fi
	if ! gh release view "modules-$n" >/dev/null 2>&1; then
		gh release create "modules-$n" --prerelease --latest=false --target "$(git rev-parse HEAD)" --title "Official modules, files $n" \
			--notes "The files that \`cops module install\` downloads. This is not a version of capiops."
	fi
	gh release upload "modules-$n" "$f" # without --clobber: it fails if it is there
	places="$places
modules-$n $name"
	echo "$name sent to modules-$n"
done
