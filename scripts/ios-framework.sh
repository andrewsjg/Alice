#!/bin/sh
# Builds ios/Blitterbox.xcframework (device and simulator) from ./mobile for
# the iPad app in ios/BlitterBox, and the app's Acknowledgements.txt: the
# licences of everything linked into it. Needs Xcode and ebitenmobile:
#   go install github.com/hajimehoshi/ebiten/v2/cmd/ebitenmobile@v2.10.4
set -e
cd "$(dirname "$0")/.."
rm -rf ios/Blitterbox.xcframework
"$(go env GOPATH)/bin/ebitenmobile" bind -target ios -o ios/Blitterbox.xcframework ./mobile

# The Go modules the framework links (and ebitenmobile's own bindings),
# then Go's: each one's licence, and its NOTICE if it has one.
mods=$(GOOS=ios GOARCH=arm64 CGO_ENABLED=1 go list -deps \
	-f '{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}}{{end}}{{end}}' ./mobile | sort -u)
mobile=$(go list -m -f '{{.Path}}@{{.Version}}' github.com/ebitengine/gomobile)
{
	echo "BlitterBox is free software, made with the software below."
	echo "Their copyright notices and licences follow."
	printf '\n\n== BlitterBox\n\n'
	cat LICENSE
	printf '\n\n== AROS (the built-in ROM)\n\n'
	sed -n '/^AROS is distributed/,$p' amiga/aros/README.md
	printf '\n'
	cat amiga/aros/LICENSE
	printf '\n\n== go-m68k (BlitterBox'"'"'s CPU core, its m68k package)\n\n'
	cat m68k/LICENSE
	for m in $mods $mobile; do
		dir=$(go mod download -json "$m" | sed -n 's/^[[:space:]]*"Dir": "\(.*\)",$/\1/p')
		printf '\n\n== %s (%s)\n\n' "${m%@*}" "${m#*@}"
		cat "$dir"/LICENSE*
		for n in "$dir"/NOTICE*; do
			[ -f "$n" ] && { printf '\n'; cat "$n"; }
		done
	done
	printf '\n\n== Go (%s), and the Go fonts\n\n' "$(go env GOVERSION)"
	cat "$(go env GOROOT)/LICENSE"
} > ios/BlitterBox/Acknowledgements.txt
