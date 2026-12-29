#!/usr/bin/env bash
# release.sh: build the download for the system this runs on, into dist/.
#
# Usage: scripts/release.sh X.Y.Z
#
#   on a Mac    dist/Orbitfall-X.Y.Z-mac.zip      Apple silicon and Intel in one app
#   on Windows  dist/Orbitfall-X.Y.Z-windows.zip  64-bit; run it in Git Bash, needs MinGW-w64's gcc
#   on Linux    dist/Orbitfall-X.Y.Z-linux.tar.gz 64-bit Intel/AMD
#
# .github/workflows/release.yml runs it on GitHub's machines, tries each
# download there and puts them on a draft release. Each download holds the game,
# how to start it, and the licenses of what is built into it.
set -euo pipefail

version=${1:?usage: scripts/release.sh X.Y.Z}
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || {
	echo "release.sh: a version looks like 1.2.3, not $version" >&2
	exit 2
}
cd "$(dirname "$0")/.."

case "$(uname -s)" in
Darwin) system=mac ;;
Linux) system=linux ;;
MINGW* | MSYS*) system=windows ;;
*)
	echo "release.sh: no download for $(uname -s)" >&2
	exit 1
	;;
esac

name=Orbitfall-$version-$system
out=dist/$name
rm -rf "dist/$name"
mkdir -p "$out"

# The commit is in every binary by itself (go version -m), so nothing is stamped in.
case $system in
mac)
	scripts/macapp.sh --no-install --universal --version "$version"
	ditto dist/Orbitfall.app "$out/Orbitfall.app"
	;;
windows)
	# windowsgui: no console window beside the game. static: only DLLs that Windows has.
	CGO_ENABLED=1 GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui -extldflags=-static" -o "$out/Orbitfall.exe" ./cmd/game
	;;
linux)
	CGO_ENABLED=1 GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o "$out/orbitfall" ./cmd/game
	;;
esac

# How to start it, and the licenses: Go's, those of the modules in the game, those
# in raylib's C code, those of the fonts and those of the sounds.
sed "s/@VERSION@/$version/g" "scripts/release/start-$system.txt" >"$out/How to start.txt"
raylib=$(go list -m -f '{{.Version}}' github.com/gen2brain/raylib-go/raylib)
grep -qF "raylib-go $raylib " scripts/release/raylib-licenses.txt || {
	echo "release.sh: scripts/release/raylib-licenses.txt is not for raylib-go $raylib" >&2
	exit 1
}
{
	echo "Orbitfall is built with the work of other people. Their licenses:"
	section() { printf '\n%s\n%s\n\n' "==============================================================================" "$1"; }
	section "Go"
	cat "$(go env GOROOT)/LICENSE"
	go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}|{{.Dir}}{{end}}{{end}}' ./cmd/game | sort -u | sed '/^$/d' |
		while IFS='|' read -r module dir; do
			section "$module"
			find "$dir" -maxdepth 1 -type f -name 'LICENSE*' -exec cat {} +
		done
	section "$(head -1 scripts/release/raylib-licenses.txt)"
	tail -n +9 scripts/release/raylib-licenses.txt
	for f in internal/client/fonts/OFL-*.txt; do
		section "The font $(basename "$f" .txt | sed 's/^OFL-//')"
		cat "$f"
	done
	section "The sounds and the music"
	cat internal/client/sounds/SOURCES.md
} >"$out/Licenses.txt"

if [ $system = windows ]; then # Notepad on older systems shows bare line feeds as one line
	sed -i 's/\r*$/\r/' "$out/How to start.txt" "$out/Licenses.txt"
fi

cd dist
case $system in
mac) rm -f "$name.zip" && ditto -c -k --keepParent "$name" "$name.zip" ;;
windows) rm -f "$name.zip" && "$SYSTEMROOT/System32/tar.exe" -a -cf "$name.zip" "$name" ;;
linux) tar -czf "$name.tar.gz" --owner=0 --group=0 "$name" ;;
esac
ls -l "$name".*
