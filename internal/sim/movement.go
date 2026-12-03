package sim

// updateMovement executes movement orders for one tick.
//
// Owned by Lane A (#2, #3, #4). Kickoff stub: does nothing yet, so units
// with Move orders stay put. Helpers available: surfaceRadius (snapping per
// layer), Unit.Cell as the geo hint, Body.Terrain (CellAtFrom, HeightAtFrom,
// WaterAt, Neighbors), TickDT, Def.Speed and Def.Radius.
func (w *World) updateMovement() {}
