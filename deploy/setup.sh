#!/usr/bin/env bash
#
# Installs, upgrades and removes capiops, which is one program.
#
#   curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash
#
# Options go after "-s --", as in: | bash -s -- --uninstall. For all of them: --help.
#
# As a user, the program goes to ~/.local/bin/cops. As root, to /usr/local/bin/cops.
# Nothing else is changed. Only --purge touches your data, and it asks first.
#
# Everything starts in the last line, so a download that was cut never runs half
# of the script.

# This part is also read by other shells, to say what is wrong.
case "${BASH_VERSION:-}" in
'' | [1-3].* | 4.[0-3].*)
	echo "error: this needs bash 4.4 or newer. Run it with | bash, not with | sh" >&2
	exit 1
	;;
*) ;;
esac

set -euo pipefail
shopt -s inherit_errexit

# A mirror with the same paths, or a repository of your own with its own key, can
# take the place of the official ones.
readonly REPO="${CAPIOPS_REPO:-capikit/capiops}"
readonly DOWNLOAD_URL="${CAPIOPS_DOWNLOAD_URL:-https://github.com}"
readonly PUBLIC_KEY="${CAPIOPS_PUBLIC_KEY:-RWQX4dS0hN1LnnBen2VJ0lLEZoCegZ63vuY0mEg6mIIQLVbHqrQr0wN8}"

readonly SERVER_UNIT=/etc/systemd/system/capiops.service
readonly SERVER_DATA=/var/lib/capiops
readonly SERVER_KEY=/etc/credstore.encrypted/capiops.server_key

# What was asked.
action=install
binary=""
version=latest
check_signer=true
assume_yes=false

program=""     # where cops is, or will be
tmp=""         # a folder of this run, deleted at the end
worker=""      # the process of the step that is running
deleting=false # from here on, stopping leaves the work in the middle

usage() {
	cat <<'EOF'
Installs, upgrades and removes capiops.

  curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/setup.sh | bash

Options go after "bash -s --", as in: | bash -s -- --uninstall

  --version VERSION   the release to install, such as v1.2.3 (default: the latest)
  --binary PATH       install this program instead of downloading a release
  --skip-signature    do not check who signed the release, only its checksum
  --uninstall         remove the program. Your projects, passwords and settings stay
  --purge             remove also all that it kept on this computer: the history, the
                      passwords, the settings and the logins. It shows what goes and
                      asks, and asks again for the folders of your projects. The
                      servers that you look after are not touched
  --yes               with --purge, do not ask. The folders of your projects stay
  --help              show this
EOF
}

# ------------------------------------------------------------------ The screen
#
# It looks like cops: a line that moves while something goes on, and one that
# stays when it ends. In a pipe or in a log there is only plain text.

fancy=false
accent="" bold="" faint="" green="" red="" yellow="" button="" reset=""

set_look() {
	[[ -t 1 && "${TERM:-dumb}" != dumb ]] || return 0
	fancy=true
	[[ -z "${NO_COLOR:-}" ]] || return 0

	bold=$'\e[1m' faint=$'\e[90m' green=$'\e[32m' red=$'\e[31m' yellow=$'\e[33m' reset=$'\e[0m'
	accent=$'\e[38;5;172m' button=$'\e[1;38;5;233;48;5;172m'
	if [[ "${COLORTERM:-}" == @(truecolor|24bit) ]]; then
		accent=$'\e[38;2;224;123;44m' button=$'\e[1;38;2;31;18;6;48;2;224;123;44m'
	fi
}

clear_line() { printf '\r\e[K'; }
hide_cursor() { printf '\e[?25l'; }
show_cursor() { printf '\e[?25h'; }

# heading TEXT: what this run does. Only for a person.
heading() {
	! "$fancy" || printf '\n%s%s▌ capiops%s  %s%s%s\n\n' "$accent" "$bold" "$reset" "$faint" "$1" "$reset"
}

