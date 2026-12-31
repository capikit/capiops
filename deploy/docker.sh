# Gives this terminal the command cops, with Docker and without installing it:
#
#   source <(curl -fsSL https://raw.githubusercontent.com/capikit/capiops/main/deploy/docker.sh)
#
# It is only a function, for bash and zsh, that is gone when the terminal closes.
# To keep it, copy the function to the end of your ~/.zshrc or ~/.bashrc.
# What each part does: docs/en/interfaces/docker.md
# shellcheck shell=bash

cops() {
	local tty=(-i) ssh=()
	# A question needs a terminal, and a pipe cannot have one.
	if [ -t 0 ] && [ -t 1 ]; then tty=(-it); fi
	if [ -d "$HOME/.ssh" ]; then ssh=(--mount "type=bind,src=$HOME/.ssh,dst=/data/.ssh,readonly"); fi
	# TERM and COLORTERM say which colors this terminal has.
	# Without the entrypoint said here, cops alone would start a server.
	docker run --rm --entrypoint cops "${tty[@]}" -e TERM -e COLORTERM --network host \
		-v capiops-cli:/data "${ssh[@]}" \
		-v "$PWD:$PWD" -w "$PWD" \
		ghcr.io/capikit/capiops:latest "$@"
}

if ! command -v docker >/dev/null; then
	echo "error: this needs Docker, and it was not found" >&2
elif [ "$(id -u)" != 1000 ]; then
	echo "warning: the image works as the user number 1000, and you are the number $(id -u): it may not be able to write in your directories" >&2
else
	echo "cops is ready in this terminal, with Docker. Try it: cops version"
fi
