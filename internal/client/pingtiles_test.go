package client

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// A tile never moves while others come and go, and a player has one.
func TestPingTiles(t *testing.T) {
	var tiles []pingTile
	up := func(who protocol.PlayerID, at uint64) { tiles = addTile(tiles, pingTile{who: who, at: at}, 3) }
	slot := func(who protocol.PlayerID) int {
		for _, o := range tiles {
			if o.who == who {
				return o.slot
			}
		}
		return -1
	}
	up(1, 10)
	up(2, 20)
	up(3, 30)
	if slot(1) != 0 || slot(2) != 1 || slot(3) != 2 {
		t.Fatalf("%+v", tiles)
	}
	if up(1, 40); slot(1) != 0 || len(tiles) != 3 || tiles[2].at != 40 {
		t.Errorf("a second ping: %+v", tiles)
	}
	if up(4, 50); slot(2) != -1 || slot(4) != 1 || len(tiles) != 3 {
		t.Errorf("no room: the oldest goes: %+v", tiles)
	}
	tiles = tiles[1:] // the one of player 3 is over
	if up(5, 60); slot(5) != 2 {
		t.Errorf("a free place: %+v", tiles)
	}
}

// They are in the middle, side by side, below the gauges and on the screen.
func TestTileBoxes(t *testing.T) {
	defer func(k float64) { hudK = k }(hudK)
	for _, sz := range [][2]float64{{640, 600}, {960, 600}, {1280, 800}, {1920, 1080}, {3440, 1440}} {
		hudK = hudScaleFor(sz[0], sz[1])
		n := tileRoom(sz[0])
		if n > MaxSlots {
			n = MaxSlots
		}
		for i := range n {
			b := tileBox(i, sz[0], px(tileTop))
			if b.Min.X < 0 || b.Max.X > sz[0] {
				t.Errorf("%v: tile %d of %d is at %v", sz, i, n, b)
			}
			for j := range i {
				if b.overlaps(tileBox(j, sz[0], px(tileTop))) {
					t.Errorf("%v: tiles %d and %d overlap", sz, i, j)
				}
			}
		}
	}
}