# done_line TEXT [NOTE]
done_line() {
	local mark=""
	! "$fancy" || mark="$green✓$reset "
	printf '%s%s%s\n' "$mark" "$1" "${2:+  $faint$2$reset}"
}

# command_line COMMAND ABOUT: something to run next.
command_line() { printf '  %s%-20s%s  %s\n' "$accent" "$1" "$reset" "$2"; }

warn() { printf '%swarning:%s %s\n' "$yellow" "$reset" "$1" >&2; }

fail() {
	printf '%serror:%s %s\n' "$red" "$reset" "$1" >&2
	exit 1
}

# tilde PATH: as a person writes it.
tilde() {
	local home='~'
	printf '%s' "${1/#"$HOME"\//"$home"/}"
}

megabytes() { printf '%d.%d MB' $(($1 / 1000000)) $(($1 % 1000000 / 100000)); }

# repeat TEXT TIMES
repeat() {
	local line
	printf -v line '%*s' "$2" ''
	printf '%s' "${line// /"$1"}"
}

# milliseconds of the clock. Before bash 5, only whole seconds.
milliseconds() {
	local micro="${EPOCHREALTIME:-${SECONDS}000000}"
	printf '%d' $((${micro/[.,]/} / 1000))
}

screen_width() {
	local size
	size="$(stty size 2>/dev/null </dev/tty)" || size="24 80"
	printf '%d' "${size#* }"
}

# ------------------------------------------------------------------- The steps
#
# The work of a step runs apart, so that the line can move. It leaves in files
# what this process has to know: "note", to show at the end, and "why", when it
# does not work.

give_up() {
	printf '%s' "$1" >"$tmp/why"
	exit 1
}

# progress: how much of the download has come, and of how much.
progress() {
	local now total filled
	[[ -s "$tmp/download" ]] || return 0
	now="$(stat -c %s "$tmp/download")"
	# After a redirect there are the headers of each answer: the last one counts.
	total="$(awk -F ': *' 'tolower($1) == "content-length" { n = $2 + 0 } END { print n + 0 }' "$tmp/headers")"
	if ((total < now || $(screen_width) < 80)); then
		printf '  %s%s%s' "$faint" "$(megabytes "$now")" "$reset"
		return
	fi
	filled=$((now * 30 / total))
	printf '  %s%s%s%s%s' "$accent" "$(repeat ━ "$filled")" "$faint" "$(repeat ─ $((30 - filled)))" "$reset"
	printf ' %3d%%  %s%s of %s%s' $((now * 100 / total)) "$faint" "$(megabytes "$now")" "$(megabytes "$total")" "$reset"
}

# animate TEXT: moves a line until the work ends.
animate() {
	local -r frames=(⠋ ⠙ ⠹ ⠸ ⠼ ⠴ ⠦ ⠧ ⠇ ⠏)
	local i more
	hide_cursor
	for ((i = 0; ; i++)); do
		kill -0 "$worker" 2>/dev/null || break
		more="$(progress 2>/dev/null)" || more=""
		clear_line
		printf '%s%s%s %s%s' "$accent" "${frames[i % 10]}" "$reset" "$1" "$more"
		sleep 0.08
	done
	clear_line
	show_cursor
}

# step DOING DONE WORK [ARGUMENT...]
step() {
	local -r doing="$1" finished="$2"
	local start took note=""
	shift 2
	rm -f "$tmp/note" "$tmp/why"
	start="$(milliseconds)"

	"$@" </dev/null &
	worker=$!
	if "$fancy"; then animate "$doing"; else echo "$doing"; fi

	if ! wait "$worker"; then
		worker=""
		! "$fancy" || printf '%s✗%s %s\n' "$red" "$reset" "$doing"
		[[ -s "$tmp/why" ]] || fail "this did not work: $doing"
		fail "$(<"$tmp/why")"
	fi
	worker=""

	"$fancy" || return 0
	[[ ! -s "$tmp/note" ]] || note="$(<"$tmp/note")"
	took=$(($(milliseconds) - start))
	((took < 1000)) || note+="${note:+ }in $((took / 1000)).$((took % 1000 / 100))s"
	done_line "$finished" "$note"
}

