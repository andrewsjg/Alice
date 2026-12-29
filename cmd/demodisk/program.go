package main

import "slices"

// The program on the disk. It takes the machine over: a Copper list, four
// bitplanes, six sprites, one of Paula's channels, and the mouse, joystick
// and keyboard read from the hardware. A5 is the custom chips throughout.

const (
	width, height = 320, 256
	planeBytes    = width / 8 * height
	planes        = 4 // the last is the ink, drawn on the running Amiga

	// The canvas, where ink goes: the pixels inside its frame.
	canvasX0, canvasY0, canvasX1, canvasY1 = 12, 120, 308, 224

	firstLine  = 0x2C // the raster line of the picture's top
	frameLines = 312  // in a PAL frame
	statFrames = 50   // the CPU's load is over this many
)

// bootCode loads the size bytes after the boot block into chip RAM and
// jumps to them. Kickstart calls it with ExecBase in A6 and the disk's
// open trackdisk request in A1.
func bootCode(size int) ([]byte, error) {
	a := newAsm()
	a.w(0x2649) // move.l a1,a3
	a.w(0x203C) // move.l #size,d0
	a.l(size)
	a.w(0x7202)       // moveq #MEMF_CHIP,d1
	a.w(0x4EAE, -198) // jsr AllocMem(a6)
	a.w(0x2840)       // move.l d0,a4
	a.w(0x4A80)       // tst.l d0
	a.ref("fail", 0x6700)
	a.w(0x224B)                // move.l a3,a1
	a.w(0x337C, 2, 28)         // move.w #CMD_READ,io_Command(a1)
	a.w(0x237C)                // move.l #size,io_Length(a1)
	a.l(size)                  //
	a.w(36)                    //
	a.w(0x234C, 40)            // move.l a4,io_Data(a1)
	a.w(0x237C, 0, 1024, 44)   // move.l #1024,io_Offset(a1)
	a.w(0x4EAE, -456)          // jsr DoIO(a6)
	a.w(0x4A00)                // tst.b d0
	a.ref("fail", 0x6600)      //
	a.w(0x224B, 0x337C, 9, 28) // TD_MOTOR,
	a.w(0x42A9, 36)            // off
	a.w(0x4EAE, -456)          // jsr DoIO(a6)
	a.w(0x4ED4)                // jmp (a4)
	a.label("fail")
	a.w(0x70FF, 0x4E75) // moveq #-1,d0; rts
	return a.link()
}

