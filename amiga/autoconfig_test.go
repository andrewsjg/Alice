package amiga

import (
	"os"
	"path/filepath"
	"testing"
)

// A Kickstart that doesn't know Zorro III reads only $E80000. The hard disk
// controller must answer there though Zorro III boards are fitted, or the
// machine won't boot from it.
func TestZorro3DoesNotHideHardDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.hdf")
	os.WriteFile(path, make([]byte, 1<<20), 0o644)
	a := createTestAmiga(t)
	for _, err := range []error{
		a.SetCPU("68040", 0),
		a.EnableMotherboard("a4000", 0),
		a.EnableZorro3RAM(16),
		a.EnableRTG(16),
		a.AttachHardfile(path, false),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	var b [1]byte
	a.Mapper.Read(AutoconfigBase, b[:])
	if want := a.HardDisk.configByte(0) & 0xF0; b[0] != want {
		t.Errorf("$E80000 reads $%02X, want the hard disk controller's $%02X", b[0], want)
	}
}