# -------------------------------------------------------------- The questions
#
# With "curl | bash" the script itself is what comes in, so the answers come from
# the terminal.

have_terminal() { (: <>/dev/tty) 2>/dev/null; }

# choose QUESTION ABOUT YES: two buttons, as the ones of cops. "Cancel" is the
# one that is chosen at first.
choose() {
	local -r bar="$accent┃$reset"
	local key rest yes=false answer="" on off width above
	# A long text takes more than one line of the screen.
	width="$(screen_width)"
	above=$(((${#1} + 1) / width + (${#2} + 1) / width + 3))
	hide_cursor
	printf '%s %s%s%s\n%s %s%s%s\n%s\n' "$bar" "$bold" "$1" "$reset" "$bar" "$faint" "$2" "$reset" "$bar"
	while [[ -z "$answer" ]]; do
		on="$faint" off="$button"
		! "$yes" || on="$button" off="$faint"
		clear_line
		printf '%s   %s  %s  %s   %s  Cancel  %s' "$bar" "$on" "$3" "$reset" "$off" "$reset"

		IFS= read -rsn1 key || key=q
		case "$key" in
		$'\e')
			rest=""
			IFS= read -rsn2 -t 0.05 rest || true
			case "$rest" in
			'[C' | '[D' | '[Z' | OC | OD) if "$yes"; then yes=false; else yes=true; fi ;;
			'') answer=false ;; # Esc alone
			*) ;;
			esac
			;;
		$'\t' | h | l) if "$yes"; then yes=false; else yes=true; fi ;;
		y | Y) answer=true ;;
		n | N | q) answer=false ;;
		'') answer="$yes" ;; # Enter
		*) ;;
		esac
	done
	clear_line
	printf '\e[%dA\e[J' "$above"
	show_cursor
	"$answer"
}

# confirm QUESTION ABOUT YES
confirm() {
	local answer=""
	if "$fancy"; then
		choose "$@" </dev/tty
		return
	fi
	printf '%s %s [y/N] ' "$1" "$2" >/dev/tty
	read -r answer </dev/tty || true
	[[ "$answer" == @(y|Y|yes|Yes|YES) ]]
}

# ----------------------------------------------------------------- Installing

# fetch URL FILE [HEADERS]: why it did not work stays in "reason".
fetch() {
	if command -v curl >/dev/null; then
		curl -fsSL --retry 3 ${3:+--dump-header "$3"} --output "$2" "$1" 2>"$tmp/reason"
	elif command -v wget >/dev/null; then
		wget --no-verbose --output-document="$2" "$1" 2>"$tmp/reason"
	else
		give_up "curl or wget is needed to download capiops"
	fi
}

# no_download URL
no_download() {
	local reason
	reason="$(sed -n '/./{s/^curl: ([0-9]*) //p;q;}' "$tmp/reason")"
	give_up "could not download $1${reason:+: $reason}"
}

fetch_checksums() {
	fetch "$1/SHA256SUMS" "$tmp/SHA256SUMS" || no_download "$1/SHA256SUMS"
}

# has_signature FILE SIGNATURE: it is the Ed25519 one, of 64 bytes, of our key.
has_signature() {
	openssl pkeyutl -verify -pubin -keyform DER -inkey "$tmp/key.der" -rawin \
		-in "$1" -sigfile "$2" >/dev/null 2>&1
}

