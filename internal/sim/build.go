package sim

// updateConstruction executes build orders and factory queues for one tick:
// placement validation, construction progress (throttled by the economy),
// and spawning finished units.
//
// Owned by Lane B (#7). Kickoff stub: does nothing yet. Use SpawnUnit for new
// structures (set Built = 0) and for factory output.
func (w *World) updateConstruction() {}

// collectBuilds returns this tick's builds in progress, sorted by Builder ID,
// each with its full-speed econ.Request. updateEconomy grants them a Factor.
//
// Owned by Lane B (#7). Stub until builders exist: no builds.
func (w *World) collectBuilds() []BuildJob { return w.builds[:0] }
