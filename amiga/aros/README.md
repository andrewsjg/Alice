# AROS ROM

`aros.rom` is the ROM of [AROS](https://aros.sourceforge.io), the free,
open-source replacement for AmigaOS, built for the Amiga (amiga-m68k):
exec.library 51.7 (16.8.2025). BlitterBox runs it when no Kickstart ROM
is chosen, so a machine starts without one; it shows AROS's boot screen,
waiting for a disk to boot.

It is AROS's two ROM files, unmodified, one after the other: the main ROM
(`aros-rom.bin`, mapped at $F80000) then the extended ROM (`aros-ext.bin`,
at $E00000).

AROS is distributed under the AROS Public License, version 1.1 (`LICENSE`).
Its source code is available under that licence from the AROS Development
Team at <https://github.com/aros-development-team/AROS>.

AROS acknowledges:

> This product includes software developed by the University of California,
> Berkeley and its contributors.
>
> This software is based in part on the work of the Independent JPEG Group.
>
> This software is based in part on the work of the FreeType Team.
>
> This software is based in part on the work of Catharon Productions, Inc.