# minisign_with_openssl FILE: does what minisign would, where it is not installed.
#
# FILE.minisig has four lines: a comment, a signature in base64 (2 bytes that say
# which kind it is, 8 of who made it, and the 64 of the signature), a trusted
# comment, and a signature of those 64 bytes with that comment.
minisign_with_openssl() {
	local -r file="$1" signature="$1.minisig"
	local kind
	{
		# What comes before the 32 bytes of an Ed25519 key in the DER format.
		printf '\x30\x2a\x30\x05\x06\x03\x2b\x65\x70\x03\x21\x00'
		openssl base64 -d -A <<<"$PUBLIC_KEY" | tail -c 32
	} >"$tmp/key.der"
	sed -n 2p "$signature" | openssl base64 -d -A >"$tmp/first" 2>/dev/null || return 1
	sed -n 4p "$signature" | openssl base64 -d -A >"$tmp/second" 2>/dev/null || return 1
	tail -c 64 "$tmp/first" >"$tmp/first.raw"

	kind="$(head -c 2 "$tmp/first" | od -An -c | tr -d ' \n')"
	case "$kind" in
	ED) openssl dgst -blake2b512 -binary "$file" >"$tmp/message" || return 1 ;;
	Ed) cp "$file" "$tmp/message" ;;
	*) return 1 ;;
	esac
	{
		cat "$tmp/first.raw"
		sed -n '3s/^trusted comment: //p' "$signature" | tr -d '\n'
	} >"$tmp/commented"
	has_signature "$tmp/message" "$tmp/first.raw" && has_signature "$tmp/commented" "$tmp/second"
}

# check_release URL: the checksums were signed with our key, for this version.
check_release() {
	local -r sums="$tmp/SHA256SUMS"
	local openssl_help comment
	fetch_checksums "$1"
	fetch "$1/SHA256SUMS.minisig" "$sums.minisig" ||
		give_up "this release is not signed (yet), so it was not installed. To install it anyway, add --skip-signature"

	openssl_help="$(openssl pkeyutl -help 2>&1)" || true
	if command -v minisign >/dev/null; then
		minisign -Vqm "$sums" -P "$PUBLIC_KEY" >/dev/null 2>&1
	elif [[ "$openssl_help" == *-rawin* ]]; then
		minisign_with_openssl "$sums"
	else
		give_up "this computer cannot check who signed the release. Install openssl 3 or minisign and run this again, or add --skip-signature to do without"
	fi || give_up "the signature of this release is not from capiops's key. Nothing was changed"

	# The same key signs the other versions, and the other programs of the family.
	comment="$(sed -n '3s/^trusted comment: //p' "$sums.minisig")"
	if [[ "$comment" != "capiops v"* || ("$version" != latest && "$comment" != "capiops $version") ]]; then
		give_up "the signature belongs to another release ($comment). Nothing was changed"
	fi
	printf '%s' "${comment#capiops }" | tee "$tmp/signed" >"$tmp/note"
}

# download_program URL: only what is in the checksums is good.
download_program() {
	local expected got
	fetch "$1" "$tmp/download" "$tmp/headers" || no_download "$1"
	expected="$(awk -v name="${1##*/}" '$2 == name || $2 == "*" name { print $1 }' "$tmp/SHA256SUMS")"
	got="$(sha256sum "$tmp/download")"
	[[ -n "$expected" && "$expected" == "${got%% *}" ]] ||
		give_up "what was downloaded does not match the checksum of the release. Nothing was changed"
	megabytes "$(stat -c %s "$tmp/download")" >"$tmp/note"
	chmod 755 "$tmp/download"
	mv "$tmp/download" "$tmp/cops"
}

# download_release sets binary.
download_release() {
	local -r releases="$DOWNLOAD_URL/$REPO/releases"
	local machine arch from="$releases/download/$version" name="$version"
	machine="$(uname -m)"
	case "$machine" in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*) fail "there is no release of capiops for $machine. Build it from the source and use --binary" ;;
	esac
	if [[ "$version" == latest ]]; then
		from="$releases/latest/download" name="the latest version"
	fi

	if "$check_signer"; then
		step "Checking who signed $name" "The signature is the one of capiops" check_release "$from"
		# The latest one can be another one in a moment.
		name="$(<"$tmp/signed")" from="$releases/download/$name"
	else
		warn "nobody checks who made this release"
		step "Looking for $name" "Found $name" fetch_checksums "$from"
	fi
	step "Downloading $name" "Downloaded $name" download_program "$from/capiops_linux_$arch"
	binary="$tmp/cops"
}

