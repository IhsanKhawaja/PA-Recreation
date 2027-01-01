package ai

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// How a computer player plays (AI-11), besides how good it is (level.go). A style is a
// set of habits: what it builds first, when it comes and with how much. All of them see
// and earn the same, and go by the same rules.

// Style is how a computer player plays.
type Style uint8

const (
	Balanced  Style = iota // a bit of everything
	Rusher                 // small groups of cheap units, early and often
	Builder                // economy, turrets and technology first, then a big army
	Flyer                  // bombers from an early airfield, and not much on the ground
	Turtle                 // a fortress, and out of it big guns, missiles and a titan (turtle.go)
	Artillery              // guns that creep up to the enemy, and lobbers behind a screen (artillery.go)
	Swarm                  // cheap basic units without end, from more factories than anybody else's (swarm.go)
	Orbiter                // laser satellites as early as can be (orbiter.go)
	Striker                // all its bombers at once at the commander (striker.go)
	Creeper                // laser towers, step by step to the enemy (creeper.go)
	Expander               // metal first, and hardly an army until it has a lot of it (expander.go)
	NumStyles
)

// StyleNames are what the flags of simbench and the game call them.
var StyleNames = [NumStyles]string{"balanced", "rusher", "builder", "flyer", "turtle", "artillery", "swarm", "orbiter", "striker", "creeper", "expander"}

// habits are what sets a style apart. Balanced's are the numbers that the rest of the
// package was tuned with, under their own names.
type habits struct {
	fabs          int     // basic fabricators, more with more income (fabsWanted)
	fabEvery      int     // and one for this many combat units so far
	rush          int     // bot factories as soon as rushExtractors stand, before anything farther off
	turrets       int     // laser towers at the base
	turretsEarly  bool    // ... as the economy grows instead of when there is nothing else to do
	advTurrets    int     // and of the advanced ones
	scrapperEvery int     // see pick
	firstWave     float64 // metal of the first wave
	waveStep      float64 // more with each
	waveCap       float64 // up to this, or what it earns in waveIncome seconds
	waveIncome    float64
	waveWait      uint64  // after this long half of it will do (ticks)
	easyTimes     float64 // an easy one's waves are this many times as big as other easy ones'
	hold          float64 // a wave goes on when it is this many times as strong as what it knows ahead (holdRatio)

	advExtractors, advFactories int     // before the first advanced factory (advance.go)
	advIncome, titan, silo      float64 // metal per second to spend before it, a titan, missiles
	smash                       int64   // it thinks of engines so many ticks later than others, below 0 = sooner (halley.go)

	harass      int                            // metal spots near the enemy a wave looks at before it goes for the commander (rush.go)
	patience    uint64                         // it attacks nobody before this tick, whatever the match says
	noAir       uint64                         // no air factory before this tick, unless the enemy has aircraft
	noSea       uint64                         // the same for a naval factory
	noStrike    uint64                         // no laser satellites before this tick
	noHealers   bool                           // no Welders: they cost more than what they would heal
	orbitAt     uint64                         // from this tick on it wants a launcher without metal to spare for one: two flyers could go on for ever; 0 = never
	orbitSpots  int                            // extractors before satellites; 0 = as many as everybody (orbitAfter)
	orbitIncome float64                        // ... and metal per second
	strikes     int                            // satellites at once, 0 = maxStrike
	snipes      bool                           // they go for the commander from the start
	siege       float64                        // metal per second to spend before the first Siege Cannon, 0 = siegeIncome
	landAt      int                            // extractors before the second land factory
	airEarly    bool                           // the airfield comes before the second land factory
	airfields   func(p *Player) int            // how many air factories, whatever else there is
	nextFactory func(p *Player) protocol.DefID // nil = bots and vehicles in turn

	// What a style does that the numbers above can't say; nil = as everybody does.
	works func(p *Player, b *protocol.UnitState) (protocol.DefID, mathx.Vec3, bool)         // what idle builder b builds before the usual list, if anything (it is asked after advance)
	saver func(p *Player) bool                                                              // whether the factories make no more of the army for now, because something else needs the metal
	camps bool                                                                              // its army waits at its foremost gun (artillery.go)
	picks func(p *Player, f protocol.DefID, combat []protocol.DefID) (protocol.DefID, bool) // what a factory of f makes next of what it could
}

const (
	rushExtractors = 3

	// The first quietWaves waves after a quiet time are at most quietMost times as big as they
	// have to be: everything at once, the moment it is over, would be no first attack but the last.
	quietWaves = 3
	quietMost  = 2.0
)

var styles [NumStyles]habits

