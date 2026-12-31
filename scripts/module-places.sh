#!/bin/sh
# Says where each archive of an official module is in GitHub: the release and the
# file, one in each line.
set -eu
# shellcheck disable=SC2016 # it is of jq, not of the shell
gh api "repos/{owner}/{repo}/releases" --paginate \
	--jq '.[] | select(.tag_name | test("^modules-[0-9]+$")) | .tag_name as $r | .assets[] | "\($r) \(.name)"'
