#!/bin/sh
# Downloads the programs of a release for the image, and only gives them when the
# key of capiops signed them, for that version.
#
#   sh scripts/signed-release.sh v1.2.3 DIRECTORY
#
# It needs gh, minisign and an empty directory.
set -eu
version="$1" dir="$2"
key="$(sed -n 's/^readonly PUBLIC_KEY=.*:-\(.*\)}"$/\1/p' "$(dirname "$0")/../deploy/setup.sh")"
[ -n "$key" ] || {
	echo "deploy/setup.sh does not have the key" >&2; exit 1
}

gh release download "$version" --repo capikit/capiops --dir "$dir"
cd "$dir"
minisign -Vqm SHA256SUMS -P "$key"
comment="$(sed -n '3s/^trusted comment: //p' SHA256SUMS.minisig)"
[ "$comment" = "capiops $version" ] || {
	echo "the signature is of another release: $comment" >&2; exit 1
}
# What the image takes has to be there, and to be what was signed.
for arch in amd64 arm64; do
	grep -q " [ *]capiops_linux_$arch\$" SHA256SUMS || {
		echo "SHA256SUMS does not have $arch" >&2; exit 1
	}
done
sha256sum --quiet --ignore-missing -c SHA256SUMS
for arch in amd64 arm64; do mv "capiops_linux_$arch" "capiops-$arch"; done
echo "$version is signed"
