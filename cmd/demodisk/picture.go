package main

import (
	"image"
	"image/color"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// The picture's colours. The Copper changes the sky's and the ink's down
// the screen.
const (
	skyColour = iota
	textColour
	dimColour
	redColour
	yellowColour
	greenColour
	canvasColour
	inkColour = 8 + canvasColour // the ink plane over the canvas
)

var palette = [16][3]float64{
	textColour:   {1, 1, 0.93},
	dimColour:    {0.6, 0.67, 0.8},
	redColour:    {1, 0.27, 0.2},
	yellowColour: {1, 0.8, 0.13},
	greenColour:  {0.27, 0.87, 0.27},
	canvasColour: {0, 0, 0.07},
}

func rgb4(c [3]float64) int {
	v := 0
	for _, x := range c {
		v = v<<4 | int(max(0, min(1, x))*15+0.5)
	}
	return v
}

// sky is the background's colour at line y: night blue, lighter below.
func sky(y int) [3]float64 {
	t := float64(y) / height
	return [3]float64{0.05 + 0.3*t, 0.05 + 0.12*t, 0.25 + 0.3*t}
}

// rainbow is the ink's colour at line y.
func rainbow(y int) [3]float64 {
	h := 6 * float64(y-canvasY0) / (canvasY1 - canvasY0)
	ch := func(at float64) float64 {
		d := h - at
		for d > 3 {
			d -= 6
		}
		for d < -3 {
			d += 6
		}
		return 0.2 + max(0, min(1, 2-max(d, -d)))
	}
	return [3]float64{ch(0), ch(2), ch(4)}
}

func drawPicture() *image.Paletted {
	pal := make(color.Palette, 16)
	for i := range pal {
		pal[i] = color.Gray{Y: uint8(i)} // the index is what counts
	}
	img := image.NewPaletted(image.Rect(0, 0, width, height), pal)

	drawLogo(img, 14, 6)
	text(img, 146, 20, textColour, "ALICE TEST DISK")
	text(img, 146, 38, dimColour, "Mouse: draw in the box")
	text(img, 146, 51, dimColour, "Right button: wipe it")
	text(img, 146, 64, dimColour, "Joystick: move the star")

	fill(img, image.Rect(canvasX0-2, canvasY0-2, canvasX1+2, canvasY1+2), dimColour)
	fill(img, image.Rect(canvasX0, canvasY0, canvasX1, canvasY1), canvasColour)
	drawDrive(img, driveX0, false, "DF0")
	drawDrive(img, width-driveX0-driveWidth, true, "DF1")
	// The middle is left clear: the iPad's handle for its controls is there.
	text(img, 14, 238, dimColour, "Fire: dress & draw")
	text(img, 194, 238, dimColour, "Keys: play notes")

	// The statistics, dashes until the program has measured them.
	text(img, 14, statBase, dimColour, "CPU")
	text(img, 8*cpuCell+8, statBase, dimColour, "%")
	text(img, 75, statBase, dimColour, "peak")
	text(img, 8*peakCell+8, statBase, dimColour, "%")
	text(img, 194, statBase, dimColour, "FPS")
	for _, cell := range []int{cpuCell, peakCell, fpsCell} {
		text(img, 8*cell, statBase, textColour, "-")
	}
	return img
}

// The statistics' numbers are in cells a byte wide, in the first bitplane
// alone, which is textColour. Each has three, of which these are the last.
const (
	statBase    = 251 // their baseline
	glyphAscent = 11
	glyphHeight = 13

	cpuCell, peakCell, fpsCell = 7, 15, 30
)

// statOffset is where a cell's top is in the picture's first bitplane.
func statOffset(cell int) int { return (statBase-glyphAscent)*width/8 + cell }

// digitGlyphs is the digits 0 to 9 and a blank, a byte to each row.
func digitGlyphs() []byte {
	var out []byte
	for _, c := range "0123456789 " {
		img := image.NewPaletted(image.Rect(0, 0, 8, glyphHeight), color.Palette{color.Gray{Y: 0}, color.Gray{Y: textColour}})
		text(img, 0, glyphAscent, textColour, string(c))
		for y := range glyphHeight {
			var row byte
			for x := range 8 {
				row = row<<1 | img.ColorIndexAt(x, y)
			}
			out = append(out, row)
		}
	}
	return out
}

// The drives stand on the canvas's frame, at its ends.
const (
	driveX0     = canvasX0 - 2
	driveWidth  = 30
	driveHeight = 28
	driveFront  = 5 // the width of its front, seen from the side
)

// drawDrive draws a floppy drive with its front to the right, or if mirrored
// to the left, and its slot where Alice holds the disk out.
func drawDrive(img *image.Paletted, x0 int, mirrored bool, name string) {
	bottom := canvasY0 - 2
	top := bottom - driveHeight
	box := func(x, y, w, h int, c uint8) { // x from the drive's back
		if mirrored {
			x = driveWidth - x - w
		}
		fill(img, image.Rect(x0+x, y, x0+x+w, y+h), c)
	}
	const front = driveWidth - driveFront
	box(0, top, driveWidth, driveHeight, textColour)
	box(0, bottom-2, driveWidth, 2, dimColour)
	box(front-1, top, 1, driveHeight, dimColour)
	slot := bottom - aliceHeight + flatDiskRow
	box(front, slot, driveFront, len(flatDisk), canvasColour)
	box(front+1, slot+len(flatDisk)+5, 3, 2, greenColour) // its light
	x := x0 + 1
	if mirrored {
		x += driveFront + 1
	}
	text(img, x, top+17, canvasColour, name)
}

func fill(img *image.Paletted, r image.Rectangle, c uint8) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.SetColorIndex(x, y, c)
		}
	}
}