// mainCode is the program, with pic (its bitplanes, one after another)
// at its end.
func mainCode(pic []byte) ([]byte, error) {
	a := newAsm()
	a.w(0x4BF9, 0x00DF, 0xF000) // lea $DFF000,a5
	a.w(0x3B7C, 0x7FFF, 0x09A)  // move.w #$7FFF,INTENA(a5)
	a.w(0x3B7C, 0x7FFF, 0x09C)  // INTREQ
	a.w(0x3B7C, 0x7FFF, 0x096)  // DMACON
	a.w(0x3B7C, 0xFF00, 0x034)  // POTGO: the right button's line high

	// Put the bitplanes' and sprites' addresses in the Copper list.
	a.ref("picture", 0x41FA) // lea picture(pc),a0
	a.w(0x2008)              // move.l a0,d0
	a.ref("copplanes", 0x43FA)
	a.w(0x7400 | planes - 1) // moveq #planes-1,d2
	a.label("setplane")
	a.w(0x3340, 6, 0x4840, 0x3340, 2, 0x4840) // d0's low, high words
	a.w(0x0680)                               // addi.l #planeBytes,d0
	a.l(planeBytes)
	a.w(0x5089) // addq.l #8,a1
	a.ref("setplane", 0x51CA)
	a.ref("copsprites", 0x43FA)
	for _, s := range []string{"pointer", "nosprite", "nosprite", "nosprite", "nosprite", "nosprite", "star", "nosprite"} {
		a.ref(s, 0x41FA)
		a.w(0x2008, 0x3340, 6, 0x4840, 0x3340, 2, 0x5089)
	}
	a.ref("copper", 0x41FA)
	a.w(0x2B48, 0x080)         // move.l a0,COP1LC(a5)
	a.w(0x426D, 0x088)         // clr.w COPJMP1(a5)
	a.ref("sample", 0x41FA)    //
	a.w(0x2B48, 0x0A0)         // move.l a0,AUD0LC(a5)
	a.w(0x3B7C, 16, 0x0A4)     // AUD0LEN: 16 words
	a.w(0x3B7C, 252, 0x0A6)    // AUD0PER
	a.w(0x426D, 0x0A8)         // AUD0VOL: silent
	a.w(0x3B7C, 0x83A1, 0x096) // DMA: bitplanes, Copper, sprites, sound
	a.ref("vars", 0x47FA)      // lea vars(pc),a3
	a.w(0x376D, 0x00A, vMouse) // move.w JOY0DAT(a5),vMouse(a3)

	a.label("frame")
	a.w(0x082D, 5, 0x01F) // btst #5,INTREQR+1(a5): the vertical blank
	a.ref("frame", 0x6700)
	a.w(0x3B7C, 0x0020, 0x09C)
	a.ref("sound", 0x6100)
	a.ref("walk", 0x6100)
	a.ref("keys", 0x6100)
	a.ref("mouse", 0x6100)
	a.ref("joystick", 0x6100)
	a.ref("stats", 0x6100) // last, to measure the rest
	a.ref("frame", 0x6000)

	// The note dies away.
	a.label("sound")
	a.w(0x302B, vVolume) // move.w vVolume(a3),d0
	a.ref("quiet", 0x6700)
	a.w(0x5340)          // subq.w #1,d0
	a.w(0x3740, vVolume) // move.w d0,vVolume(a3)
	a.label("quiet")
	a.w(0x3B40, 0x0A8) // move.w d0,AUD0VOL(a5)
	a.w(0x4E75)

	// note plays the note for D0.
	a.label("note")
	a.w(0x0240, 15) // andi.w #15,d0
	a.w(0xD040)     // add.w d0,d0
	a.ref("notes", 0x41FA)
	a.w(0x3B70, 0x0000, 0x0A6) // move.w (a0,d0.w),AUD0PER(a5)
	a.w(0x377C, 40, vVolume)   // move.w #40,vVolume(a3)
	a.w(0x4E75)

	// The keyboard: each key pressed plays a note.
	a.label("keys")
	a.w(0x0839, 3, 0x00BF, 0xED01) // btst #3,CIAAICR
	a.ref("nokey", 0x6700)
	a.w(0x1239, 0x00BF, 0xEC01)    // move.b CIAASDR,d1
	a.w(0x08F9, 6, 0x00BF, 0xEE01) // bset #6,CIAACRA: the handshake,
	a.w(0x7403)                    // moveq #3,d2: at least 85 us, so
	a.label("line")                // wait for the beam to change line
	a.w(0x102D, 0x006)             // move.b VHPOSR(a5),d0
	a.label("same")                //   four times
	a.w(0xB02D, 0x006)             // cmp.b VHPOSR(a5),d0
	a.ref("same", 0x6700)
	a.ref("line", 0x51CA)
	a.w(0x08B9, 6, 0x00BF, 0xEE01) // bclr #6,CIAACRA
	a.w(0x4601, 0xE219)            // not.b d1; ror.b #1,d1
	a.ref("nokey", 0x6B00)         // released
	a.w(0x3001)                    // move.w d1,d0
	a.ref("note", 0x6100)
	a.label("nokey")
	a.w(0x4E75)

	// The mouse moves the pointer; its left button draws, its right one
	// wipes the canvas.
	a.label("mouse")
	a.w(0x302D, 0x00A)  // move.w JOY0DAT(a5),d0
	a.w(0x322B, vMouse) // move.w vMouse(a3),d1
	a.w(0x3740, vMouse) // move.w d0,vMouse(a3)
	a.w(0x3400, 0x9401) // move.w d0,d2; sub.b d1,d2: across
	a.w(0x4882)         // ext.w d2
	a.w(0xE048, 0xE049) // lsr.w #8,d0; lsr.w #8,d1
	a.w(0x9001, 0x4880) // sub.b d1,d0; ext.w d0: down
	a.w(0x3600)         // move.w d0,d3
	a.w(0x45EB, vPointer)
	a.ref("move", 0x6100)
	a.ref("pointer", 0x41FA)
	a.ref("place", 0x6100)
	a.w(0x0839, 6, 0x00BF, 0xE001) // btst #6,CIAAPRA
	a.ref("nodraw", 0x6600)
	a.ref("draw", 0x6100)
	a.label("nodraw")
	a.w(0x082D, 2, 0x016) // btst #2,POTINP(a5)
	a.ref("nowipe", 0x6600)
	a.ref("picture", 0x41FA)
	a.w(0xD0FC, (planes-1)*planeBytes) // adda.w #,a0: the ink
	a.w(0x303C, planeBytes/4-1)        // move.w #planeBytes/4-1,d0
	a.label("wipe")
	a.w(0x4298) // clr.l (a0)+
	a.ref("wipe", 0x51C8)
	a.label("nowipe")
	a.w(0x4E75)

	// Alice walks to and fro along the canvas's frame, a pixel every other
	// frame, taking the disk out of one drive and putting it in the other. Her stride goes with her place, so her feet don't slide.
	a.label("walk")
	a.w(0x466B, vTick) // not.w vTick(a3)
	a.ref("walked", 0x6600)
	a.w(0x382B, vTurn) // move.w vTurn(a3),d4
	a.ref("onward", 0x6700)
	a.w(0x5344, 0x3744, vTurn) // turning: subq.w #1,d4; move.w d4,vTurn(a3)
	a.ref("turns", 0x43FA)
	a.w(0x4A6B, vStep, 0x6B04, 0x0644, turnTime) // tst.w vStep(a3); bmi.s; addi.w #turnTime,d4
	a.ref("pose", 0x6000)
	a.label("onward")
	a.w(0x302B, vAlice, 0xD06B, vStep, 0x3740, vAlice) // add vStep to vAlice, in d0
	a.w(0x0C40, aliceX0)
	a.ref("turn", 0x6700)
	a.w(0x0C40, aliceX1)
	a.ref("stride", 0x6600)
	a.label("turn")
	a.w(0x446B, vStep)           // neg.w vStep(a3)
	a.w(0x377C, turnTime, vTurn) // move.w #turnTime,vTurn(a3)
	a.w(0x4E75)
	a.label("stride")
	a.ref("strides", 0x43FA)
	a.w(0x3800, 0xE44C, 0x0244, 3)                // d4 = d0/4 & 3
	a.w(0x4A6B, vStep, 0x6B02, 0x5844)            // tst.w vStep(a3); bmi.s; addq.w #4,d4
	a.label("pose")                               // the d4th of a1's
	a.w(0xD844)                                   // add.w d4,d4
	a.w(0x3831, 0x4000)                           // move.w (a1,d4.w),d4
	a.ref("alice", 0x41FA)                        //
	a.w(0xD0C4)                                   // adda.w d4,a0: this stride's sprites
	a.ref("copalice", 0x43FA)                     //
	a.w(0x323C, firstLine+canvasY0-2-aliceHeight) // move.w #top,d1
	a.w(0x343C, firstLine+canvasY0-2)             // move.w #bottom,d2
	for i := range 4 {
		a.w(0x2008, 0x3340, 6, 0x4840, 0x3340, 2, 0x5089) // into the Copper list
		a.w(0x302B, vAlice, 0x0640, 128-16+i/2*16)
		a.ref("control", 0x6100)
		if i%2 == 1 {
			a.w(0x0028, 0x80, 3) // ori.b #$80,3(a0): attached
		}
		a.w(0x41E8, aliceBytes) // lea aliceBytes(a0),a0
	}
	a.label("walked")
	a.w(0x4E75)

	// The joystick in port 2 moves the star; its button draws and
	// plays, and at each press changes Alice's dress.
	a.label("joystick")
	a.w(0x302D, 0x00C)          // move.w JOY1DAT(a5),d0
	a.w(0x3200, 0xE249, 0xB141) // move.w d0,d1; lsr.w #1,d1; eor.w d0,d1
	a.w(0x7400, 0x7600)         // moveq #0,d2; moveq #0,d3
	for _, t := range []struct{ bit, reg, step int }{
		{1, 0, 0x5442}, // right: addq.w #2,d2
		{9, 0, 0x5542}, // left: subq.w #2,d2
		{0, 1, 0x5443}, // down
		{8, 1, 0x5543}, // up
	} {
		a.w(0x0800|t.reg, t.bit) // btst #bit,dreg
		a.w(0x6702, t.step)      // beq.s over the step
	}
	a.w(0x45EB, vStar)
	a.ref("move", 0x6100)
	a.ref("star", 0x41FA)
	a.ref("place", 0x6100)
	a.w(0x0839, 7, 0x00BF, 0xE001) // btst #7,CIAAPRA
	a.ref("nofire", 0x6600)
	a.w(0x4A6B, vFire) // tst.w vFire(a3)
	a.ref("held", 0x6600)
	a.w(0x377C, 1, vFire)                            // move.w #1,vFire(a3)
	a.w(0x302B, vDress, 0x5840)                      // move.w vDress(a3),d0; addq.w #4,d0
	a.w(0x0C40, 4*len(aliceDresses), 0x6D02, 0x7000) // cmpi; blt.s; moveq #0,d0
	a.w(0x3740, vDress)                              // move.w d0,vDress(a3)
	a.ref("dresses", 0x41FA)                         //
	a.w(0xD0C0)                                      // adda.w d0,a0
	a.ref("copdress", 0x43FA)                        //
	a.w(0x3358, 2, 0x3350, 6)                        // move.w (a0)+,2(a1); (a0),6(a1)
	a.label("held")
	a.w(0x302A, 0) // the note goes with the star's place
	a.w(0xEA48)    // lsr.w #5,d0
	a.ref("note", 0x6100)
	a.ref("draw", 0x6000)
	a.label("nofire")
	a.w(0x426B, vFire) // clr.w vFire(a3)
	a.w(0x4E75)

	// move adds D2, D3 to the X, Y at A2, on the screen, keeping where it
	// was after them.
	a.label("move")
	a.w(0x2552, 4)                                  // move.l (a2),4(a2)
	a.w(0xD452, 0x6A02, 0x7400)                     // add.w (a2),d2; bpl.s; moveq #0,d2
	a.w(0x0C42, width-1, 0x6F04, 0x343C, width-1)   // cmpi; ble.s; move.w #,d2
	a.w(0xD66A, 2, 0x6A02, 0x7600)                  // add.w 2(a2),d3
	a.w(0x0C43, height-1, 0x6F04, 0x363C, height-1) //
	a.w(0x3482, 0x3543, 2, 0x4E75)                  // move.w d2,(a2); d3,2(a2)

	// place puts the sprite at A0 (16 lines) at the X, Y at A2, its hot
	// spot in its middle.
	a.label("place")
	a.w(0x3012, 0x0640, 128-8) // X
	a.w(0x322A, 2, 0x0641, firstLine-8)
	a.w(0x3401, 0x0642, 16) // d2 = the line after it

	// control sets the sprite at A0 to start at D0, D1 and end before the
	// line D2.
	a.label("control")
	a.w(0x7600)         // moveq #0,d3: SPRxCTL's low byte
	a.w(0xE248, 0xD743) // lsr.w #1,d0; addx.w d3,d3: X's bit 0
	a.w(0x0801, 8, 0x6704, 0x08C3, 2)
	a.w(0x0802, 8, 0x6704, 0x08C3, 1)
	a.w(0x1081)    // move.b d1,(a0): the first line
	a.w(0x1140, 1) // move.b d0,1(a0)
	a.w(0x1142, 2) // move.b d2,2(a0)
	a.w(0x1143, 3) // move.b d3,3(a0)
	a.w(0x4E75)

	// draw inks the line from where the X, Y at A2 was to where it is.
	a.label("draw")
	a.w(0x342A, 4, 0x362A, 6) // d2, d3 = from
	a.w(0x3812, 0x9842)       // move.w (a2),d4; sub.w d2,d4
	a.w(0x3A2A, 2, 0x9A43)    // d5 = down
	a.w(0x3C04, 0x6A02, 0x4446)
	a.w(0x3E05, 0x6A02, 0x4447)
	a.w(0xBE46, 0x6F02, 0x3C07)         // d6 = the longer of them
	a.w(0x4A46, 0x6602, 0x7C01)         // at least one step
	a.w(0xE144, 0x48C4, 0x89C6)         // asl.w #8,d4; ext.l d4; divs d6,d4
	a.w(0xE145, 0x48C5, 0x8BC6)         // d5 the same: steps in 1/256ths
	a.w(0x48C2, 0xE182, 0x48C3, 0xE183) // d2, d3 in 1/256ths, long
	a.w(0x48C4, 0x48C5)
	a.label("step")
	a.w(0x2002, 0xE080, 0x2203, 0xE081) // d0, d1 = the point
	a.ref("dot", 0x6100)
	a.w(0xD484, 0xD685) // add.l d4,d2; add.l d5,d3
	a.ref("step", 0x51CE)
	a.w(0x4E75)

	// dot inks 3 by 3 pixels at D0, D1, if they are on the canvas.
	a.label("dot")
	for _, t := range []struct{ op, v, branch int }{
		{0x0C40, canvasX0 + 1, 0x6D00}, {0x0C40, canvasX1 - 1, 0x6C00},
		{0x0C41, canvasY0 + 1, 0x6D00}, {0x0C41, canvasY1 - 1, 0x6C00},
	} {
		a.w(t.op, t.v)
		a.ref("off", t.branch)
	}
	a.w(0x5340, 0x5341)  // its top left
	a.w(0xC2FC, width/8) // mulu #40,d1
	a.ref("picture", 0x41FA)
	a.w(0xD0FC, (planes-1)*planeBytes) // adda.w #,a0: the ink
	a.w(0xD1C1)                        // adda.l d1,a0
	a.w(0x3200, 0xE849)                // move.w d0,d1; lsr.w #4,d1
	a.w(0xD241)                        // add.w d1,d1
	a.w(0xD0C1)                        // adda.w d1,a0
	a.w(0x0240, 15)
	a.w(0x223C, 0xE000, 0) // move.l #$E0000000,d1
	a.w(0xE0A9)            // lsr.l d0,d1
	a.w(0x8390)            // or.l d1,(a0)
	a.w(0x83A8, width/8)
	a.w(0x83A8, width/8*2)
	a.label("off")
	a.w(0x4E75)

	// stats shows how the program runs: the frames it does in a second of
	// the battery-backed clock, which in Alice keeps the host's time, so
	// they fall if the host can't keep up; and how much of a frame the
	// CPU is busy, on average and at most over the last 50. With no clock
	// the frames stay a dash.
	a.label("stats")
	a.w(0x526B, vFrames)                  // addq.w #1,vFrames(a3)
	a.w(0x1039, 0x00DC, 0x0003)           // move.b $DC0003,d0: the clock's seconds
	a.w(0x0240, 15)                       // andi.w #15,d0
	a.w(0xB06B, vClock)                   // cmp.w vClock(a3),d0
	a.ref("samesecond", 0x6700)           //
	a.w(0x3740, vClock)                   // move.w d0,vClock(a3)
	a.w(0x302B, vFrames, 0x426B, vFrames) // move.w vFrames(a3),d0; clr.w vFrames(a3)
	a.w(0x4A40)                           // tst.w d0
	a.ref("samesecond", 0x6B00)           // the first second was not a whole one
	a.w(0x323C, statOffset(fpsCell))      // move.w #,d1
	a.ref("number", 0x6100)
	a.label("samesecond")
	a.w(0x536B, vCount) // subq.w #1,vCount(a3)
	a.ref("measure", 0x6600)
	a.w(0x377C, statFrames, vCount)           // move.w #statFrames,vCount(a3)
	a.w(0x7000, 0x302B, vBusy, 0x426B, vBusy) // moveq #0,d0; move.w vBusy(a3),d0; clr.w vBusy(a3)
	a.w(0x80FC, statFrames*frameLines/100)    // divu #,d0: percent
	a.w(0x323C, statOffset(cpuCell))
	a.ref("number", 0x6100)
	a.w(0x302B, vPeak, 0x426B, vPeak)
	a.w(0xC0FC, 100, 0x80FC, frameLines) // mulu #100,d0; divu #frameLines,d0
	a.w(0x323C, statOffset(peakCell))
	a.ref("number", 0x6100)
	a.label("measure")                        // the work began at line 0, so the line it
	a.w(0x202D, 0x004, 0xE088, 0x0240, 0x1FF) // ends on is how long it took:
	a.w(0x082D, 5, 0x01F)                     // move.l VPOSR(a5),d0; lsr.l #8,d0; andi.w
	a.w(0x6704, 0x303C, frameLines)           // or all the frame, if the next has begun
	a.w(0xD16B, vBusy)                        // add.w d0,vBusy(a3)
	a.w(0xB06B, vPeak, 0x6F04, 0x3740, vPeak) // cmp.w; ble.s; move.w d0,vPeak(a3)
	a.w(0x4E75)

	// number shows D0's low word, 999 at most, in three cells of the
	// picture, the last of them D1 bytes into it.
	a.label("number")
	a.w(0x0280, 0, 0xFFFF)                // andi.l #$FFFF,d0
	a.w(0x0C40, 999, 0x6F04, 0x303C, 999) // cmpi; ble.s; move.w #999,d0
	a.ref("picture", 0x41FA)
	a.w(0xD0C1) // adda.w d1,a0
	a.w(0x7402) // moveq #2,d2
	a.label("digit")
	a.w(0x80FC, 10, 0x4840, 0x3200) // divu #10,d0; swap d0; move.w d0,d1
	a.label("cell")
	a.w(0xC2FC, glyphHeight) // mulu #glyphHeight,d1
	a.ref("digits", 0x43FA)
	a.w(0xD2C1)                   // adda.w d1,a1
	a.w(0x7600 | glyphHeight - 1) // moveq #glyphHeight-1,d3
	a.label("glyphrow")
	a.w(0x1099, 0x41E8, width/8) // move.b (a1)+,(a0); lea 40(a0),a0
	a.ref("glyphrow", 0x51CB)
	a.w(0x41E8, -glyphHeight*width/8-1) // the cell to the left
	a.w(0x4240, 0x4840)                 // clr.w d0; swap d0: what is left
	a.ref("more", 0x6600)
	a.w(0x720A) // moveq #10,d1: nothing, so a blank
	a.ref("cell", 0x51CA)
	a.w(0x4E75)
	a.label("more")
	a.ref("digit", 0x51CA)
	a.w(0x4E75)

	a.label("vars")
	a.w(0, 0)                         // vMouse, vVolume
	a.w(160, 172, 160, 172)           // vPointer
	a.w(240, 172, 240, 172)           // vStar
	a.w(0, 0)                         // vFire, vDress
	a.w(aliceX1-1, -1, 0, 0)          // vAlice, vStep, vTick, vTurn
	a.w(-30000, -1, statFrames, 0, 0) // vFrames, vClock, vCount, vBusy, vPeak
	a.label("strides")                // walking left, then right
	for _, n := range []int{0, 1, 2, 3, walkRight, walkRight + 3, walkRight + 2, walkRight + 1} {
		a.w(n * 4 * aliceBytes)
	}
	a.label("turns") // to the left, then the right, each last pose first
	for _, poses := range [][]int{turnsLeft(), turnsRight()} {
		for _, n := range slices.Backward(poses) {
			for range turnTicks {
				a.w(n * 4 * aliceBytes)
			}
		}
	}
	a.label("dresses")
	for _, d := range aliceDresses {
		a.w(d[0], d[1])
	}
	a.label("notes") // two octaves and more of a pentatonic scale
	for _, hz := range []float64{220, 246.9, 277.2, 329.6, 370, 440, 493.9, 554.4, 659.3, 740, 880, 659.3, 554.4, 493.9, 440, 329.6} {
		a.w(int(3546895 / (32 * hz)))
	}
	a.label("sample")
	for i := 0; i < 32; i++ { // a triangle
		v := i*16 - 128
		if i >= 16 {
			v = 383 - i*16
		}
		a.b = append(a.b, byte(max(-127, min(127, v))))
	}

	a.label("digits")
	a.b = append(a.b, digitGlyphs()...)
	a.even()

	a.label("pointer")
	sprite(a, []string{
		".......#........", ".......#........", ".......#........", ".......#........",
		"................", "................", ".......o........", "####..ooo..####.",
		".......o........", "................", "................", ".......#........",
		".......#........", ".......#........", ".......#........", "................",
	})
	a.label("star")
	sprite(a, []string{
		".......#........", ".......#........", "......###.......", "......#o#.......",
		".....##o##......", "######ooo######.", ".####ooooo####..", "..###ooooo###...",
		"...##ooooo##....", "...##ooooo##....", "...#ooo#ooo#....", "..##oo###oo##...",
		"..##o##.##o##...", ".####.....####..", ".##.........##..", "................",
	})
	a.label("alice")
	for _, f := range aliceFrames() {
		aliceSprites(a, f)
	}
	a.label("nosprite")
	a.w(0, 0)

	a.label("copper")
	a.w(0x08E, firstLine<<8|0x81, 0x090, 0x2CC1, 0x092, 0x0038, 0x094, 0x00D0)
	a.w(0x100, planes<<12|0x200, 0x102, 0, 0x104, 0x0024, 0x108, 0, 0x10A, 0)
	a.w(0x106, 0x0C00, 0x10C, 0x0011, 0x1FC, 0) // AGA's extras, off
	for i, c := range palette {
		a.w(0x180+2*i, rgb4(c))
	}
	for i, c := range alicePalette { // the pointer's and the star's too
		if c.letter == 'D' {
			a.label("copdress")
		}
		a.w(0x1A2+2*i, c.rgb)
	}
	a.label("copplanes")
	for i := 0; i < planes; i++ {
		a.w(0x0E0+4*i, 0, 0x0E2+4*i, 0)
	}
	a.label("copsprites")
	for i := 0; i < 8; i++ {
		if i == 2 {
			a.label("copalice")
		}
		a.w(0x120+4*i, 0, 0x122+4*i, 0)
	}
	for y := 0; y < height; y += 4 {
		line := y + firstLine
		if line == 256 {
			a.w(0xFFDF, 0xFFFE) // past line 255, where the count wraps
		}
		a.w(line&0xFF<<8|0x07, 0xFFFE)
		a.w(0x180, rgb4(sky(y)), 0x180+2*inkColour, rgb4(rainbow(y)))
	}
	a.w(0xFFFF, 0xFFFE)

	a.label("picture")
	a.b = append(a.b, pic...)
	return a.link()
}

// The variables, from A3.
const (
	vMouse   = 0 // JOY0DAT last time
	vVolume  = 2
	vPointer = 4 // X, Y, and where it was
	vStar    = 12
	vFire    = 20 // whether the button was down
	vDress   = 22 // into dresses
	vAlice   = 24 // her middle's X
	vStep    = 26 // which way she walks, -1 or 1
	vTick    = 28 // not 0 every other frame
	vTurn    = 30 // what is left of her turn
	vFrames  = 32 // frames this second; below 0 until one starts
	vClock   = 34 // the clock's seconds' last digit
	vCount   = 36 // frames until the CPU's load is shown
	vBusy    = 38 // the lines the CPU has been busy for since it was
	vPeak    = 40 // and the most in one frame
)

// sprite is a sprite's data: its colours 1, 2 and 3 are #, o and *.
func sprite(a *asm, rows []string) {
	a.w(0, 0) // SPRxPOS, SPRxCTL
	for _, r := range rows {
		var p, q int
		for i, c := range r {
			if c == '#' || c == '*' {
				p |= 0x8000 >> i
			}
			if c == 'o' || c == '*' {
				q |= 0x8000 >> i
			}
		}
		a.w(p, q)
	}
	a.w(0, 0)
}
