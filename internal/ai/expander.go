package ai

// The Expander (AI-12) goes for metal first: builders and extractors everywhere, and
// hardly anything to fight with before leanUntil. An early attack catches it out;
// whoever leaves it alone meets an army that they can't match.
const (
	leanUntil = 13 * 600 // ticks: 6.5 minutes
	leanArmy  = 4        // units it makes before that
)

func expanderHabits() habits {
	h := styles[Balanced]
	h.fabs, h.fabEvery, h.turrets, h.turretsEarly, h.patience = 5, 1, 3, true, 9*1200
	h.firstWave, h.waveStep, h.waveCap = 4000, 1500, 5000
	h.advIncome = 110
	h.saver = func(p *Player) bool {
		return p.tick < leanUntil && p.produced >= leanArmy && p.threats().atBase == 0 && len(p.enemies) == 0
	}
	return h
}
