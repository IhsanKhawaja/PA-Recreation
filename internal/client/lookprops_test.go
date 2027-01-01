package client

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// propsApp looks at grassy land with no window, on High.
func propsApp(t *testing.T) (*App, *lookRenderer) {
	t.Helper()
	cfg := sim.DefaultConfig()
	cfg.Seed = 5
	td, _ := sim.New(cfg).Terrain(1)
	r := &lookRenderer{q: QualityHigh, bodies: map[protocol.BodyID]*lookBody{1: {
		surf: lookgen.NewSurface(td, geo.NewLocator(td.Cells, td.Neighbors, td.Triangles), 1),
		td:   &td,
	}}}
	for i := range r.rocks {
		r.rocks[i].parts = make([]rl.Mesh, 1)
	}
	for i := range r.tufts {
		r.tufts[i].parts = make([]rl.Mesh, 1)
	}
	a := &App{look: r, focus: 1}
	for i, c := range td.Cells {
		if r.focus = c.Scale(td.Heights[i]); i%50 == 0 && td.Heights[i] > td.SeaLevel+1 && grassAt(r) > 200 {
			return a, r
		}
	}
	t.Fatal("no grass on this planet")
	return nil, nil
}

func grassAt(r *lookRenderer) int {
	n := 0
	for _, g := range findProps(r.bodies[1].surf, 1, r.focus, lookGrassReach, 1, nil).grass {
		n += len(g)
	}
	return n
}

// settle waits for the search that is running.
func (p *props) settle() {
	l := <-p.done
	p.done <- l
}

func TestPropsFollowTheView(t *testing.T) {
	a, r := propsApp(t)
	p := &r.props
	r.updateProps(a, 0, false)
	if p.shown || !p.busy {
		t.Fatal("the first grass comes from a search in the background")
	}
	p.settle()
	r.updateProps(a, 0, false)
	want := len(r.grassB.data)
	if !p.shown || p.busy || want != grassAt(r) {
		t.Fatalf("shown %v, busy %v, %d tufts, want %d", p.shown, p.busy, want, grassAt(r))
	}

	// A building goes up on a tuft, and a bigger one during that search.
	tuft := findProps(r.bodies[1].surf, 1, r.focus, lookGrassReach, 1, nil).grass[0][0]
	at := mathx.Vec3{X: float64(tuft.M12), Y: float64(tuft.M13), Z: float64(tuft.M14)}
	house := func(r float64) unitView {
		return unitView{ground: at, info: protocol.DefInfo{Kind: protocol.DefStructure, Radius: r}, state: protocol.UnitState{Body: 1}}
	}
	a.units = append(a.units, house(8))
	p.stale = true
	r.updateProps(a, 0, false)
	if !p.busy || !p.shown {
		t.Fatal("grass stays while new grass is looked for")
	}
	a.units = append(a.units, house(30))
	p.stale = true
	p.settle()
	r.updateProps(a, 0, false)
	one := len(r.grassB.data)
	if one >= want || !p.busy {
		t.Fatalf("%d tufts beside a building, %d without; the second building's search is on: %v", one, want, p.busy)
	}
	p.settle()
	r.updateProps(a, 0, false)
	if two := len(r.grassB.data); two >= one || p.busy {
		t.Fatalf("%d tufts beside two buildings, %d beside one", two, one)
	}

	// Away on another body and back: what was there shows at once.
	a.focus = 2
	r.updateProps(a, 0, false)
	if p.shown {
		t.Fatal("this body's grass on another one")
	}
	a.focus = 1
	r.updateProps(a, 0, false)
	if !p.shown || p.busy {
		t.Fatal("nothing changed, so the grass is still good")
	}
	r.focus = r.focus.Add(r.focus.AnyPerp().Norm().Scale(propMove + 1))
	r.updateProps(a, 0, true)
	if p.at != r.focus || p.busy {
		t.Fatal("a recording waits for the grass around the new spot")
	}
}

// TestPropsOfAnotherPlanet drops the planet during a search, as loading the
// next match does: the search must not answer to the new one.
func TestPropsOfAnotherPlanet(t *testing.T) {
	a, r := propsApp(t)
	for range 3 {
		r.updateProps(a, 0, false)
		old := r.props.done
		r.forgetProps()
		r.updateProps(a, 0, false)
		if r.props.done == old || r.props.shown {
			t.Fatal("the new planet waits for the old one's grass")
		}
		<-old // answered, so nothing hangs
		p := &r.props
		p.settle()
		r.forgetProps()
	}
}
