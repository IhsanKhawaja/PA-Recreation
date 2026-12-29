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
du -h "$game"
go version -m "$game" | grep -E 'go1|vcs.revision|vcs.modified|GOARCH' || true

# Git Bash still counts a program that has ended as a process, and its kill and
# wait can then hang, so ask for the running jobs instead.
alive() { jobs -rp | grep -qx "$1"; }

stop() {
	case $pack in
	*-windows.zip) taskkill //F //PID "$(cat "/proc/$1/winpid")" >/dev/null ;;
	*) kill "$1" ;;
	esac
	for _ in $(seq 20); do
		alive "$1" || return 0
		sleep 1
	done
	echo "try.sh: the game doesn't stop" >&2
	exit 1
}

run() { # run NAME SECONDS FLAGS...: start the game and see whether it stays, until it has saved settings
	local log=$pics/$1.txt limit=$2
	shift 2
	"$game" "$@" >"$log" 2>&1 &
	local pid=$!
	for _ in $(seq "$limit"); do
		[ ! -s "$settings/settings.json" ] || break
		alive $pid || break
		sleep 1
	done
	sleep 5
	if ! alive $pid; then
		echo "try.sh: the game closed by itself" >&2
		tail -40 "$log" >&2
		exit 1
	fi
	stop $pid
	grep -aE 'Renderer:|Version:|first launch' "$log" || true
}

echo "starting it like a player ..."
# A first launch opens the main menu, times itself and then saves its settings.
# Where High is drawn in software that can take longer than anyone waits; then
# the menu has to stay up on Low, where nothing is timed.
rm -rf "$settings"
run first-launch 120
if [ -s "$settings/settings.json" ]; then
	echo "first launch: it stayed open and saved its settings"
else
	echo "first launch: it stayed open, but was too slow here to time itself"
	run low 30 -look low
	echo "on Low: it stayed open"
fi

shot() { # shot NAME FLAGS...
	local out=$pics/$1.png
	echo "drawing $1 ..."
	shift
	"$game" -mute -look low -frames 3 "$@" -screenshot "$out" >"$out.txt" 2>&1 || { tail -40 "$out.txt" >&2; exit 1; }
	[ "$(wc -c <"$out")" -gt 100000 ] || { echo "try.sh: $out is nearly empty" >&2; exit 1; }
	echo "picture: $(basename "$out"), $(wc -c <"$out" | tr -d ' ') bytes"
}
shot menu -demo-menu main
shot battle -demo-battle
