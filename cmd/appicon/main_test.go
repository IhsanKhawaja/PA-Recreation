package main

import (
	"bytes"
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
	at := 8
	for _, s := range slots {
		if string(f[at:at+4]) != s.code {
			t.Fatalf("slot %q, want %q", f[at:at+4], s.code)
		}
		size := int(binary.BigEndian.Uint32(f[at+4:]))
		pic := f[at+8 : at+size]
		if s.code == "ic11" {
			if string(pic[1:4]) != "PNG" {
				t.Errorf("%s holds no PNG", s.code)
			}
		} else if string(pic[:4]) != "ARGB" || !bytes.Equal(unpack(pic[4:]), planes(draw(s.size).Pix)) {
			t.Errorf("%s doesn't unpack to its picture", s.code)
		}
		at += size
	}
	if at != len(f) {
		t.Errorf("%d bytes left over", len(f)-at)
	}
}

// planes is pix, channel by channel: alpha, red, green, blue.
func planes(pix []byte) (out []byte) {
	for _, ch := range [4]int{3, 0, 1, 2} {
		for i := ch; i < len(pix); i += 4 {
			out = append(out, pix[i])
		}
	}
	return out
}

func unpack(b []byte) (out []byte) {
	for len(b) > 0 {
		if n := int(b[0]); n < 128 {
			out, b = append(out, b[1:n+2]...), b[n+2:]
		} else {
			out, b = append(out, bytes.Repeat(b[1:2], n-125)...), b[2:]
		}
	}
	return out
}
