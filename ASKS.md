# Open asks for Ihsan

Values I had to guess because I couldn't find them in PA's data. Check one against the game or
the PA wiki, fix it in `internal/sim/defs/defs.go` (and `docs/PA_UNITS.md` section 10), and
delete the row. Agents: add a row whenever you guess a number.

| What | Guess | Why | Verify at |
|---|---|---|---|
| Sight ranges, all units | 1.3 x weapon range | PA vision radii found but several are shorter than our weapon ranges, so not applied | Section 10 of `docs/PA_UNITS.md`, with G7 |
