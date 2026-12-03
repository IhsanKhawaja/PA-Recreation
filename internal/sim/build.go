package sim

// updateConstruction executes build orders and factory queues for one tick:
// placement validation, construction progress (throttled by the economy),
// and spawning finished units.
//
// Owned by Lane B (#7). Kickoff stub: does nothing yet. Use SpawnUnit for new
// structures (set Built = 0) and for factory output.
func (w *World) updateConstruction() {}
