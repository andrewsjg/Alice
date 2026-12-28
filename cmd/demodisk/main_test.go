package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/andrewsjg/alice/amiga"
)

// The disk boots on the built-in AROS ROM, on the A500 Alice starts with,
// and drawing with the mouse and the joystick inks the canvas. With
// DEMODISK_SHOTS naming a folder, the screen is saved there.
func TestDiskBoots(t *testing.T) {
	disk, err := makeDisk()
	if err != nil {
		t.Fatal(err)
	}
	rom, err := amiga.LoadROM("")
	if err != nil {
		t.Fatal(err)
	}
	a, err := amiga.New(rom, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.ConfigureMemory(0, 2048); err != nil { // the app's default
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "test.adf")
	if err := os.WriteFile(path, disk, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.LoadDisk(path); err != nil {
		t.Fatal(err)
	}
	a.Video.DisplayActive = true
	if err := a.Reset(); err != nil {
		t.Fatal(err)
	}
	frames := func(n int) {
		t.Helper()
		for range n {
			if err := a.RunFrame(); err != nil {
				t.Fatal(err)
			}
		}
	}
	screen := func() string { return string(a.Video.Pixels) }
	shot := func(name string) {
		dir := os.Getenv("DEMODISK_SHOTS")
		if dir == "" {
			return
		}
		img := image.NewRGBA(image.Rect(0, 0, a.Video.Width, a.Video.Height))
		copy(img.Pix, a.Video.Pixels)
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}
	const bplcon0 = planes<<12 | 0x200
	for n := 0; a.Custom.ReadReg16(0x100) != bplcon0; n++ {
		if n == 3000 {
			shot("stuck")
			t.Fatalf("not started after a minute (PC $%08X)", a.CPU.PC)
		}
		frames(1)
	}
	frames(10)
	shot("start")
	before := screen()
	frames(5)
	if screen() != before {
		t.Error("the screen changes with nothing touched")
	}
	a.Mouse.LeftButton = true
	for range 20 {
		a.Mouse.Move(4, -2)
		frames(1)
	}
	a.Mouse.LeftButton = false
	for range 20 {
		a.Mouse.Move(-4, 2) // the pointer back where it was
		frames(1)
	}
	frames(3)
	shot("drawn")
	if screen() == before {
		t.Error("the mouse drew nothing")
	}

	a.Mouse.RightButton = true
	frames(3)
	a.Mouse.RightButton = false
	frames(3)
	if screen() != before {
		t.Error("the right button left something of the drawing")
	}

	a.Keyboard.EnqueueKey(0x20, true) // A
	frames(3)
	if n := a.Custom.ReadReg16(0x0A6); n == 252 || n == 0 {
		t.Errorf("a key left the note's period at %d", n)
	}
}
