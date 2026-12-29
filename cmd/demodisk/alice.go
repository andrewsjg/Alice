package main

import (
	"image"
	"slices"
	"strings"
)

// alice is Alice's mascot (docs/images/mascot-sheet.png) at one pixel to
// the sheet's ten, in alicePalette's letters.
var alice = []string{
	"..........kkkkkk..kk...kk.",
	".......kkkhhhhhhkkookkkook",
	"......khhhhhhhhhhhoooboook",
	".....khhhhyyyhhhhhookkkook",
	"....khhhyyhhhyhhhhhhhk.kk.",
	"...khhoooooooooooooohhk...",
	"..khoooooooooooooooooohk..",
	"..kooohhhhhhhhhhhhhhoook..",
	"..kohhhhhhhhhhhhhhhhhhok..",
	".khohhhhhhhhhhhhhhhhhhohk.",
	".khhhhhhhhhhhhhhhhhhbbbhk.",
	".khhhhhhhhhhhhhhhhhhbbbhk.",
	"khhhhhkkkkhhhhhkkkkhbbbhhk",
	"khhhhhhwnnhhhhhwnnhhbbbhhk",
	"khhhhhswnnhhhhhwnnhtbbbhhk",
	"khhhhhsnnnhhhhhnnnstbbbhhk",
	"khbhhhseeessssseeestbbbbhk",
	"khbhhhseeessssseeestbbbbhk",
	"khbhhttsssssssssssttbbbbhk",
	".kbhhhssssssssssssstbbbbk.",
	".kbhhhssssssrrssssstbbbbk.",
	".kbbhhhsssssssssssshhbbbk.",
	".kbbhhhhsssssssssshhhbbbk.",
	".kbbhhhhhhsssssshhhhhbbbk.",
	".kbbDDDhhhhhhhhhhhhDDDbbk.",
	".kbDDDDDDwwDDDDwwdDDDDDbk.",
	".kDDDDDDDwwDDDDwwDDDDdddk.",
	".kDDDDDDDwwDDDDwwDDDDdddk.",
	".kDDDDDDDwwwwwwwwDDDDdddk.",
	".kbsssDDDwwwwwwggdDDsssdk.",
	".kbsssDDkkkkkkkkkkdDsssbk.",
	".kbsssDDkccgggggkkddsssbk.",
	".kbsssDDkccgggkgkkddsssbk.",
	".khssssssscgggggsssssssbhk",
	".khhDDssssccccccssssddbbhk",
	"..kkDDtttcooooooktttddkkk.",
	"...kDDDwkcwwwwwwkkgdddk...",
	"..kDDDDwkcwggggwkkgddddk..",
	"..kDDDwwkcwwwwwwkkggdddk..",
	"..kDDDwwkkkkkkkkkkggdddk..",
	".kDDDDwwwwwwwwwwwgggddddk.",
	".kDDDDwwwwwwwwwwwwggddddk.",
	".kDDDwgggggggggggggggdddk.",
	"kddddwwwwwwwwwwwwwwggddddk",
	"kddddddddddddddddddddddddk",
	".kkkkkkkwwwkkkkwwwkkkkkkk.",
	".......kgggk..kgggk.......",
	".......kwwwk..kwwwk.......",
	".......kwwwk..kwwwk.......",
	"......kkckkk.kkckkk.......",
	"......kkkkkk.kkkkkk.......",
	".......kkkk...kkkk........",
}

// alicePalette gives alice's letters their colours, 17 to 31, which an
// attached pair of sprites shares with the others: the pointer has the
// first three, its white and red being her apron and mouth, and the star
// the last three, the colours of her ribbon and her hair's shine.
var alicePalette = []struct {
	letter rune
	rgb    int
}{
	{'w', 0xFFF}, {'r', 0xF43}, // the pointer's
	{'k', 0x212}, // the outline and shoes
	{'h', 0xDA4}, // hair
	{'b', 0xA62}, // its shade
	{'s', 0xFDB}, // skin
	{'t', 0xEA9}, // its shade
	{'g', 0xCCC}, // the apron's shade, and the disk's shutter
	{'n', 0x237}, // eyes
	{'e', 0x46A},
	{'D', aliceDresses[0][0]}, // the dress, and its shade
	{'d', aliceDresses[0][1]},
	{'o', 0xF80}, {'y', 0xFC7}, // the star's: the ribbon, and the hair's shine
	{'c', 0x334}, // the disk
}

