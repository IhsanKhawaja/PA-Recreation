package ai

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// swarmAfter plays a swarm against somebody who does nothing and who can't be killed.
func swarmAfter(ticks uint64, quiet uint64, easy bool) (*Player, map[int]int) {
	w, d, p := against(Swarm, quiet, Absurd)
	if easy {
		p.skill, p.rests = warEasy, map[protocol.EntityID]uint64{}
	}
	sizes := map[int]int{} // of the waves, as they leave
	for w.Tick() < ticks {
		c := w.Unit(w.Players[0].Commander)
		c.Health = c.Def.MaxHealth
		n := p.waves
		if d.Step(nil); p.waves > n {
			sizes[p.waves], _, _ = p.members(p.waves)
		}
	}
	return p, sizes
}

// A swarm is many cheap units: after ten minutes at least a hundred have been made, hardly
// any of what walks costs more than an Arclight, its waves grow to more than 40, and it has no
// laser towers, no healers and nothing advanced, but more factories than others.
func TestSwarmIsManyAndCheap(t *testing.T) {
	t.Parallel()
	p, sizes := swarmAfter(10*1200, 0, false)
	most := 0
	for _, n := range sizes {
		most = max(most, n)
	}
	if p.produced < 150 || most < 40 || sizes[1] < 12 {
		t.Errorf("%d units made, waves %v", p.produced, sizes)
	}
	cheap, dear := 0, 0
	for i := range p.army {
		if s := &p.army[i]; s.layer == protocol.LayerLand && defs.Get(s.def).Cost.Metal <= 110 {
			cheap++
		} else if s.layer == protocol.LayerLand {
			dear++
		}
	}
	if cheap < 20*dear || cheap == 0 {
		t.Errorf("%d cheap units and %d dear ones", cheap, dear)
	}
	if n := p.count(defs.BotFactory) + p.count(defs.VehicleFactory); n < 4 || p.count(defs.BotFactory) <= p.count(defs.VehicleFactory) {
		t.Errorf("%d land factories, %d of them for bots", n, p.count(defs.BotFactory))
	}
	if p.count(defs.DefenseTurret) > 0 || p.healersMade > 0 || p.advFabs > 0 || p.myStrike > 0 {
		t.Errorf("%d towers, %d healers, %d advanced builders, %d laser satellites", p.count(defs.DefenseTurret), p.healersMade, p.advFabs, p.myStrike)
	}
}

// An easy one keeps to an easy one's limits: few factories, a small army, small waves.
func TestEasySwarmStaysSmall(t *testing.T) {
	t.Parallel()
	p, sizes := swarmAfter(13*1200, 10*1200, true)
	metal := 0.0
	for i := range p.army {
		metal += defs.Get(p.army[i].def).Cost.Metal
	}
	if n := p.count(defs.BotFactory) + p.count(defs.VehicleFactory); n > warEasy.factories || metal > warEasy.army+13*warEasy.armyMore {
		t.Errorf("%d factories, an army worth %.0f", n, metal)
	}
	if len(sizes) == 0 || float64(sizes[1])*defs.Get(defs.BotRaider).Cost.Metal > warEasy.waveMost*1.5+110 {
		t.Errorf("waves: %v", sizes)
	}
}

// How many factories a swarm wants follows from what it earns, and what its airfields eat is
// not there for them.
func TestSwarmFactoriesFollowIncome(t *testing.T) {
	p := &Player{style: Swarm, mine: map[protocol.DefID]int{}}
	p.metal = protocol.Resource{Income: 90, Capacity: 1500}
	poor := p.swarmFactories()
	p.metal.Income = 180
	rich := p.swarmFactories()
	p.mine[defs.AirFactory] = 2
	if flying := p.swarmFactories(); poor != 6 || rich != 12 || flying != 10 {
		t.Errorf("%d at 90 a second, %d at 180, %d with two airfields", poor, rich, flying)
	}
	p.metal.Income = 1e4
	if n := p.swarmFactories(); n != swarmMost {
		t.Errorf("%d of at most %d", n, swarmMost)
	}
	p.skill = warEasy
	if n := p.swarmFactories(); n != warEasy.factories {
		t.Errorf("an easy one wants %d", n)
	}
}
