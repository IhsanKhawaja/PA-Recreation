package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// A click on a panel is the panel's on a button and just beside one. Everywhere
// else on the plate it is for the unit or the ground behind it.
func TestClicksGoThroughPlates(t *testing.T) {
	const w, h = 1280.0, 800.0
	in := inputState{}
	in.buildRows = tileRects(14, px(14), h-px(10)) // two rows of six and one of two
	corner := mapRect(w, h)
	in.cmdRows = orderRects(7, corner) // three rows of two and one of one
	in.selRows = selectionPanelRects(3, w, h-px(29))
	in.tabRows = tabRects(2, 0, in.buildRows[0].Min.Y-px(panelEdge))
	in.solid = []screenRect{boxAt(500, 100, 200, 80), corner} // a lesson's text, and the map
	mid := func(r screenRect) screenPt { return screenPt{(r.Min.X + r.Max.X) / 2, (r.Min.Y + r.Max.Y) / 2} }
	between := func(a, b screenRect) screenPt {
		p, q := mid(a), mid(b)
		return screenPt{(p.X + q.X) / 2, (p.Y + q.Y) / 2}
	}
	b, c := in.buildRows, in.cmdRows
	last := b[len(b)-1]
	for _, tc := range []struct {
		name string
		p    screenPt
		want bool
	}{
		{"a tile", mid(b[3]), true},
		{"between two tiles", between(b[3], b[4]), true},
		{"between two rows", between(b[3], b[9]), true},
		{"where four tiles meet", between(b[3], b[10]), true},
		{"beside the short last row", screenPt{last.Max.X + px(60), mid(last).Y}, false},
		{"a tab", mid(in.tabRows[1]), true},
		{"beside the tabs", screenPt{in.tabRows[1].Max.X + px(30), mid(in.tabRows[1]).Y}, false},
		{"an order button", mid(c[6]), true},
		{"between two order buttons", between(c[0], c[1]), true},
		{"beside the last order button", screenPt{mid(c[5]).X, mid(c[6]).Y + px(buttonSlack)}, false},
		{"the map", mid(corner), true},
		{"a selected type", mid(in.selRows[1]), true},
		{"below the selected types", screenPt{mid(in.selRows[1]).X, h - px(10)}, false},
		{"a lesson's text", screenPt{510, 110}, true},
		{"open ground", screenPt{w / 2, h / 2}, false},
	} {
		if got := in.onButton(tc.p); got != tc.want {
			t.Errorf("%s: is the panel's %v, want %v", tc.name, got, tc.want)
		}
	}
}

// The panels leave the view to the battle: the biggest build menu there is, the map,
// the orders and a full selection cover less than a quarter of a small window.
func TestPanelsLeaveTheViewFree(t *testing.T) {
	const w, h = 1280.0, 720.0
	defer func(k float64) { hudK = k }(hudK)
	hudK = hudScaleFor(w, h)
	most, builder := 0, protocol.DefInfo{}
	for _, d := range builderDefs() {
		if len(d.Builds) > most {
			most, builder = len(d.Builds), d
		}
	}
	area := func(x, y float64) float64 { return x * y / (w * h) }
	menu := builderMenu(builder, fullCatalog())
	pod := podWidthOf(menuCols(most, w))
	_, heads := menuRects(groupSpans(menu), most, menuCols(most, w), px(14), h-px(10))
	left := area(pod, h-heads[0].Min.Y+px(4))
	corner := cornerPlate(w, h)
	right := area(w-corner.Min.X, h-corner.Min.Y)
	sel := selectionRectsBeside(pod, 8, w, h-px(29))
	tray := area(w-2*pod, h-sel[0].Min.Y+px(10))
	t.Logf("%s's %d tiles %.1f%%, the corner %.1f%%, selection %.1f%%", builder.ID, most, 100*left, 100*right, 100*tray)
	if all := left + right + tray; all > 0.25 {
		t.Errorf("the panels cover %.0f%% of the window, want at most 25%%", 100*all)
	}
}

// A tooltip comes up when the cursor rests on a tile, not when it passes by,
// and stays up from one tile to the next.
func TestTooltipWaits(t *testing.T) {
	a, b := boxAt(10, 10, 40, 50), boxAt(60, 10, 40, 50)
	spot := func() screenRect { return boxAt(10, 100, 270, 80) }
	p, up := tipPlace{}.next("tank", a, 80, 5, false, spot)
	if up {
		t.Fatal("up as soon as the cursor came")
	}
	if p, up = p.next("tank", a, 80, 5+tipDelay/2, false, spot); up {
		t.Fatal("up too soon")
	}
	if p, up = p.next("tank", a, 80, 5.01+tipDelay, false, spot); !up || p.rect != spot() {
		t.Fatalf("not up after %.1f s: %+v", tipDelay, p)
	}
	moved := func() screenRect { t.Error("a tooltip that is up was moved"); return screenRect{} }
	if p, up = p.next("tank", a, 80, 7, false, moved); !up {
		t.Fatal("gone again")
	}
	if _, up = p.next("raider", b, 80, 7.01, false, spot); !up {
		t.Fatal("waits again on the next tile")
	}
	if _, up = (tipPlace{}).next("tank", a, 80, 5, true, spot); !up {
		t.Fatal("a screenshot waits for it")
	}
}
