# Open asks for Ihsan

Values I had to guess because I couldn't find them in PA's data. Check one against the game or
the PA wiki, fix it in `internal/sim/defs/defs.go` (and `docs/PA_UNITS.md` section 10), and
delete the row. Agents: add a row whenever you guess a number.

| What | Guess | Why | Verify at |
|---|---|---|---|
| Metal Storage capacity | +1,000 metal | Kept from R2a; palobby's unit page doesn't list the capacity | PA wiki "Metal Storage", or the PA unit JSON |
| Energy Storage capacity | +3,000 energy | Same. Weak next to the commander's 45,000 | PA wiki "Energy Storage", or the PA unit JSON |
| Energy plant built-in storage | 300 energy | Ours, PA plants store nothing | Probably just delete it |
| Orbital Launcher build rate | 20 | Ours; PA's Orbital Factory is 60 for a bigger tier | https://palobby.com/units/unit/orbital_factory |
| Commander vision radius | 130 (1.3 x range) | palobby had no page for the commander | PA commander JSON `vision_radius` |
| Sight ranges, all units | 1.3 x weapon range | PA vision radii found but several are shorter than our weapon ranges, so not applied | Section 10 of `docs/PA_UNITS.md`, with G7 |