func text(img *image.Paletted, x, y int, c uint8, s string) {
	d := font.Drawer{Dst: img, Src: image.NewUniform(color.Gray{Y: c}), Face: basicfont.Face7x13, Dot: fixed.P(x, y)}
	d.DrawString(s)
}

// drawLogo draws Alice's A and its three lights, 110 by 58 pixels, from
// the shapes of the app's logo (icons/Logo).
func drawLogo(img *image.Paletted, x0, y0 int) {
	const scale = 904.0 / 110
	for y := 0; y < 58; y++ {
		for x := 0; x < 110; x++ {
			px, py := 60+(float64(x)+0.5)*scale, 266+(float64(y)+0.5)*scale
			if inside(logoA, px, py) {
				img.SetColorIndex(x0+x, y0+y, textColour)
			}
			for i, c := range []uint8{redColour, yellowColour, greenColour} {
				top := 292 + 163*float64(i)
				if px >= 582 && px < 958 && py >= top && py < top+114 {
					img.SetColorIndex(x0+x, y0+y, c)
				}
				if px >= 604 && px < 936 && py >= top+22 && py < top+42 {
					img.SetColorIndex(x0+x, y0+y, textColour)
				}
			}
		}
	}
}

// inside says if the point is in the polygons, by the even-odd rule.
func inside(polys [][][2]float64, x, y float64) bool {
	in := false
	for _, p := range polys {
		for i := range p {
			a, b := p[i], p[(i+1)%len(p)]
			if (a[1] > y) != (b[1] > y) && x < a[0]+(y-a[1])/(b[1]-a[1])*(b[0]-a[0]) {
				in = !in
			}
		}
	}
	return in
}

// planar is the picture as bitplanes, the ink's empty.
func planar(img *image.Paletted) []byte {
	out := make([]byte, planes*planeBytes)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := img.ColorIndexAt(x, y)
			for p := 0; p < planes; p++ {
				if c>>p&1 != 0 {
					out[p*planeBytes+y*width/8+x/8] |= 0x80 >> (x % 8)
				}
			}
		}
	}
	return out
}
