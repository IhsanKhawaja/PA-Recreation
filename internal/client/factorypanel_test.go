package client

import (
	"slices"
	"testing"
)

// G3: a factory under construction shows its queue with a waiting hint and
// no progress bar.
func TestFactoryHeaderWaitingForConstruction(t *testing.T) {
	one := []factoryFront{{def: "raider", waiting: true}}
	h := factoryHeader("Bot Factory", 1, 3, one, "", 0)
	if h[0] != "Bot Factory x1  queue 3" || h[1] != "waiting for construction" || len(h) != 4 {
		t.Errorf("single unfinished factory header %q", h)
	}
	if got := frontProgress(one, "raider"); got != nil {
		t.Errorf("unfinished factory shows progress %v", got)
	}

	mixed := []factoryFront{{def: "raider", progress: 0.5}, {def: "raider", waiting: true}, {waiting: true}}
	h = factoryHeader("Bot Factory", 3, 4, mixed, "", 0)
	if h[0] != "Bot Factory x3  queue 4  (1 producing)" || h[1] != "2 waiting for construction" {
		t.Errorf("mixed header %q", h)
	}
	if got := frontProgress(mixed, "raider"); !slices.Equal(got, []float64{0.5}) {
		t.Errorf("mixed progress %v, want [0.5]", got)
	}

	if h := factoryHeader("Bot Factory", 1, 0, []factoryFront{{}}, "", 0); len(h) != 3 {
		t.Errorf("finished idle factory header %q, want no waiting line", h)
	}
	if h := factoryHeader("Bot Factory", 1, 2, []factoryFront{{def: "raider", off: true}}, "", 0); h[1] != "switched off: it builds nothing" {
		t.Errorf("header of one that is switched off %q", h)
	}
}
