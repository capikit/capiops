#!/bin/sh
# Installs capiops, which is one program. Safe to run again: it upgrades.
#
#   curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/install.sh | sh
#   curl -fsSL .../install.sh | sudo sh            # for every user of the computer
#   ./install.sh --binary dist/cops            # a build of your own
#   curl -fsSL .../install.sh | sh -s -- --uninstall
#
# Where it goes:
#   as a user:   ~/.local/bin/cops
#   as root:     /usr/local/bin/cops
#
# It changes nothing else, and never touches your projects (~/.local/share/capiops).
#
# Everything runs from main, called on the last line, so a download cut short by
# "curl | sh" never runs half a script.
set -eu

REPO="${CAPIOPS_REPO:-capikit/capiops}"
# Releases come from GitHub; a mirror serving the same paths can stand in.
DOWNLOAD_URL="${CAPIOPS_DOWNLOAD_URL:-https://github.com}"
# The minisign key that signs the releases of the family. A repository of your
# own signs with its own key.
PUBLIC_KEY="${CAPIOPS_PUBLIC_KEY:-RWQX4dS0hN1LnnBen2VJ0lLEZoCegZ63vuY0mEg6mIIQLVbHqrQr0wN8}"

BINARY="" VERSION=latest UNINSTALL=0 SKIP_SIGNATURE=0 TMP="" DST=""

say() { printf '\033[1m==>\033[0m %s\n' "$*"; }
warn() { printf '\033[33mwarning:\033[0m %s\n' "$*" >&2; }
die() { printf '\033[31merror:\033[0m %s\n' "$*" >&2; exit 1; }
cleanup() { if [ -n "$TMP" ]; then rm -rf "$TMP"; fi; }

usage() {
	cat <<'EOF'
Install or upgrade capiops, in ~/.local/bin (or /usr/local/bin, as root).

  curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/install.sh | sh

  --version VERSION   release to install, such as v1.2.3 (default: the latest)
  --binary PATH       install this binary instead of downloading a release
  --skip-signature    do not check who signed the release; its checksum is still checked
  --uninstall         remove the program. Your projects stay
EOF
	exit "${1:-0}"
}

fetch() { # fetch URL FILE [progress]
	if [ -n "${3:-}" ] && [ -t 2 ] && command -v curl >/dev/null; then
		curl -fL --progress-bar --retry 3 -o "$2" "$1" # somebody is looking
	elif command -v curl >/dev/null; then
		curl -fsSL --retry 3 -o "$2" "$1"
	elif command -v wget >/dev/null; then
		wget -q -O "$2" "$1"
	else
		die "curl or wget is needed to download capiops."
	fi
}

sha256() {
	if command -v sha256sum >/dev/null; then sha256sum "$1" | cut -d' ' -f1
	else shasum -a 256 "$1" | cut -d' ' -f1; fi
}

# signed FILE SIGNATURE: FILE carries this Ed25519 signature (64 bytes) of PUBLIC_KEY.
signed() {
	openssl pkeyutl -verify -pubin -keyform DER -inkey "$TMP/key.der" -rawin -in "$1" -sigfile "$2" >/dev/null 2>&1
}

# check_signature: SHA256SUMS was signed with PUBLIC_KEY, for this version. A
# minisign signature is four lines: a comment, the signature in base64 (2 bytes
# saying how, 8 of key id, 64 of signature), a trusted comment, and the
# signature of those 64 bytes and that comment.
check_signature() {
	sums="$TMP/SHA256SUMS" sig="$TMP/SHA256SUMS.minisig"
	fetch "$1/SHA256SUMS.minisig" "$sig" ||
		die "this release is not signed (yet), so it was not installed. To install it anyway, add --skip-signature."
	bad="the release's signature is not from capiops's key; nothing was changed."
	comment="$(sed -n '3s/^trusted comment: //p' "$sig")"
	if command -v minisign >/dev/null; then
		minisign -Vqm "$sums" -x "$sig" -P "$PUBLIC_KEY" >/dev/null 2>&1 || die "$bad"
	elif openssl pkeyutl -help 2>&1 | grep -q -e '-rawin'; then
		{
			printf '\060\052\060\005\006\003\053\145\160\003\041\000'
			echo "$PUBLIC_KEY" | openssl base64 -d -A | tail -c 32
		} >"$TMP/key.der"
		sed -n 2p "$sig" | openssl base64 -d -A >"$TMP/sig"
		sed -n 4p "$sig" | openssl base64 -d -A >"$TMP/sig.comment"
		tail -c 64 "$TMP/sig" >"$TMP/sig.sums"
		{ cat "$TMP/sig.sums"; printf '%s' "$comment"; } >"$TMP/commented"
		case "$(head -c 2 "$TMP/sig")" in
		ED) openssl dgst -blake2b512 -binary "$sums" >"$TMP/message" || die "$bad" ;;
		Ed) cp "$sums" "$TMP/message" ;;
		*) die "$bad" ;;
		esac
		signed "$TMP/message" "$TMP/sig.sums" && signed "$TMP/commented" "$TMP/sig.comment" || die "$bad"
	else
		die "this machine cannot check the release's signature. Install openssl 3 or minisign and run this again, or add --skip-signature to do without."
	fi
	# The comment ties the signature to one version of capiops: the same key signs
	# the other versions and capiops's sisters.
	other="the signature belongs to another release ($comment); nothing was changed."
	case "$comment" in
	"capiops v"*) [ "$VERSION" = latest ] || [ "$comment" = "capiops v${VERSION#v}" ] || die "$other" ;;
	*) die "$other" ;;
	esac
	say "Signature checked: $comment"
}

