package main

import (
	"encoding/binary"
	"testing"
)

func TestDraw(t *testing.T) {
	img := draw(32)
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Error("the corners must be clear")
	}
	r, g, b, a := img.At(16, 16).RGBA()
	if a != 0xffff || r+g+b < 0x4000 {
		t.Errorf("the planet should fill the middle: %x %x %x %x", r, g, b, a)
	}
}

func TestIcns(t *testing.T) {
	slots := icnsTypes[:3] // the small ones: the big ones take seconds to draw
	f, err := encode(slots, false)
	if err != nil || string(f[:4]) != "icns" || int(binary.BigEndian.Uint32(f[4:])) != len(f) {
		t.Fatalf("bad header %q, %v", f[:8], err)
	}
	n := 0
	for at := 8; at < len(f); n++ {
		size := int(binary.BigEndian.Uint32(f[at+4:]))
		if string(f[at+9:at+12]) != "PNG" || size <= 8 {
			t.Fatalf("slot %q holds no PNG", f[at:at+4])
		}
		at += size
	}
	if n != len(slots) {
		t.Errorf("%d pictures, want %d", n, len(slots))
	}
}
