// Command demodisk makes Alice's test disk: a bootable floppy image of
// our own, free to give away, for App Store screenshots and for Apple's
// reviewers. It needs no Kickstart: the built-in AROS ROM boots it.
//
//	go run ./cmd/demodisk ios/AppStore/Alice-Test-Disk.adf
package main

import (
	"encoding/binary"
	"fmt"
	"os"
)

const diskSize = 880 * 1024

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: demodisk OUT.adf")
		os.Exit(2)
	}
	disk, err := makeDisk()
	if err == nil {
		err = os.WriteFile(os.Args[1], disk, 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "demodisk:", err)
		os.Exit(1)
	}
}

func makeDisk() ([]byte, error) {
	main, err := mainCode(planar(drawPicture()))
	if err != nil {
		return nil, err
	}
	size := (len(main) + 511) &^ 511 // whole sectors
	boot, err := bootCode(size)
	if err != nil {
		return nil, err
	}
	disk := make([]byte, diskSize)
	copy(disk, "DOS\x00")
	binary.BigEndian.PutUint32(disk[8:], 880) // the root block, by custom
	copy(disk[12:1024], boot)
	copy(disk[1024:], main)

	// The boot block's checksum: its longs add up, with carry, to $FFFFFFFF.
	var sum uint32
	for i := 0; i < 1024; i += 4 {
		v := binary.BigEndian.Uint32(disk[i:])
		if sum+v < sum {
			sum++
		}
		sum += v
	}
	binary.BigEndian.PutUint32(disk[4:], ^sum)
	return disk, nil
}
