package amiga

import "testing"

// The built-in AROS boots, its extended ROM at $E00000, to its boot
// screen (the AROS logo, waiting for a disk) on an A1200 with fast RAM.
func TestAROSBoots(t *testing.T) {
	rom, _ := LoadROM("")
	a, err := New(rom, nil)
	if err != nil {
		t.Fatal(err)
	}
	a.SetCPU("68020", 0)
	a.SetChipset("aga")
	a.SetChipRAM(2048)
	a.ConfigureMemory(0, 8192)
	a.Video.DisplayActive = true
	if err := a.Reset(); err != nil {
		t.Fatal(err)
	}
	ext := make([]byte, 8)
	a.Mapper.Read(ExtROMBase+0x18, ext)
	if string(ext) != "AROS EXT" {
		t.Fatalf("$E00018 holds %q, want AROS's extended ROM", ext)
	}
	m := &whdMachine{a: a}
	m.frames(1500) // 30 seconds
	colours := map[[3]byte]bool{}
	for i := 0; i+3 < len(a.Video.Pixels); i += 4 {
		colours[[3]byte(a.Video.Pixels[i:i+3])] = true
	}
	if len(colours) < 8 {
		t.Errorf("%d colours on the screen after 30 s, want AROS's logo", len(colours))
	}
}
