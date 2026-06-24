#!/usr/bin/env sh
set -eu

repo_url="https://github.com/ESHAYAT102/findy.git"
binary_name="findy"
install_dir="${XDG_BIN_HOME:-${HOME}/.local/bin}"
clone_dir=""

has() {
	command -v "$1" >/dev/null 2>&1
}

cleanup() {
	if [ -n "${clone_dir:-}" ] && [ -d "$clone_dir" ]; then
		rm -rf "$clone_dir"
	fi
}

trap cleanup EXIT
trap 'cleanup; exit 130' INT
trap 'cleanup; exit 143' TERM

if ! has go; then
	echo "error: go is required to install $binary_name" >&2
	exit 1
fi

if ! has git; then
	echo "error: git is required to install $binary_name" >&2
	exit 1
fi

mkdir -p "$install_dir"

clone_dir="$(mktemp -d "${TMPDIR:-/tmp}/findy.XXXXXX")"
echo "cloning $repo_url"
git clone --depth 1 "$repo_url" "$clone_dir"

echo "building $binary_name"
(
	cd "$clone_dir"
	go build -buildvcs=false -o "$install_dir/$binary_name" .
)

chmod +x "$install_dir/$binary_name"
echo "installed $binary_name to $install_dir/$binary_name"

case ":$PATH:" in
	*":$install_dir:"*) ;;
	*)
		echo "warning: $install_dir is not in PATH"
		echo "add this to your shell profile:"
		echo "  export PATH=\"$install_dir:\$PATH\""
		;;
esac
