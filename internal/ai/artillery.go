package ai

func artilleryHabits() habits {
	return habits{
		fabs: wantFabs, fabEvery: 4, turrets: maxTurrets, advTurrets: advTurrets, scrapperEvery: scrapperEvery,
		firstWave: firstWaveMetal, waveStep: waveStepMetal, waveCap: minWaveCap, waveIncome: waveIncome, waveWait: waveWait, hold: holdRatio, easyTimes: 1,
		advExtractors: advExtractors, advFactories: advFactories, advIncome: advIncome, titan: advTitan, silo: siloIncome,
		airfields: noAirfields,
	}
}