// aliceDresses are the sheet's three, the colours of the logo's lights.
var aliceDresses = [][2]int{{0xD32, 0x911}, {0xFB1, 0xB70}, {0x3B4, 0x273}}

// aliceSide is her from the side, down to her hem, walking left.
var aliceSide = []string{
	".........kkkkkkkk.........",
	".......kkhhhhoohhkk.......",
	"......khhhhhhoohhhhkk.....",
	".....khhyyoohoohoohhhk....",
	"....khhyyhoooooooohhhhk...",
	"....khhyhhooobbooohhhhk...",
	"...khhhhhhoooooooohhhhhk..",
	"...khhhhhhoohoohoohhhhhk..",
	"...khhhhhhhhhhoohhhhhhhk..",
	"...khhhhhhhhhhoohhhhhhbk..",
	"...khhhhhhhhhhoohhhhhbbk..",
	"...khhhhhhhhhhoohhhhhbbk..",
	"...khkkkkhhhhhhhhhhhhbbk..",
	"...kswnnhhhhhhhhhhhhhbbk..",
	"...kswnnshhhhhhhhhhhbbbk..",
	"...ksnnnsshhhhhhhhhhbbbk..",
	"..ksseeesssthhhhhhhhbbbk..",
	"..ksseeesssthhhhhhhbbbbk..",
	"...kssssttsthhhhhhhbbbbk..",
	"...kssssssstthhhhhhbbbbk..",
	"...krrssssstthhhhhhbbbbk..",
	"...kssssssttthhhhhbbbbk...",
	"....kssssttthhhhhhbbbbk...",
	".....kkksttthhhhhbbbbbk...",
	".......kwwDDDhhhhbbbbbk...",
	".......kwDDDDDDhhbbbbk....",
	"......kwwDDDDDDdhbbbbk....",
	"......kwwDDDDDDdhhbbbk....",
	"......kwwDDDDDDdhhbbbk....",
	"......kwwkssssddhhbbbk....",
	".kkkk.kwwkssssddhhbbbk....",
	".kcgk.kwwksssskdhhbbbk....",
	".kcgkkkkkkssstkdhhbbbk....",
	".kcgsssssssstkddhbbbk.....",
	".kcossssssstkdddhbbbk.....",
	".kcokttttttkDDddkbbk......",
	".kcwkkkkkkwwDDddkkk.......",
	".kcwk.kwwwwDDDddk.........",
	".kcwk.kwwwwDDDdddk........",
	".kkkkkwwwwwDDDDddk........",
	".....kwwwwwDDDDdddk.......",
	"....kwwwwwwDDDDdddk.......",
	"....kwwwwwwDDDDDdddk......",
	"....kggggggDDDDDdddk......",
	"...kddddddddddddddddk.....",
}

// aliceSideBow is where the bow is in aliceSide: on her left, so it is out
// of sight when she walks right.
var aliceSideBow = image.Rect(10, 3, 18, 8)

// aliceSideEmpty is aliceSide from row 30, where the disk is, with nothing
// in her hand and her arm by her side.
var aliceSideEmpty = []string{
	"......kwwkssssddhhbbbk....",
	"......kwwksssskdhhbbbk....",
	"......kwwksssskdhhbbbk....",
	"......kwwksssskdhbbbk.....",
	".....kwwwksssskdhbbbk.....",
	".....kwwwktssskdkbbk......",
	".....kwwwwkttkDdkkk.......",
	".....kwwwwwkkDddk.........",
	"......kwwwwDDDdddk........",
	".....kwwwwwDDDDddk........",
}

// aliceSideReach is the same with her arm held out, from the elbow. The
// rest of the arm is drawn as long as it is to be.
var aliceSideReach = []string{
	"......kwwkssssddhhbbbk....",
	"......kwwksssskdhhbbbk....",
	"......kwwwssstkdhhbbbk....",
	"......kwwwsstkddhbbbk.....",
	".....kwwwwstkdddhbbbk.....",
	".....kwwwwtkDDddkbbk......",
	".....kwwwwwwDDddkkk.......",
	"......kwwwwDDDddk.........",
	"......kwwwwDDDdddk........",
	".....kwwwwwDDDDddk........",
}

// aliceFrontEmpty goes over the disk in alice, from row 30 and column 8:
// her apron, and her hands together.
var aliceFrontEmpty = []string{
	"wwwwwwwwgg",
	"wwwwwwwwgg",
	"wwwwwwwwgg",
	"ssssssssss",
	"ssssttssss",
	"ttttkktttt",
	"wwwwwwwwwg",
	"wwwwwwwwgg",
	"wwwwwwwwgg",
	"wwwwwwwwgg",
}

