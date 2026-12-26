//go:build !noebitengine

package launch

import (
	"os"
	"testing"
)

// The Mac's pasteboard: text set comes back, and the change count moves.
// It changes the real clipboard, so it only runs with ALICE_PASTEBOARD.
func TestMacClipboard(t *testing.T) {
	if os.Getenv("ALICE_PASTEBOARD") == "" {
		t.Skip("set ALICE_PASTEBOARD to use the real clipboard")
	}
	c := hostClipboard()
	before, _ := c.Text()
	defer c.SetText(before)
	n := c.ChangeCount()
	c.SetText("Alice café ✓")
	if got, ok := c.Text(); !ok || got != "Alice café ✓" {
		t.Errorf("read back %q, %v", got, ok)
	}
	if c.ChangeCount() == n {
		t.Error("the change count didn't move")
	}
}
