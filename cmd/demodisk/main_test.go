package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/andrewsjg/alice/amiga"
)

// Alice has the disk from the drive on the right to the one on the left, and
// not on her way back.
func TestAliceCarriesDisk(t *testing.T) {
	frames := aliceFrames()
	disk := func(pose int) int { // the pixels of its case, label and shutter
		n := 0
		for _, r := range frames[pose] {
			n += bytes.Count(r[:], []byte("c"))
		}
		return n
	}
	const shoes = 2 // their shine is the case's colour
	for n := range 4 {
		if disk(n) <= shoes {
			t.Errorf("walking left, pose %d has no disk", n)
		}
		if disk(walkRight+n) > shoes {
			t.Errorf("walking right, pose %d has a disk", n)
		}
	}
	left, right := turnsLeft(), turnsRight()
	if len(left)*turnTicks != turnTime || len(right)*turnTicks != turnTime {
		t.Errorf("turns of %d and %d poses don't take turnTime", len(left), len(right))
	}
	if last := left[len(left)-1]; disk(last) <= shoes {
		t.Error("she turns from the right drive without the disk")
	}
	if last := right[len(right)-1]; disk(last) > shoes {
		t.Error("she turns from the left drive with the disk")
	}
	if len(frames) != reachRight+len(reaches) {
		t.Errorf("%d poses, want %d", len(frames), reachRight+len(reaches))
	}
}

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
	a.EnableClock()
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
	// Alice walks above the canvas's frame, the statistics change below
	// it, and the rest is still.
	frameTop := a.Video.Width * 4 * (a.Video.Height * (canvasY0 - 2) / height)
	statsTop := a.Video.Width * 4 * (a.Video.Height * (statBase - glyphAscent) / height)
	screen := func() string { return string(a.Video.Pixels[frameTop:statsTop]) }
	above := func() string { return string(a.Video.Pixels[:frameTop]) }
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
	// stat reads a number off the screen, or -1 for a dash.
	glyphs := digitGlyphs()
	stat := func(cell int) int {
		t.Helper()
		sx, sy := a.Video.Width/width, a.Video.Height/height
		n := 0
		for c := cell - 2; c <= cell; c++ {
			got := make([]byte, glyphHeight)
			for y := range got {
				for x := range 8 {
					at := ((statBase-glyphAscent+y)*sy*a.Video.Width + (8*c+x)*sx) * 4
					got[y] <<= 1
					if a.Video.Pixels[at] > 0xC0 { // textColour's red; the sky's is dark
						got[y] |= 1
					}
				}
			}
			d := 0
			for d <= 10 && !bytes.Equal(got, glyphs[d*glyphHeight:][:glyphHeight]) {
				d++
			}
			if d > 10 {
				return -1
			}
			if d < 10 { // not a blank
				n = n*10 + d
			}
		}
		return n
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

	// The joystick moves the star; Fire draws, and changes Alice's dress.
	a.Joystick.Left = true
	frames(20)
	a.Joystick.Left = false
	frames(3)
	if screen() == before {
		t.Error("the joystick didn't move the star")
	}
	for i, d := range [][2]int{aliceDresses[1], aliceDresses[2], aliceDresses[0]} {
		a.Joystick.Fire = true
		frames(5)
		a.Joystick.Fire = false
		frames(3)
		shot("dress" + string(rune('1'+i)))
		for n, want := range d {
			if got := int(a.Custom.ReadReg16(0x1B6 + 2*n)); got != want {
				t.Errorf("press %d: her dress is $%03X, want $%03X", i+1, got, want)
			}
		}
	}

	// She walks there and back, never still for long.
	for i := range 120 {
		was := above()
		frames(12)
		if above() == was {
			t.Fatalf("Alice stopped after %d frames", i*12)
		}
		if i < 12 || i%10 == 0 {
			shot(fmt.Sprintf("walk%03d", i))
		}
	}

	// The statistics: wiping keeps the CPU busier than waiting does, and
	// the frames are counted by the host's time.
	frames(2 * statFrames)
	idle, idlePeak := stat(cpuCell), stat(peakCell)
	if idle < 0 || idle > 20 || idlePeak < idle {
		t.Errorf("with nothing to do, the CPU's load is %d%%, peak %d%%", idle, idlePeak)
	}
	t.Logf("idle: CPU %d%%, peak %d%%", idle, idlePeak)
	a.Mouse.RightButton = true
	frames(2 * statFrames)
	a.Mouse.RightButton = false
	shot("busy")
	if busy, peak := stat(cpuCell), stat(peakCell); busy <= idle || peak < busy || peak > 100 {
		t.Errorf("wiping, the CPU's load is %d%%, peak %d%%, and was %d%%", busy, peak, idle)
	}
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for range 125 {
		<-tick.C
		frames(1)
	}
	shot("paced")
	// Only a ceiling is sure: a busy host may not keep up.
	if fps := stat(fpsCell); fps < 1 || fps > 55 {
		t.Errorf("at 50 frames a second, it shows %d", fps)
	}

	a.Keyboard.EnqueueKey(0x20, true) // A
	frames(3)
	if n := a.Custom.ReadReg16(0x0A6); n == 252 || n == 0 {
		t.Errorf("a key left the note's period at %d", n)
	}
}