// flatDisk is the disk held flat, going into a drive to the left.
var flatDisk = []string{
	"kkkkkkkkkkk",
	"kgggcoowwwk",
	"kgggcoowwwk",
	"kkkkkkkkkkk",
}

const (
	disksRow     = 30 // where the disk's rows start in her pictures
	flatDiskRow  = 32
	flatDiskRise = 1 // she stands straight to reach
)

// reaches is how much of flatDisk is out of the drive in each pose of
// putting it in. Her hand hides the last of it.
var reaches = [...]int{11, 8, 5, 2}

// aliceLegs are the poses of a leg from the side: striding forward, pushing
// off behind, standing, and lifted to pass the other.
var aliceLegs = map[string][]string{
	"forward": {
		"...kwwwk",
		"..kgggk.",
		".kwwwk..",
		".kwwwk..",
		"kkkkkk..",
		"kckkkk..",
		".kkkkk..",
	},
	"back": {
		"kwwwk...",
		".kgggk..",
		"..kwwwk.",
		"..kwwwkk",
		"..kkkkkk",
		"..kckkk.",
		"..kkk...",
	},
	"stand": {
		"..kwwwk.",
		"..kgggk.",
		"..kwwwk.",
		"..kwwwk.",
		"kkkkkkk.",
		"kckkkkk.",
		".kkkkk..",
	},
	"lift": {
		"..kwwwk.",
		"..kgggk.",
		"..kwwwkk",
		"...kwwkk",
		"....kkck",
		".....kk.",
		"........",
	},
}

const (
	aliceWidth  = 26
	aliceHeight = 53 // with a line to rise into at each stride
	aliceLeft   = 3  // her place in the sprites' 32 pixels, in the middle
	aliceBytes  = 4 * (aliceHeight + 2)

	// Where she turns round: with the edge of her picture at a drive.
	aliceX0 = driveX0 + driveWidth + aliceWidth/2
	aliceX1 = width - aliceX0

	turnTicks = 5                              // how long she is in each pose at a drive,
	turnTime  = (len(reaches) + 3) * turnTicks // and in them all: 25 to the second
)

// Her poses, in the order of aliceFrames. A walk is four: legs apart, and
// passing, with each leg in front. She walks left with the disk, puts it in
// the drive there, turns, walks right without it, takes it out of the drive
// there, and turns.
const (
	walkRight = 4
	turnLeft  = 8 // turned a little from the front, as on the sheet
	turnFront = 9
	turnRight = 10

	emptyTurn  = 3  // from a turn's poses to those without the disk
	reachLeft  = 14 // as many as reaches
	reachRight = reachLeft + len(reaches)
)

// turnsLeft and turnsRight are her poses at the drives, on the right and on
// the left, in order.
func turnsLeft() []int {
	var p []int
	for i := range reaches { // taking the disk out is putting it in, backwards
		p = append(p, reachRight+len(reaches)-1-i)
	}
	return append(p, turnRight, turnFront, turnLeft)
}

func turnsRight() []int {
	var p []int
	for i := range reaches {
		p = append(p, reachLeft+i)
	}
	return append(p, turnLeft+emptyTurn, turnFront+emptyTurn, turnRight+emptyTurn)
}

type figure [aliceHeight][aliceWidth]byte

// draw puts rows on the figure, their top left at x, y.
func (f *figure) draw(rows []string, x, y int) {
	for dy, r := range rows {
		for dx, c := range []byte(r) {
			if c != '.' {
				f[y+dy][x+dx] = c
			}
		}
	}
}

func (f *figure) mirror() {
	for y := range f {
		slices.Reverse(f[y][:])
	}
}

// clear makes a part of the figure see-through.
func (f *figure) clear(x0, y0, w, h int) {
	for y := y0; y < y0+h; y++ {
		clearRow := f[y][x0 : x0+w]
		for x := range clearRow {
			clearRow[x] = 0
		}
	}
}

// hideBow takes the bow from a figure from the side, its top at y0.
func (f *figure) hideBow(y0 int) {
	for y := aliceSideBow.Min.Y; y < aliceSideBow.Max.Y; y++ {
		for x := aliceSideBow.Min.X; x < aliceSideBow.Max.X; x++ {
			c := byte('h')
			if x == 13 || x == 14 {
				c = 'o' // the ribbon goes on under it
			}
			f[y0+y][x] = c
		}
	}
}