// The habits have functions that look at the habits: Go wants that in an init.
func init() {
	styles = [NumStyles]habits{
		Balanced: {
			fabs: wantFabs, fabEvery: 4, turrets: maxTurrets, advTurrets: advTurrets, scrapperEvery: scrapperEvery,
			firstWave: firstWaveMetal, waveStep: waveStepMetal, waveCap: minWaveCap, waveIncome: waveIncome, waveWait: waveWait, hold: holdRatio, easyTimes: 1,
			advExtractors: advExtractors, advFactories: advFactories, advIncome: advIncome, titan: advTitan, silo: siloIncome,
			airfields: noAirfields,
		},
		Rusher: {
			fabs: wantFabs, fabEvery: 6, rush: 2, turrets: 1, advTurrets: 1, scrapperEvery: 2,
			firstWave: 270, waveStep: 135, waveCap: 800, waveIncome: 25, waveWait: 60 * 20, hold: 0.8, easyTimes: 1,
			advExtractors: 11, advFactories: 3, advIncome: 150, titan: 350, silo: 300, harass: 3, noAir: 12 * 1200, noSea: 12 * 1200,
			airfields: noAirfields, picks: (*Player).quickPick,
		},
		Builder: {
			fabs: 3, fabEvery: 2, turrets: 4, turretsEarly: true, advTurrets: 4, scrapperEvery: 12,
			firstWave: 4000, waveStep: 1500, waveCap: 5000, waveIncome: 120, waveWait: 600 * 20, hold: 2, easyTimes: 2,
			advExtractors: advExtractors, advFactories: advFactories, advIncome: 125, titan: 200, silo: 150, patience: 8 * 1200,
			airfields: noAirfields,
		},
		Flyer: {
			fabs: wantFabs, fabEvery: 4, turrets: 3, turretsEarly: true, advTurrets: 2, scrapperEvery: scrapperEvery,
			firstWave: 1500, waveStep: 500, waveCap: 1500, waveIncome: 40, waveWait: waveWait, hold: holdRatio, easyTimes: 1,
			advExtractors: advExtractors, advFactories: 1, advIncome: advIncome, titan: advTitan, silo: 250,
			noSea: 12 * 1200, landAt: 7, orbitAt: 16 * 1200, airEarly: true, airfields: flyerFields, nextFactory: flyerNext,
		},
		Turtle: turtleHabits(), Artillery: artilleryHabits(), Swarm: swarmHabits(),
	}
	// These begin with the habits of others.
	styles[Orbiter], styles[Striker], styles[Creeper], styles[Expander] = orbiterHabits(), strikerHabits(), creeperHabits(), expanderHabits()
	// Who lives in orbit, or sits at home and saves, thinks of engines sooner than who fights all the time.
	for style, minutes := range map[Style]int64{Orbiter: -3, Turtle: -2, Builder: -2, Expander: -2, Artillery: 2, Rusher: 5, Swarm: 5, Creeper: 5} {
		styles[style].smash = minutes * 1200
	}
}

// how are p's habits.
func (p *Player) how() *habits { return &styles[p.style] }

// Playing tells p how the players play and before which tick each doesn't attack, both
// in the order of their IDs as sim.Config has them (nil: Balanced, and right away). It
// returns p.
func (p *Player) Playing(styles []uint8, firstAttacks []uint64) *Player {
	i := int(p.id) - 1
	if i < len(styles) && Style(styles[i]) < NumStyles {
		p.style = Style(styles[i])
	}
	if i < len(firstAttacks) {
		p.firstAttack = firstAttacks[i]
	}
	return p
}

// quiet reports whether it is too early for p to attack anybody. It defends itself,
// builds and looks around all the same.
func (p *Player) quiet() bool { return p.tick < max(p.firstAttack, p.how().patience) }

// earlyTurrets is how many laser towers p wants right now: one for every three
// extractors, if they are its habit.
func (h *habits) earlyTurrets(extractors int) int {
	if !h.turretsEarly {
		return 0
	}
	return min(h.turrets, extractors/3)
}

// saves reports whether p's factories wait for something that its style needs more.
func (p *Player) saves() bool {
	s := p.how().saver
	return s != nil && s(p)
}

func noAirfields(*Player) int { return 0 }

// flyerFields: one with the first land factory, the second soon after.
func flyerFields(p *Player) int {
	switch n := p.extractors(); {
	case p.count(defs.BotFactory) == 0 || n < rushExtractors:
		return 0
	case n < 4:
		return 1
	case n < 9:
		return 2
	}
	return 3
}

// flyerNext: two air factories for each on land.
func flyerNext(p *Player) protocol.DefID {
	bots, vehicles := p.count(defs.BotFactory), p.count(defs.VehicleFactory)
	if p.count(defs.AirFactory) < 2*(bots+vehicles) {
		return defs.AirFactory
	}
	if bots <= vehicles {
		return defs.BotFactory
	}
	return defs.VehicleFactory
}

// suits reports whether advanced factory f is one for p, which has or is getting n: a
// flyer's first is for aircraft.
func (p *Player) suits(f protocol.DefID, n int) bool {
	if p.style == Artillery {
		return f == defs.AdvBotFactory || f == defs.AdvVehicleFactory
	}
	return !p.flies() || n > 0 || defs.Get(f).Layer == protocol.LayerAir || f == defs.AdvAirFactory
}

// fabFrom reports whether p's factory of def makes its fabricators: a flyer's come from
// the airfields once it has one, and are quick to get about.
func (p *Player) fabFrom(def protocol.DefID) bool {
	return !p.flies() || def == defs.AirFactory || p.mine[defs.AirFactory] == 0
}
