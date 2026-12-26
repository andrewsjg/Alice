#!/bin/sh
# Builds Alice.app: the alice binary in a macOS application bundle with
# its icon (icons/macOS), so it shows in Finder and the Dock and can be put in
# /Applications. Run from the repository root; the app lands in the root.
#
# With Swift (Xcode or its command-line tools) the app opens on the native
# SwiftUI configuration screen in macos/, which starts alice beside it;
# without, or with ALICE_NO_SWIFTUI=1, alice itself is the app and
# shows its own.
#
#   scripts/macos-app.sh
set -e
APP=Alice.app
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

go build -o "$WORK/alice" ./cmd/alice
EXE=alice
MINOS=11.0
if [ -z "$ALICE_NO_SWIFTUI" ] && command -v swift >/dev/null 2>&1; then
	swift build -c release --package-path macos
	cp "$(swift build -c release --package-path macos --show-bin-path)/AliceLauncher" "$WORK/"
	EXE=AliceLauncher
	MINOS=14.0
fi

rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
cp "$WORK/alice" "$APP/Contents/MacOS/alice"
if [ "$EXE" = AliceLauncher ]; then
	cp "$WORK/AliceLauncher" "$APP/Contents/MacOS/AliceLauncher"
	cp ios/Alice/Assets.xcassets/Logo.imageset/logo-*.svg "$APP/Contents/Resources/"
fi
cp icons/macOS/Alice.icns "$APP/Contents/Resources/Alice.icns"
VERSION=$(git describe --tags --always 2>/dev/null || echo dev)
cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key><string>Alice</string>
	<key>CFBundleDisplayName</key><string>Alice</string>
	<key>CFBundleIdentifier</key><string>com.github.andrewsjg.alice</string>
	<key>CFBundleExecutable</key><string>$EXE</string>
	<key>CFBundleIconFile</key><string>Alice</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleShortVersionString</key><string>$VERSION</string>
	<key>CFBundleVersion</key><string>$VERSION</string>
	<key>NSHighResolutionCapable</key><true/>
	<key>LSMinimumSystemVersion</key><string>$MINOS</string>
</dict>
</plist>
PLIST
echo "built $APP"
