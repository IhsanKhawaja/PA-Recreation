package client

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Quads with one texture share a drawing call, but never at the cost of the order in
// which things that touch lie over each other.
func TestPanelRuns(t *testing.T) {
	var b panelBatch
	b.on, b.place = true, panelPlace{K: 1}
	add := func(tex uint32, x, y, w, h float32) int {
		r := b.run(tex, x, y, x+w, y+h)
		for i := range b.runs[:b.n] {
			if &b.runs[i] == r {
				return i
			}
		}
		return -1
	}
	for _, c := range []struct {
		tex        uint32
		x, y, w, h float32
		want       int
		why        string
	}{
		{1, 0, 0, 100, 100, 0, "the first"},
		{1, 10, 10, 5, 5, 0, "the same texture right after"},
		{2, 20, 20, 10, 10, 1, "another texture"},
		{1, 200, 0, 10, 10, 0, "nothing in between is there"},
		{1, 22, 22, 5, 5, 2, "it lies over the second"},
		{2, 300, 0, 10, 10, 1, "clear of the third"},
		{2, 21, 21, 5, 5, 3, "over the third"},
	} {
		if got := add(c.tex, c.x, c.y, c.w, c.h); got != c.want {
			t.Errorf("%s: run %d, not %d", c.why, got, c.want)
		}
	}
	b.place.K = 2 // the same place on the screen
	if got := add(1, 500, 500, 5, 5); got != 4 {
		t.Errorf("another scale joined run %d", got)
	}
	b.place.K = 1
	if got := add(9, 990, 990, 30, 30); got != 5 {
		t.Fatalf("run %d", got)
	}
	if got := add(1, 1000, 1000, 5, 5); got != 6 {
		t.Errorf("what is drawn larger wasn't found under the next: run %d", got)
	}
}

// A shape that raylib draws itself comes under all that is collected, unless it goes
// through panelbatch.go. These draw into textures, or before the panels.
func TestShapesGoThroughTheBatch(t *testing.T) {
	apart := []string{"panelbatch.go", "strategicicondraw.go", "lookpost.go", "blips.go"}
	raw := regexp.MustCompile(`\brl\.Draw(Text|Texture|Rectangle|Circle|Triangle|Poly|Ring|Line|Ellipse|Pixel)[A-Za-z]*\(`)
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		name := f.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || slices.Contains(apart, name) {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(src), "\n") {
			m := raw.FindString(line)
			if m == "" || m == "rl.DrawLine3D(" || name == "ui.go" && (m == "rl.DrawTextEx(" || m == "rl.DrawTextureEx(") {
				continue
			}
			t.Errorf("%s:%d: %s...) draws under the panels: use fillRect, drawPicture and the others in panelbatch.go", name, i+1, m)
		}
	}
}

// Letters are placed as raylib places them (rtext.c), and unknown ones become a question mark.
func TestLetters(t *testing.T) {
	recs := []rl.Rectangle{{X: 4, Y: 4, Width: 6, Height: 8}, {X: 14, Y: 4, Width: 5, Height: 9}, {X: 24, Y: 4, Width: 7, Height: 7}}
	infos := []rl.GlyphInfo{{Value: 'a', OffsetX: 1, OffsetY: 3, AdvanceX: 8}, {Value: '?', OffsetX: 0, OffsetY: 2, AdvanceX: 6}, {Value: '’', OffsetX: 2, OffsetY: 1}}
	l := newLetters(rl.Font{BaseSize: 10, CharsCount: 3, CharsPadding: 4, Recs: &recs[0], Chars: &infos[0]})
	if w := l.width("aa世’"); w != 8+8+6+7+2 {
		t.Errorf("width %v", w)
	}
	if g := l.glyph('a'); g.x != 0 || g.w != 14 || g.dx != -3 || g.dy != -1 {
		t.Errorf("%+v", *g)
	}
	if l.glyph('世') != l.glyph('?') || l.glyph('b') != l.glyph('?') || l.glyph('’').advance != 7 {
		t.Error("the wrong letter")
	}
}
