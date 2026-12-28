package main

import "fmt"

// asm collects 68000 machine code: words given by hand, with labels for
// the PC-relative displacements.
type asm struct {
	b      []byte
	labels map[string]int
	fixes  []fix
}

type fix struct {
	at    int // the displacement's own address, which it is relative to
	label string
}

func newAsm() *asm { return &asm{labels: map[string]int{}} }

func (a *asm) w(words ...int) {
	for _, w := range words {
		a.b = append(a.b, byte(w>>8), byte(w))
	}
}

func (a *asm) l(v int) { a.w(v>>16, v) }

func (a *asm) label(name string) {
	if _, ok := a.labels[name]; ok {
		panic("label twice: " + name)
	}
	a.labels[name] = len(a.b)
}

// ref is op followed by a 16-bit displacement to label: Bcc.W, BSR.W,
// DBcc and the d16(PC) addressing mode. Any immediate words come before
// the displacement.
func (a *asm) ref(label string, op ...int) {
	a.w(op...)
	a.fixes = append(a.fixes, fix{at: len(a.b), label: label})
	a.w(0)
}

func (a *asm) even() {
	if len(a.b)%2 == 1 {
		a.b = append(a.b, 0)
	}
}

func (a *asm) link() ([]byte, error) {
	for _, f := range a.fixes {
		to, ok := a.labels[f.label]
		if !ok {
			return nil, fmt.Errorf("no label %s", f.label)
		}
		d := to - f.at
		if d < -32768 || d > 32767 {
			return nil, fmt.Errorf("%s is too far away", f.label)
		}
		a.b[f.at], a.b[f.at+1] = byte(d>>8), byte(d)
	}
	return a.b, nil
}