// reach is her standing at a drive on the left, with so much of the disk
// out of it, and her hand on the disk or at the slot.
func reach(out int) figure {
	var f figure
	legs := aliceLegs["stand"]
	hem := len(aliceSide) + 1 - flatDiskRise
	top := hem - len(aliceSide)
	f.draw(legs, 8, aliceHeight-len(legs))
	f.draw(aliceSide, 0, top)
	f.draw([]string{"kkkkkkkkkkkkkkkkkk"}, 3, hem)
	f.clear(0, top+disksRow, aliceWidth, len(aliceSideReach))
	f.draw(aliceSideReach, 0, top+disksRow)
	var disk []string
	for _, r := range flatDisk {
		disk = append(disk, r[len(r)-out:])
	}
	f.draw(disk, 0, top+flatDiskRow)
	hand := max(0, out-3)
	fore := func(ends, middle string, from, to, row int) {
		if to > from {
			f.draw([]string{ends + strings.Repeat(middle, to-from-1)}, from, top+row)
		}
	}
	fore("k", "k", hand+1, 10, 32)
	fore("k", "s", hand, 10, 33)
	fore("k", "s", hand, 10, 34)
	fore("k", "t", hand, 10, 35)
	fore("k", "k", hand+1, 11, 36)
	return f
}

func aliceFrames() []figure {
	var out []figure
	// The walk. The far leg is drawn first, in the shade.
	for _, right := range []bool{false, true} {
		for _, legs := range []struct {
			far, near string
			rise      int
		}{{"back", "forward", 0}, {"stand", "lift", 1}, {"forward", "back", 0}, {"lift", "stand", 1}} {
			var f figure
			place := map[string]int{"forward": 4, "back": 14, "stand": 8, "lift": 11}
			hem := len(aliceSide) + 1 - legs.rise
			far := slices.Clone(aliceLegs[legs.far])
			for i := range far {
				far[i] = strings.ReplaceAll(far[i], "w", "g")
			}
			f.draw(far, place[legs.far], aliceHeight-len(far))
			f.draw(aliceLegs[legs.near], place[legs.near], aliceHeight-len(far))
			f.draw(aliceSide, 0, hem-len(aliceSide))
			f.draw([]string{"kkkkkkkkkkkkkkkkkk"}, 3, hem)
			if right {
				f.clear(0, hem-len(aliceSide)+disksRow, aliceWidth, len(aliceSideEmpty))
				f.draw(aliceSideEmpty, 0, hem-len(aliceSide)+disksRow)
				f.hideBow(hem - len(aliceSide))
				f.mirror()
			}
			out = append(out, f)
		}
	}

	// The turn, always to the front, so her bow stays on the right.
	const bow = 5 // the lines it is in
	for _, empty := range []bool{false, true} {
		var left, front, right figure
		left.draw(alice, 0, 1)
		if empty {
			left.draw(aliceFrontEmpty, 8, 1+disksRow)
		}
		right = left
		right.mirror()
		front = left
		for y := range front {
			for x := aliceWidth / 2; x < aliceWidth; x++ {
				if y > disksRow && y <= disksRow+10 && x < 18 {
					continue // the disk
				}
				front[y][x] = left[y][aliceWidth-1-x]
			}
		}
		copy(right[:bow+1], left[:bow+1])
		copy(front[:bow+1], left[:bow+1])
		out = append(out, left, front, right)
	}

	// At the drives.
	for _, right := range []bool{false, true} {
		for _, n := range reaches {
			f := reach(n)
			if right {
				f.hideBow(0)
				f.mirror()
			}
			out = append(out, f)
		}
	}
	return out
}

// aliceSprites is the figure as her four sprites. Each half of her is an
// attached pair, 16 pixels wide: the first sprite has the low two bits of
// each pixel's colour and the second the high two.
func aliceSprites(a *asm, f figure) {
	for n := range 4 {
		rows := make([]string, aliceHeight)
		for y, r := range f {
			row := []byte("................")
			for i, c := range r {
				x := i + aliceLeft - n/2*16
				if x < 0 || x > 15 {
					continue
				}
				for colour, p := range alicePalette {
					if p.letter == rune(c) {
						row[x] = ".#o*"[(colour+1)>>(n%2*2)&3]
					}
				}
			}
			rows[y] = string(row)
		}
		sprite(a, rows)
	}
}
