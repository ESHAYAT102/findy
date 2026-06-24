#!/usr/bin/env sh
set -eu

binary_name="findy"
install_dir="${XDG_BIN_HOME:-${HOME}/.local/bin}"

usage() {
	echo "usage: uninstall.sh"
	echo
	echo "Removes $install_dir/$binary_name."
}

while [ "$#" -gt 0 ]; do
	case "$1" in
		-h | --help)
			usage
			exit 0
			;;
		*)
			echo "error: unknown option: $1" >&2
			usage >&2
			exit 1
			;;
	esac
	shift
done

path="$install_dir/$binary_name"
if [ -e "$path" ]; then
	rm -f "$path"
	echo "removed $binary_name from $path"
else
	echo "$binary_name was not found at $path"
fi
