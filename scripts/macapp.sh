#!/bin/sh
# macapp.sh: build ./cmd/game into dist/Orbitfall.app, sign it ad hoc and
# install it into ~/Applications so macOS lists it as an app.
#
# Usage: scripts/macapp.sh [--no-install]
#
# Uses only Go and the tools that ship with macOS (plutil, codesign, ditto).
# The app reads settings from the same place as `go run ./cmd/game`
# (~/Library/Application Support/orbitfall/settings.json); nothing in the
# game depends on the working directory, which is / when launched from Finder.
set -eu

APP_NAME=Orbitfall
BUNDLE_ID=io.github.ihsankhawaja.orbitfall
EXEC_NAME=orbitfall
MIN_MACOS=12.0

install=1
for arg in "$@"; do
	case "$arg" in
	--no-install) install=0 ;;
	-h | --help)
		sed -n '2,10p' "$0" | sed 's/^# \{0,1\}//'
		exit 0
		;;
	*)
		echo "macapp.sh: unknown argument: $arg" >&2
		exit 2
		;;
	esac
done

if [ "$(uname -s)" != Darwin ]; then
	echo "macapp.sh: macOS only" >&2
	exit 1
fi

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

# Version: the latest commit's short hash and date, marked when the tree has
# uncommitted changes. CFBundleVersion must be numbers and dots, so it uses
# the commit count.
commit=$(git rev-parse --short HEAD 2>/dev/null || echo unknown)
count=$(git rev-list --count HEAD 2>/dev/null || echo 0)
if [ -n "$(git status --porcelain 2>/dev/null)" ]; then
	commit="$commit-dirty"
fi
short_version="0.1.$count"

app="dist/$APP_NAME.app"
contents="$app/Contents"

echo "building $app ($short_version, $commit)"
rm -rf "$app"
mkdir -p "$contents/MacOS" "$contents/Resources"

# Native arch only (raylib needs cgo; cross-arch builds need extra setup).
CGO_ENABLED=1 go build -trimpath -o "$contents/MacOS/$EXEC_NAME" ./cmd/game

go run ./cmd/appicon "$contents/Resources/$APP_NAME.icns"

plist="$contents/Info.plist"
cat >"$plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key>
	<string>$APP_NAME</string>
	<key>CFBundleDisplayName</key>
	<string>$APP_NAME</string>
	<key>CFBundleIdentifier</key>
	<string>$BUNDLE_ID</string>
	<key>CFBundleExecutable</key>
	<string>$EXEC_NAME</string>
	<key>CFBundleIconFile</key>
	<string>$APP_NAME</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleShortVersionString</key>
	<string>$short_version</string>
	<key>CFBundleVersion</key>
	<string>$count</string>
	<key>CFBundleInfoDictionaryVersion</key>
	<string>6.0</string>
	<key>CFBundleDevelopmentRegion</key>
	<string>en</string>
	<key>OrbitfallCommit</key>
	<string>$commit</string>
	<key>NSLocalNetworkUsageDescription</key>
	<string>Orbitfall connects to the games of the people you play with, also in your own network.</string>
	<key>NSAppSleepDisabled</key>
	<true/>
	<key>LSApplicationCategoryType</key>
	<string>public.app-category.strategy-games</string>
	<key>LSMinimumSystemVersion</key>
	<string>$MIN_MACOS</string>
	<key>NSHighResolutionCapable</key>
	<true/>
	<key>NSSupportsAutomaticGraphicsSwitching</key>
	<true/>
</dict>
</plist>
EOF
plutil -lint "$plist" >/dev/null
printf 'APPL????' >"$contents/PkgInfo"

# Ad hoc signature: fine for running on this Mac, not for distribution.
codesign --force --sign - --timestamp=none "$app"
codesign --verify --strict "$app"
echo "signed $app (ad hoc)"

if [ "$install" = 1 ]; then
	dest="$HOME/Applications/$APP_NAME.app"
	mkdir -p "$HOME/Applications"
	rm -rf "$dest"
	ditto "$app" "$dest"
	# Tell Launch Services about the new copy so Spotlight and `open` find it.
	lsregister=/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister
	if [ -x "$lsregister" ]; then
		"$lsregister" -f "$dest" || true
	fi
	echo "installed $dest"
	echo "open it with: open \"$dest\""
fi
