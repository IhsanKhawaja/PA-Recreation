package ai

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// The Nuker (AI-12) races to a missile silo, and to missile after missile from then on. Its
// army leaves behind each. Somebody who has seen the silo in time can answer with
// an Aegis Battery: when the Nuker finds nothing worth a missile for a while that a battery
// doesn't cover, it builds a titan besides.
const nukerStuck = 90 * 20 // a missile that is ready for this long has no target (ticks)

func nukerHabits() habits {
	return habits{
		fabs: 7, fabEvery: 1, turrets: 4, turretsEarly: true, advTurrets: 3, scrapperEvery: scrapperEvery,
		firstWave: 4000, waveStep: 1000, waveCap: 6000, waveIncome: 30, waveWait: 600 * 20, hold: 1.2, easyTimes: 1,
		advExtractors: 8, advFactories: 2, advIncome: 75, titan: 300, silo: never,
		airfields: noAirfields, works: (*Player).raceWorks,
		race: &race{
			prize:    nukerPrize,
			upgrades: 3, towers: 4, budget: 100, hands: 10, fabs: 2,
			army: 9000, armyMore: 600,
			launchFrom: 25 * 1200 / 2,
		},
	}
}

func nukerPrize(p *Player) protocol.DefID {
	if p.count(defs.NukeLauncher) < 1 {
		return defs.NukeLauncher
	}
	if p.readyAt > 0 && p.tick >= max(p.readyAt, p.how().race.launchFrom)+nukerStuck {
		return anyTitan
	}
	return ""
}
