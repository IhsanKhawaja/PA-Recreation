#!/bin/sh
# macapp.sh: build ./cmd/game into dist/Orbitfall.app, sign it ad hoc and
# install it into ~/Applications so macOS lists it as an app.
#
# Usage: scripts/macapp.sh [--no-install] [--universal] [--version X.Y.Z]
#
#   --no-install  only build dist/Orbitfall.app
#   --universal   for Apple silicon and Intel Macs in one, not only for this Mac
#   --version     the version of a release (default: 0.1.<commit count>)
#
# Uses only Go and the tools that ship with macOS (plutil, codesign, ditto).
# The app reads settings from the same place as `go run ./cmd/game`
# (~/Library/Application Support/orbitfall/settings.json); nothing in the
# game depends on the working directory, which is / when launched from Finder.
set -eu

APP_NAME=Orbitfall
BUNDLE_ID=io.github.ihsankhawaja.orbitfall
EXEC_NAME=orbitfall
MIN_MACOS=13.0 # what Go 1.27 needs

install=1
universal=0
short_version=
while [ $# -gt 0 ]; do
	case "$1" in
	--no-install) install=0 ;;
	--universal) universal=1 ;;
	--version)
		short_version=${2:?--version needs a number like 1.2.3}
		shift
		;;
	-h | --help)
		sed -n '2,14p' "$0" | sed 's/^# \{0,1\}//'
		exit 0
		;;
	*)
		echo "macapp.sh: unknown argument: $1" >&2
		exit 2
		;;
	esac
	shift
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
short_version=${short_version:-0.1.$count}

app="dist/$APP_NAME.app"
contents="$app/Contents"

echo "building $app ($short_version, $commit)"
rm -rf "$app"
mkdir -p "$contents/MacOS" "$contents/Resources"

# raylib needs cgo. Without a target clang would build for this Mac's macOS and up.
export CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=$MIN_MACOS
if [ "$universal" = 1 ]; then
	for pair in arm64:arm64 amd64:x86_64; do
		GOARCH=${pair%:*} CC="clang -arch ${pair#*:}" go build -trimpath -ldflags "-s -w" -o "$contents/MacOS/$EXEC_NAME.${pair%:*}" ./cmd/game
	done
	lipo -create -output "$contents/MacOS/$EXEC_NAME" "$contents/MacOS/$EXEC_NAME.arm64" "$contents/MacOS/$EXEC_NAME.amd64"
	rm "$contents/MacOS/$EXEC_NAME.arm64" "$contents/MacOS/$EXEC_NAME.amd64"
else
	go build -trimpath -o "$contents/MacOS/$EXEC_NAME" ./cmd/game
fi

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

# Ad hoc signature: this Mac opens the app at once. On other Macs people have to
# allow it first, because Apple has not checked it (scripts/release/start-mac.txt).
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
