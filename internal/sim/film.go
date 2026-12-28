package sim

// Hold keeps a unit's weapon from firing for this many seconds (for filming).
func (u *Unit) Hold(secs float64) { u.combat.cooldown = int32(secs * TickRate) }
