#!/bin/sh
# Builds Alice.app from a release's tag and adds it to that release on
# GitHub. The app has the native configuration screen, so this needs an Apple
# silicon Mac with Swift; the workflow makes the release itself, with the
# plain binaries, on Linux. See "Making a release" in README.md.
#
#   scripts/macos-release.sh v1.0.0        # build, sign, notarize, upload
#   scripts/macos-release.sh -n v1.0.0     # the same without the upload
#
# With a "Developer ID Application" certificate in the keychain, the app is
# signed with it and notarized, using the notarytool credentials saved as
# "alice-notary". Without one it is only signed ad hoc, and macOS blocks a
# downloaded copy until its quarantine flag is cleared.
set -e

UPLOAD=1
if [ "$1" = -n ]; then
	UPLOAD=
	shift
fi
TAG=$1
if [ $# -ne 1 ]; then
	echo "usage: scripts/macos-release.sh [-n] TAG" >&2
	exit 2
fi
if [ "$(uname -sm)" != "Darwin arm64" ]; then
	echo "Alice.app has to be built on an Apple silicon Mac" >&2
	exit 1
fi
if ! git rev-parse -q --verify "refs/tags/$TAG" >/dev/null; then
	echo "there is no tag $TAG here (git fetch --tags?)" >&2
	exit 1
fi
if [ -n "$UPLOAD" ] && ! gh release view "$TAG" >/dev/null; then
	echo "$TAG has no release on GitHub yet: wait for the workflow to make it" >&2
	exit 1
fi

ROOT=$(pwd)
VERSION=${TAG#v}
ZIP=$ROOT/dist/Alice_${VERSION}_macos_arm64_app.zip
WORK=$(mktemp -d)
trap 'git -C "$ROOT" worktree remove --force "$WORK/src" 2>/dev/null; rm -rf "$WORK"' EXIT

# The tag's own source, so that the app is exactly what was released
# whatever is in the working tree.
git worktree add --quiet --detach "$WORK/src" "refs/tags/$TAG"
cd "$WORK/src"

# Without cgo, alice doesn't depend on this Mac's version of macOS.
CGO_ENABLED=0 scripts/macos-app.sh
APP=Alice.app
if [ ! -x "$APP/Contents/MacOS/AliceLauncher" ]; then
	echo "the native configuration screen wasn't built: is Swift installed?" >&2
	exit 1
fi

# macOS wants plain numbers here, without the v or a pre-release's suffix.
for key in CFBundleShortVersionString CFBundleVersion; do
	/usr/libexec/PlistBuddy -c "Set :$key ${VERSION%%-*}" "$APP/Contents/Info.plist"
done

LICENCES=$APP/Contents/Resources/licences
mkdir -p "$LICENCES/m68k" "$LICENCES/amiga/aros"
cp LICENSE NOTICE.md "$LICENCES/"
cp m68k/LICENSE "$LICENCES/m68k/"
cp amiga/aros/LICENSE amiga/aros/README.md "$LICENCES/amiga/aros/"
scripts/third-party-licences.sh > "$LICENCES/THIRD-PARTY-LICENCES.txt"

# The inner program first, then the app around it. Notarization needs the
# hardened runtime and, with a real certificate, a secure timestamp.
IDENTITY=$(security find-identity -v -p codesigning |
	awk '/"Developer ID Application:/ { print $2; exit }')
sign() {
	if [ -n "$IDENTITY" ]; then
		codesign --force --options runtime --timestamp --sign "$IDENTITY" "$1"
	else
		codesign --force --options runtime --sign - "$1"
	fi
}
sign "$APP/Contents/MacOS/alice"
sign "$APP"
codesign --verify --deep --strict "$APP"

mkdir -p "$ROOT/dist"
rm -f "$ZIP"
if [ -n "$IDENTITY" ]; then
	ditto -c -k --keepParent "$APP" "$WORK/notarize.zip"
	xcrun notarytool submit "$WORK/notarize.zip" --keychain-profile alice-notary --wait
	# Fails if Apple turned the app down; "xcrun notarytool log" says why.
	xcrun stapler staple "$APP"
	spctl --assess --type execute --verbose "$APP"
else
	echo "warning: no Developer ID Application certificate, so the app is not notarized" >&2
fi
ditto -c -k --keepParent "$APP" "$ZIP"
echo "built $ZIP"

cd "$ROOT"
if [ -n "$UPLOAD" ]; then
	# Replaces the release's copy, if it has one.
	gh release upload "$TAG" "$ZIP" --clobber
fi