# download_release fetches the binary for this machine and checks its SHA-256
# against the release's SHA256SUMS, and who signed them. Sets BINARY.
download_release() {
	case "$(uname -m)" in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*) die "there is no capiops release for $(uname -m); build it from source and pass --binary." ;;
	esac
	asset="capiops_linux_$arch"
	if [ "$VERSION" = latest ]; then
		base="$DOWNLOAD_URL/$REPO/releases/latest/download"
	else
		base="$DOWNLOAD_URL/$REPO/releases/download/$VERSION"
	fi
	TMP="$(mktemp -d)"
	say "Downloading $asset ($VERSION) from $DOWNLOAD_URL/$REPO"
	fetch "$base/$asset" "$TMP/$asset" progress || die "could not download $base/$asset"
	fetch "$base/SHA256SUMS" "$TMP/SHA256SUMS" || die "could not download $base/SHA256SUMS"
	[ "$SKIP_SIGNATURE" -eq 1 ] || check_signature "$base"
	want="$(awk -v a="$asset" '{ f = $2; sub(/^\*/, "", f); if (f == a) print $1 }' "$TMP/SHA256SUMS")"
	[ -n "$want" ] && [ "$want" = "$(sha256 "$TMP/$asset")" ] ||
		die "the downloaded binary does not match the release checksum; nothing was changed."
	chmod 0755 "$TMP/$asset"
	BINARY="$TMP/$asset"
}

# version BINARY: what "cops version" says, without the name.
version() { "$1" version 2>/dev/null | sed -n '1s/^capiops //p'; }

place() {
	if [ "$(id -u)" -eq 0 ]; then DST=/usr/local/bin/cops; else DST="$HOME/.local/bin/cops"; fi
}

install_binary() {
	new="$(version "$BINARY")"
	[ -n "$new" ] || die "$BINARY does not run on this computer (wrong architecture?)."
	dir="$(dirname "$DST")"
	mkdir -p "$dir"
	if [ -f "$DST" ] && cmp -s "$BINARY" "$DST"; then
		say "capiops $new is already installed at $DST"
	else
		old=""
		if [ -x "$DST" ]; then old="$(version "$DST" || true)"; fi
		say "Installing capiops $new at $DST${old:+ (replacing $old)}"
		# Atomic replace, so an upgrade never leaves half a file.
		cp "$BINARY" "$DST.new"
		chmod 0755 "$DST.new"
		mv -f "$DST.new" "$DST"
	fi
	run=cops
	case ":$PATH:" in
	*":$dir:"*) ;;
	*)
		run="$DST"
		warn "$dir is not on your PATH. Open the terminal again or, if that is not enough, add this line to the file of your shell (~/.bashrc or ~/.zshrc):"
		echo "    export PATH=\"$dir:\$PATH\"" >&2
		;;
	esac
	command -v ssh >/dev/null || warn "capiops needs the ssh program (openssh-client), which is not on this computer."
	say "Done. To start, on this computer:"
	echo "    $run init my-servers    in the terminal"
	echo "    $run ui                 in the browser"
	if [ -f /etc/systemd/system/capiops.service ]; then
		say "There is a server here. To update it too (what is running there stops):"
		echo "    sudo $DST server install"
	fi
}

uninstall() {
	place
	[ -e "$DST" ] || [ -L "$DST" ] || die "there is no $DST"
	rm -f "$DST"
	say "Removed $DST. Your projects were not touched."
}

main() {
	while [ $# -gt 0 ]; do
		case "$1" in
		--version) VERSION="${2:?}"; shift ;;
		--binary) BINARY="${2:?}"; shift ;;
		--skip-signature) SKIP_SIGNATURE=1 ;;
		--uninstall) UNINSTALL=1 ;;
		-h | --help) usage ;;
		*) warn "unknown option $1"; usage 1 ;;
		esac
		shift
	done

	[ "$(uname -s)" = Linux ] || die "capiops releases are for Linux; elsewhere build it from source."
	trap cleanup EXIT

	if [ "$UNINSTALL" -eq 1 ]; then
		uninstall
		return
	fi
	[ -n "$BINARY" ] || download_release
	[ -f "$BINARY" ] || die "binary not found: $BINARY"
	place
	install_binary
}

main "$@"
