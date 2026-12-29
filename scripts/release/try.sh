#!/usr/bin/env bash
# try.sh: does a download start? Unpacks it into an empty folder, starts the game
# as a player does (no flags), and then takes pictures of the menu and a battle.
#
# Usage: scripts/release/try.sh dist/Orbitfall-X.Y.Z-SYSTEM.zip PICTURES
#
# Needs OpenGL 3.3, from a graphics card or in software. On Windows without one,
# set MESA to a folder with Mesa's opengl32.dll. Writes into this computer's
# settings folder for the game, so it is meant for machines that nobody plays on.
set -euo pipefail

pack=$1
mkdir -p "$2"
pics=$(cd "$2" && pwd)
place=$(mktemp -d)
case $pack in
*-mac.zip)
	ditto -x -k "$pack" "$place"
	codesign --verify --strict --deep "$place"/*/Orbitfall.app
	game=$(echo "$place"/*/Orbitfall.app/Contents/MacOS/orbitfall)
	settings="$HOME/Library/Application Support/orbitfall"
	lipo -archs "$game"
	vtool -show-build "$game" | grep minos
	;;
*-windows.zip)
	"$SYSTEMROOT/System32/tar.exe" -xf "$(cygpath -w "$pack")" -C "$(cygpath -w "$place")"
	game=$(echo "$place"/*/Orbitfall.exe)
	settings="$(cygpath "$APPDATA")/orbitfall"
	[ -z "${MESA:-}" ] || cp "$MESA"/*.dll "$(dirname "$game")/"
	;;
*-linux.tar.gz)
	tar -xzf "$pack" -C "$place"
	game=$(echo "$place"/*/orbitfall)
	settings="${XDG_CONFIG_HOME:-$HOME/.config}/orbitfall"
	;;
esac
ls -l "$(dirname "$game")"
go version -m "$game" | grep -E 'go1|vcs.revision|vcs.modified|GOARCH' || true

# A first launch opens the main menu, times itself and then saves its settings.
rm -rf "$settings"
"$game" >"$pics/first-launch.txt" 2>&1 &
pid=$!
for _ in $(seq 150); do
	[ ! -s "$settings/settings.json" ] || break
	kill -0 $pid 2>/dev/null || break
	sleep 1
done
sleep 5
if ! kill -0 $pid 2>/dev/null; then
	echo "try.sh: the game closed by itself" >&2
	tail -40 "$pics/first-launch.txt" >&2
	exit 1
fi
kill $pid || true
wait $pid 2>/dev/null || true
grep -aE 'Renderer:|Version:|first launch' "$pics/first-launch.txt" || true
[ -s "$settings/settings.json" ] || {
	echo "try.sh: no settings after a first launch" >&2
	exit 1
}
echo "first launch: fine"

shot() { # shot NAME FLAGS...
	local out=$pics/$1.png
	shift
	"$game" -mute -look low -frames 6 "$@" -screenshot "$out" >"$out.txt" 2>&1 || { tail -40 "$out.txt" >&2; exit 1; }
	[ "$(wc -c <"$out")" -gt 100000 ] || { echo "try.sh: $out is nearly empty" >&2; exit 1; }
	echo "picture: $(basename "$out"), $(wc -c <"$out" | tr -d ' ') bytes"
}
shot menu -demo-menu main
shot battle -demo-battle