# version_of PROGRAM: such as v1.2.3, or nothing when it does not run.
version_of() { "$1" version 2>/dev/null | sed -n '1s/^capiops //p' || true; }

try_program() {
	version_of "$binary" >"$tmp/version"
	[[ -s "$tmp/version" ]] ||
		give_up "$binary does not run on this computer. It can be the one for another kind of processor"
}

# put_in_place: all at once, so that an upgrade never leaves half a program.
put_in_place() {
	local -r folder="${program%/*}"
	mkdir -p "$folder"
	cp "$binary" "$program.new"
	chmod 755 "$program.new"
	mv -f "$program.new" "$program"
}

say_how_to_start() {
	local -r folder="${program%/*}"
	local run=cops
	if [[ ":$PATH:" != *":$folder:"* ]]; then
		run="$(tilde "$program")"
		warn "$(tilde "$folder") is not on your PATH. Open the terminal again or, if that is not enough, add this line to the file of your shell (~/.bashrc or ~/.zshrc):"
		echo "  export PATH=\"$folder:\$PATH\"" >&2
	fi
	command -v ssh >/dev/null ||
		warn "capiops needs the program ssh (openssh-client), which is not on this computer"

	printf '\n%s%sNext%s\n' "$accent" "$bold" "$reset"
	command_line "$run init ~/shop" "your first project, in the terminal"
	command_line "$run ui" "the same, in the browser"
	if [[ -f "$SERVER_UNIT" ]]; then
		printf '\n%s%sThere is a server here%s\n' "$accent" "$bold" "$reset"
		command_line "sudo $program server install" "update it too. What is running there stops"
	fi
	! "$fancy" || echo
}

install_program() {
	local new old=""
	heading "installs on this computer"
	[[ -n "$binary" ]] || download_release
	[[ -f "$binary" ]] || fail "there is no file $binary"
	step "Trying it on this computer" "It works on this computer" try_program

	new="$(<"$tmp/version")"
	if cmp -s "$binary" "$program"; then
		done_line "capiops $new is already installed" "$(tilde "$program")"
	else
		[[ ! -x "$program" ]] || old="$(version_of "$program")"
		put_in_place
		done_line "capiops $new installed${old:+, in the place of $old}" "$(tilde "$program")"
	fi
	say_how_to_start
}

# ------------------------------------------------------------------- Removing

# warn_about_shell: without the program, the line that lets Tab complete gives an
# error in each new terminal.
warn_about_shell() {
	local file
	for file in "$HOME/.zshrc" "$HOME/.bashrc" "$HOME/.config/fish/config.fish"; do
		! grep -qs '^[^#]*cops completion' "$file" ||
			warn "$(tilde "$file") still has a line with \"cops completion\". Take it out, or each new terminal shows an error"
	done
}

uninstall() {
	heading "removes the program"
	[[ -e "$program" || -L "$program" ]] || fail "there is no $(tilde "$program")"
	rm -f "$program"
	done_line "Program removed" "$(tilde "$program")"
	echo "Your projects, passwords and settings stay. To delete them too, use --purge."
	warn_about_shell
}

# What --purge deletes: what each thing is, and where. The folders of a person are
# apart, because what is in them is not only of capiops.
names=() paths=() folders=()

found() {
	[[ -e "$2" || -L "$2" ]] || return 0
	names+=("$1")
	paths+=("$2")
}

# folder_of LINK: where a project is, when that is a place of the person. Never a
# folder that cannot be of a project.
folder_of() {
	local folder home
	[[ -L "$1" ]] || return 1
	folder="$(readlink -f "$1")" || return 1
	home="$(readlink -f "$HOME")"
	[[ -f "$folder/hosts.yaml" && "$folder" != / && "$folder" != "$home" ]] || return 1
	printf '%s' "$folder"
}

