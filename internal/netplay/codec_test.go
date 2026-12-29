package netplay

import (
	"math"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func anyCommand(rng *rand.Rand) protocol.Command {
	c := protocol.Command{Kind: protocol.CommandKind(1 + rng.IntN(int(protocol.CmdLast)))}
	if rng.IntN(2) == 0 {
		c.Target = protocol.EntityID(rng.Uint32())
	}
	if rng.IntN(2) == 0 {
		c.Body = protocol.BodyID(rng.UintN(5))
	}
	if rng.IntN(2) == 0 {
		c.Pos = mathx.V3((rng.Float64()-0.5)*2000, (rng.Float64()-0.5)*2000, 0)
	}
	if rng.IntN(2) == 0 {
		c.Def = "metal_extractor"
	}
	if rng.IntN(2) == 0 {
		c.Count = rng.IntN(maxCount + 1)
	}
	c.Append = rng.IntN(2) == 0
	if rng.IntN(2) == 0 {
		c.Radius = rng.Float64() * 500
	}
	if rng.IntN(2) == 0 {
		c.Pace = rng.Float64() * 90
	}
	if rng.IntN(2) == 0 {
		c.Facing = mathx.V3(rng.Float64()-0.5, rng.Float64()-0.5, rng.Float64()-0.5).Norm()
	}
	if rng.IntN(2) == 0 {
		for _, i := range rng.Perm(rng.IntN(60)) {
			c.Units = append(c.Units, protocol.EntityID(1+i*i))
		}
	}
	return c
}

func TestCommandRoundTrip(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for range 5000 {
		c := anyCommand(rng)
		r := reader{b: appendCommand(nil, &c)}
		got := r.command()
		if err := r.done(); err != nil || !reflect.DeepEqual(got, c) {
			t.Fatalf("sent %+v\ngot  %+v\nerr %v", c, got, err)
		}
	}
}

// Every field of Command crosses, also ones added later: a new field needs a
// place in the codec, or players' games would differ.
func TestEveryFieldCrosses(t *testing.T) {
	full := protocol.Command{Player: 3, Kind: protocol.CmdPatrol, Units: []protocol.EntityID{7, 3, 900}, Target: 5, Body: 2,
		Pos: mathx.V3(1, -2, math.Pi), Def: "tank", Count: 4, Append: true, Radius: 12.5, Facing: mathx.V3(0.6, -0.8, 0), Pace: 11}
	v := reflect.ValueOf(full)
	for i := range v.NumField() {
		if v.Field(i).IsZero() {
			t.Fatalf("Command.%s is new: add it to appendCommand, reader.command and this test", v.Type().Field(i).Name)
		}
	}
	r := reader{b: appendCommand(nil, &full)}
	got := r.command()
	full.Player = 0 // the host's to say
	if !reflect.DeepEqual(got, full) {
		t.Fatalf("got %+v, want %+v", got, full)
	}
}

func TestBadCommandsRefused(t *testing.T) {
	good := protocol.Command{Kind: protocol.CmdMove, Units: []protocol.EntityID{1, 2, 3}, Body: 1, Pos: mathx.V3(1, 2, 3), Radius: 3, Def: "tank"}
	bad := map[string]func(*protocol.Command){
		"NaN":        func(c *protocol.Command) { c.Pos.Y = math.NaN() },
		"infinity":   func(c *protocol.Command) { c.Pos.X = math.Inf(-1) },
		"far":        func(c *protocol.Command) { c.Pos.X = 1e9 },
		"radius":     func(c *protocol.Command) { c.Radius = -1 },
		"NaN radius": func(c *protocol.Command) { c.Radius = math.NaN() },
		"pace":       func(c *protocol.Command) { c.Pace = -1 },
		"facing":     func(c *protocol.Command) { c.Facing.Z = 1.1 },
		"NaN facing": func(c *protocol.Command) { c.Facing.X = math.NaN() },
		"count":      func(c *protocol.Command) { c.Count = maxCount + 1 },
		"negative":   func(c *protocol.Command) { c.Count = -1 },
		"twice":      func(c *protocol.Command) { c.Units = []protocol.EntityID{4, 4} },
		"unit 0":     func(c *protocol.Command) { c.Units = []protocol.EntityID{0} },
		"kind":       func(c *protocol.Command) { c.Kind = protocol.CmdLast + 1 },
		"no kind":    func(c *protocol.Command) { c.Kind = 0 },
		"long name":  func(c *protocol.Command) { c.Def = protocol.DefID(make([]byte, maxDef+1)) },
		"too many units": func(c *protocol.Command) {
			c.Units = nil
			for i := range maxUnits + 1 {
				c.Units = append(c.Units, protocol.EntityID(i+1))
			}
		},
	}
	for name, change := range bad {
		c := good
		change(&c)
		r := reader{b: appendCommand(nil, &c)}
		if r.command(); r.done() == nil {
			t.Errorf("%s: accepted", name)
		}
		if fixed, ok := tidy(c); ok { // what is sent is never refused
			r := reader{b: appendCommand(nil, &fixed)}
			if r.command(); r.done() != nil {
				t.Errorf("%s: tidied, but refused: %v", name, r.err)
			}
		}
	}
	b := appendCommand(nil, &good)
	for n := range b { // cut anywhere
		r := reader{b: b[:n]}
		if r.command(); r.done() == nil {
			t.Errorf("accepted with %d of %d bytes", n, len(b))
		}
	}
}

// A thousand units told to move is one order of about two kilobytes.
func TestArmyIsCheap(t *testing.T) {
	c := protocol.Command{Kind: protocol.CmdMove, Body: 1, Pos: mathx.V3(1, 2, 3)}
	for i := range 1000 {
		c.Units = append(c.Units, protocol.EntityID(5000+i*3))
	}
	if n := len(appendCommand(nil, &c)); n > 2100 {
		t.Fatalf("%d bytes for an order to 1000 units", n)
	}
}

func FuzzCommand(f *testing.F) {
	rng := rand.New(rand.NewPCG(3, 4))
	for range 50 {
		c := anyCommand(rng)
		f.Add(appendCommand(nil, &c))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		r := reader{b: b}
		c := r.command()
		if r.err != nil {
			return
		}
		again := reader{b: appendCommand(nil, &c)}
		if got := again.command(); again.done() != nil || !reflect.DeepEqual(got, c) {
			t.Fatalf("%+v came back as %+v (%v)", c, got, again.err)
		}
	})
}
