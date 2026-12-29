#!/bin/sh
# Prints the licences of everything compiled into the released binaries:
# Go itself, and each module that ./cmd/alice uses on any released system.
# Most of them ask for their text to come with a binary. GoReleaser runs
# this (.goreleaser.yaml) and puts the result in the archives.
#
#   scripts/third-party-licences.sh > THIRD-PARTY-LICENCES.txt
set -e

LIST=$(mktemp)
trap 'rm -f "$LIST"' EXIT

# Each package's module, with the module's folder and the package's own, as
# code taken from elsewhere can keep its licence beside it. Alice's own
# licences are in the archives as they are.
for os in darwin linux windows; do
	GOOS=$os GOARCH=arm64 go list -deps -f \
		'{{$d := .Dir}}{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}	{{.Dir}}
{{.Path}} {{.Version}}	{{$d}}{{end}}{{end}}' ./cmd/alice >> "$LIST"
done

echo "Alice's binaries include the following software."
printf '\n\n==== Go standard library and runtime (%s)\n\n' "$(go env GOVERSION)"
cat "$(go env GOROOT)/LICENSE"

sort -u "$LIST" | while IFS='	' read -r module dir; do
	[ -n "$dir" ] || continue
	for f in "$dir"/LICENSE* "$dir"/COPYING* "$dir"/NOTICE* "$dir"/PATENTS*; do
		[ -f "$f" ] || continue
		printf '\n\n==== %s: %s\n\n' "$module" "$(basename "$f")"
		cat "$f"
	done
done
