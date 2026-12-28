# Open asks for Ihsan

Values I had to guess because I couldn't find them in PA's data. Check one against the game or
the PA wiki, fix it in `internal/sim/defs/defs.go` (and `docs/PA_UNITS.md` section 10), and
delete the row. Agents: add a row whenever you guess a number.

| What | Guess | Why | Verify at |
|---|---|---|---|
| Sight ranges, all units | 1.3 x weapon range | PA vision radii found but several are shorter than our weapon ranges, so not applied | Section 10 of `docs/PA_UNITS.md`, with G7 |
| Bomb scatter, Anvil | each bomb lands up to 6 from its aim point | PA lists a spread angle for its low bombing passes, which we don't have | https://palobby.com/units/unit/bomber |
| Bomb range, Anvil | 50 | PA's bombers pass over at range 10; ours hovers | same |
| Splash falloff, all weapons | a straight line from full to zero | palobby lists the two radii, not the curve between them | In game |
