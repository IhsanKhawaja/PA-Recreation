package client

import (
	"slices"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// A click on a planet of the setup's map lets players start there, and another one doesn't.
// What is chosen reaches the other players and a saved match, and comes back to the menu.
func TestSetupStarts(t *testing.T) {
	st := defaultSetup()
	st.Planets, st.seedText = 6, "12"
	u := newSetupUI()
	u.show(&st)
	l := u.layout(&st, 1280, 800)
	if l.orbits.H < 100 || !u.has(&st, suStarts) || u.has(&st, suLand) || st.System().Starts() != 1 {
		t.Fatalf("the map is %+v, starts %d", l.orbits, st.System().Starts())
	}
	click := func(n int) {
		t.Helper()
		b := u.orbits.orbitMap(l.orbits)[n]
		in := wInput{MouseX: b.at.X, MouseY: b.at.Y, Down: true, Pressed: true}
		u.update(&st, l.seed, in)
		u.layout(&st, 1280, 800)
	}
	s := st.System()
	u.orbits.sys = *s
	gas := 0
	for n := 2; n <= s.Bodies(); n++ {
		if s.Body(n).Kind.Gas() {
			gas = n
		}
	}
	if gas == 0 {
		t.Fatal("this test wants a system with a gas giant")
	}
	click(3)
	click(4)
	if s := st.System(); !s.CanStart(3) || !s.CanStart(4) || s.Starts() != 3 || !u.has(&st, suLand) {
		t.Fatalf("after two clicks players can start on %q", startsText(s))
	}
	if got := startsText(st.System()); got != "Start on 1, 3 or 4" {
		t.Errorf("the map says %q", got)
	}
	click(4)
	click(1)
	if s := st.System(); s.CanStart(4) || !s.CanStart(1) || u.says == "" {
		t.Errorf("after a third and one on planet 1: %q, says %q", startsText(s), u.says)
	}
	click(gas)
	if st.System().CanStart(gas) || !strings.Contains(u.says, "gas") {
		t.Errorf("a gas giant to start on, says %q", u.says)
	}
	u.update(&st, l.seed, clickAt(u.land.R))
	if st.Land != 1 {
		t.Errorf("the computers' choice is %d after a click", st.Land)
	}
	// the keys do the same
	u.focus.Cur, u.mapAt = suStarts, 1
	u.update(&st, l.seed, wInput{Keys: []wKey{wkRight}})
	u.update(&st, l.seed, wInput{Keys: []wKey{wkEnter}})
	if !st.System().CanStart(2) {
		t.Error("Right and Enter don't mark planet 2")
	}

	if st.Limit = 4; leavesPlanets(4) || st.System().Starts() != 1 {
		t.Error("without orbit players start on more than one planet")
	}
	st.Limit = 0

	want := *st.System()
	b, err := encodeMatch(st)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeMatch(b)
	if err != nil || *got.System() != want || got.Land != 1 {
		t.Errorf("a guest gets %q and %d, %v", startsText(got.System()), got.Land, err)
	}
	menu := got.forMenu()
	menu.Slots = st.Slots
	if *menu.System() != want || menu.Made != nil {
		t.Errorf("back in the menu players start on %q", startsText(menu.System()))
	}
	st.Land = uint8(len(landChoices))
	if b, _ := encodeMatch(st); b != nil {
		if _, err := decodeMatch(b); err == nil {
			t.Error("a choice that there isn't is taken")
		}
	}
}

// A design says itself where players can start, until the setup says something else; another
// one begins afresh.
func TestDesignedStarts(t *testing.T) {
	a, b := planetspec.Premade()[1], planetspec.Premade()[2]
	st := defaultSetup()
	a.SetStart(2, true)
	st.pickSystem(1, []planetspec.System{a, b})
	if !st.System().CanStart(2) || *st.System() != a {
		t.Fatal("the design's own start is lost")
	}
	st.flipStart(2)
	if st.System().CanStart(2) || *st.Design != a {
		t.Error("a click doesn't take it away, or changes the design itself")
	}
	if st.pickSystem(2, []planetspec.System{a, b}); st.Starts != 0 || *st.System() != b {
		t.Error("the clicks stay for the next design")
	}
	st.flipStart(2)
	if st.pickSystem(0, nil); st.Starts != 0 {
		t.Error("... and for a new system")
	}
}

// The landing screen knows the player's zones, which one is in view and which one a key goes to.
func TestLandingZones(t *testing.T) {
	s := planetspec.Generate(12, 6, 0, 2)
	for n := 2; n <= s.Bodies(); n++ {
		s.SetStart(n, true)
	}
	cfg := sim.DefaultConfig()
	cfg.Seed, cfg.Landing, cfg.Planet, cfg.Moons = 12, true, &s.Home, s.All()
	w := sim.New(cfg)
	land := func() protocol.LandingState { return w.SnapshotFor(localPlayer).Landing }
	zones := landingZones(land(), localPlayer)
	if len(zones) < 3 {
		t.Fatalf("%d zones", len(zones))
	}
	last := zones[len(zones)-1]
	if z, _ := zoneOn(zones, last.Body); z.Body != last.Body {
		t.Errorf("on planet %d the zone of planet %d counts", last.Body, z.Body)
	}
	if z, _ := zoneOn(zones, 5); z.Body != 1 && !slices.ContainsFunc(zones, func(z protocol.LandingZone) bool { return z.Body == 5 }) {
		t.Errorf("where there is none, that of planet %d counts", z.Body)
	}
	if z, ok := landingKey(zones, int(last.Body)); !ok || z.Body != last.Body {
		t.Errorf("key %d goes to %d, %v", last.Body, z.Body, ok)
	}
	if _, ok := landingKey(zones[:1], 1); ok {
		t.Error("a number does something with a single planet")
	}
	w.Step([]protocol.Command{landCommand(localPlayer, last.Body, last.Spot)})
	zones = landingZones(land(), localPlayer)
	if z, ok := landingZoneOf(land(), localPlayer); !ok || z.Body != last.Body || !z.Chosen {
		t.Errorf("chose %d, the view goes to %d", last.Body, z.Body)
	}
	if title, _ := landingText(zones[0], zones, "Enter"); !strings.Contains(title, "ON") {
		t.Errorf("the banner says %q", title)
	}
}
