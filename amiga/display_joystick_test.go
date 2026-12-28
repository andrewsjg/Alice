//go:build !noebitengine

package amiga

import "testing"

func TestDpadIsLast(t *testing.T) {
	for _, c := range []struct {
		what, goos, id string
		want           bool
	}{
		{"Mac, GameController, Select but no stick buttons", "darwin", "05000000ac050000010000005f066d01", true},
		{"Mac, USB pad through IOKit", "darwin", "03000000790000000600000000000000", false},
		{"Mac, pad with no vendor number, its name instead", "darwin", "05000000506c617973746174696f6e00", false},
		{"Linux", "linux", "05000000ac050000010000005f066d01", false},
		{"iPad", "ios", "050000005e040000e0020000cf070000", true},
	} {
		if got := dpadIsLast(c.goos, c.id); got != c.want {
			t.Errorf("%s: %v, want %v", c.what, got, c.want)
		}
	}
}