find_all() {
	local data="$HOME/.local/share" settings="$HOME/.config" project folder
	# As the program does: only a whole path counts.
	[[ "${XDG_DATA_HOME:-}" != /* ]] || data="$XDG_DATA_HOME"
	[[ "${XDG_CONFIG_HOME:-}" != /* ]] || settings="$XDG_CONFIG_HOME"

	found "The program" "$program"
	found "The settings and the logins" "$settings/capiops"
	found "The history, the passwords and the list of projects" "$data/capiops"
	for project in "$data"/capiops/projects/*; do
		if folder="$(folder_of "$project")"; then
			folders+=("$folder")
			found "The history and the passwords of ${project##*/}" "$folder/.capiops"
		elif [[ -d "$project" && ! -L "$project" ]]; then
			found "All of the project ${project##*/}" "$project"
		fi
	done
	[[ "${XDG_RUNTIME_DIR:-}" != /* ]] || found "The open connections" "$XDG_RUNTIME_DIR/capiops"
	if ((EUID == 0)); then
		found "The data of the server" "$SERVER_DATA"
		found "The key of the server" "$SERVER_KEY"
	fi
}

# refuse_when_in_use: a cops that is open would write its data again.
refuse_when_in_use() {
	local process running
	[[ -z "${CAPIOPS_HOME:-}" ]] ||
		fail "CAPIOPS_HOME says that the data is in $CAPIOPS_HOME, which can have other things. Delete it yourself, and run this without that variable"
	((EUID != 0)) || [[ ! -f "$SERVER_UNIT" ]] ||
		fail "there is a server here. Take it out first: sudo $program server uninstall"
	for process in /proc/[0-9]*; do
		running="$(readlink "$process/exe" 2>/dev/null)" || continue
		[[ "${running% (deleted)}" != "$program" ]] ||
			fail "cops is running (process ${process#/proc/}). Close it first, also in your editor"
	done
}

# show_all: a table as the ones of cops.
show_all() {
	local i where width=4 place=5 shown=()
	for i in "${!names[@]}"; do
		where="$(tilde "${paths[i]}")"
		shown+=("$where")
		((${#names[i]} <= width)) || width=${#names[i]}
		((${#where} <= place)) || place=${#where}
	done

	if ! "$fancy"; then
		echo "This is deleted, for good:"
		for i in "${!names[@]}"; do
			printf '  %s%s  %s\n' "${names[i]}" "$(repeat ' ' $((width - ${#names[i]})))" "${shown[i]}"
		done
		return
	fi

	local -r side="$faint│$reset"
	local line across
	line="$(repeat ─ $((width + 2)))" across="$(repeat ─ $((place + 2)))"
	printf '%s╭%s┬%s╮%s\n' "$faint" "$line" "$across" "$reset"
	printf '%s %sWHAT%s%s %s %sWHERE%s%s %s\n' "$side" "$bold" "$reset" "$(repeat ' ' $((width - 4)))" \
		"$side" "$bold" "$reset" "$(repeat ' ' $((place - 5)))" "$side"
	printf '%s├%s┼%s┤%s\n' "$faint" "$line" "$across" "$reset"
	for i in "${!names[@]}"; do
		printf '%s %s%s %s %s%s%s%s %s\n' "$side" "${names[i]}" "$(repeat ' ' $((width - ${#names[i]})))" \
			"$side" "$faint" "${shown[i]}" "$reset" "$(repeat ' ' $((place - ${#shown[i]})))" "$side"
	done
	printf '%s╰%s┴%s╯%s\n\n' "$faint" "$line" "$across" "$reset"
}

# forget_vault: what the terminals remember of it is in the memory of the system.
forget_vault() {
	[[ -x "$program" ]] || return 0
	(cd / && "$program" vault close --context local) >/dev/null 2>&1 </dev/null || true
}

# delete_project FOLDER: only what is of a project. There can be other things, as
# the ones of Git.
delete_project() {
	local item
	for item in hosts.yaml config.yaml modules.yaml tasks templates files modules; do
		rm -rf "${1:?}/$item"
	done
	if rmdir "$1" 2>/dev/null; then
		done_line "Project deleted" "$(tilde "$1")"
	else
		done_line "Project deleted. Its folder stays, because it has other files" "$(tilde "$1")"
	fi
}

delete_server_user() {
	local account
	account="$(getent passwd capiops)" || return 0
	[[ "$account" == *":$SERVER_DATA:"* ]] || return 0
	userdel capiops
	done_line "The user of the server" "deleted"
}

purge() {
	local with_projects=false i folder places=""
	heading "removes everything from this computer"
	refuse_when_in_use
	find_all
	((${#names[@]} > 0)) || fail "there is nothing of capiops here"
	show_all

	if ! "$assume_yes"; then
		have_terminal || fail "there is no terminal to ask in. To do it without a question, add --yes"
		confirm "Delete all of this?" "It cannot be undone." "Delete" || fail "nothing was changed"
		for folder in "${folders[@]}"; do places+="${places:+, }$(tilde "$folder")"; done
		if [[ -n "$places" ]] &&
			confirm "Delete also the hosts, tasks, files and modules of your projects?" "They are in $places" "Delete"; then
			with_projects=true
		fi
	fi

	deleting=true
	forget_vault
	for i in "${!names[@]}"; do
		rm -rf "${paths[i]:?}"
		done_line "${names[i]}" "deleted"
	done
	for folder in "${folders[@]}"; do
		if "$with_projects"; then
			delete_project "$folder"
		else
			echo "Your project stays in $(tilde "$folder"), without its history and passwords."
		fi
	done
	((EUID != 0)) || delete_server_user
	printf '\nNothing else of capiops is on this computer.\n'
	warn_about_shell
}

# -------------------------------------------------------------------- Running

# clean_up: at the end, however it ends.
clean_up() {
	if [[ -n "$worker" ]]; then
		pkill -P "$worker" 2>/dev/null || true
		kill "$worker" 2>/dev/null || true
	fi
	! "$fancy" || show_cursor
	[[ -z "$tmp" ]] || rm -rf "$tmp"
}

interrupted() {
	! "$fancy" || clear_line
	! "$deleting" || fail "stopped before the end. Run it again to finish"
	fail "stopped. Nothing was changed"
}

read_options() {
	while (($# > 0)); do
		case "$1" in
		--version | --binary)
			[[ -n "${2:-}" ]] || fail "$1 needs a value"
			if [[ "$1" == --binary ]]; then
				binary="$2"
			elif [[ "$2" != latest ]]; then
				version="v${2#v}"
			fi
			shift
			;;
		--skip-signature) check_signer=false ;;
		--uninstall) action=uninstall ;;
		--purge) action=purge ;;
		-y | --yes) assume_yes=true ;;
		-h | --help) action=usage ;;
		*) fail "there is no option $1. To see them, use --help" ;;
		esac
		shift
	done
	if "$assume_yes" && [[ "$action" != purge ]]; then fail "--yes is only for --purge"; fi
}

main() {
	set_look
	read_options "$@"
	if [[ "$action" == usage ]]; then
		usage
		return
	fi
	[[ "$(uname -s)" == Linux ]] || fail "the releases of capiops are for Linux. Elsewhere, build it from the source"

	program="$HOME/.local/bin/cops"
	((EUID != 0)) || program=/usr/local/bin/cops
	trap clean_up EXIT
	trap interrupted INT TERM
	tmp="$(mktemp -d)"

	case "$action" in
	uninstall) uninstall ;;
	purge) purge ;;
	*) install_program ;;
	esac
}

main "$@"
