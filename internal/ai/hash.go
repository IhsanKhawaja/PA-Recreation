package ai

// Hash is the wrapped sim's state (sim.World.Hash), or 0 if it has none.
func (d *Driver) Hash() uint64 {
	if h, ok := d.sim.(interface{ Hash() uint64 }); ok {
		return h.Hash()
	}
	return 0
}
