package ai

import "github.com/IhsanKhawaja/PA-Recreation/internal/protocol"

// The Titan (AI-12) races to a titan, which leaves with everybody the moment it is
// finished, and then to the next one.
func titanHabits() habits {
	return habits{
		fabs: 7, fabEvery: 1, turrets: 4, turretsEarly: true, advTurrets: 3, scrapperEvery: scrapperEvery,
		firstWave: 4000, waveStep: 1000, waveCap: 6000, waveIncome: 30, waveWait: 600 * 20, hold: 1.2, easyTimes: 1,
		advExtractors: 8, advFactories: 2, advIncome: 75, titan: never, silo: 400,
		airfields: noAirfields, works: (*Player).raceWorks,
		race: &race{
			prize:    func(*Player) protocol.DefID { return anyTitan },
			upgrades: 5, towers: 5, budget: 100, hands: 10, fabs: 2,
			army: 9000, armyMore: 600,
		},
	}
}
