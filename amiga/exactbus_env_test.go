package amiga

import "os"

// ALICE_EXACTBUS=0 runs the tests with the chip bus forecast instead of
// exact timing.
func init() {
	if os.Getenv("ALICE_EXACTBUS") == "0" {
		defaultExactBus = false
	}
}
