package amiga

import _ "embed"

// arosROM is AROS's ROM for the Amiga (aros/README.md): the free,
// open-source replacement for Kickstart, which BlitterBox runs when no
// Kickstart ROM is chosen. It is the two 512KB halves AROS needs, its
// main ROM (for $F80000) then its extended ROM (for $E00000).
//
//go:embed aros/aros.rom
var arosROM []byte
