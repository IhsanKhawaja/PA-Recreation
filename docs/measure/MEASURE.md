# The latest main at the army sizes: what to run on the Mac

Only building, running and recording the game. Install nothing and leave the player's settings file and installed app
alone. Results go to branch `measure-results/final-check`, in `docs/measure/results/<short commit>/`, with a short
`README.md`. Same Mac, same settings file S and same rules as the horde rounds (vsync off, `fps_cap` 0, MSAA on,
1280x800, window in front, nothing heavy running).

```sh
go build -o /tmp/orbitfall-final ./cmd/game
```

`G` is `/tmp/orbitfall-final -mute -settings S`, and `R` is the results folder. Eleven runs, about five minutes.

```sh
for q in high low; do
  for k in tiny large titans colossi; do
    G -seed 5 -horde $k -horde-cam army -look $q -perf 25 -perf-out R/$k-army-$q.txt -screenshot R/$k-army-$q.png -fog=false
  done
done
# Ordinary matches between computer opponents: two armies, four armies, and four on four planets.
G -seed 5 -demo-match 7.8 -fog=false -demo-sun 40 -look high -perf 20 -perf-out R/match-high.txt -screenshot R/match-high.png
G -seed 5 -demo-match 7 -demo-players 4 -fog=false -demo-sun 40 -look high -perf 20 -perf-out R/match4-high.txt -screenshot R/match4-high.png
G -seed 5 -demo-match 7 -demo-players 4 -bodies 4 -fog=false -demo-sun 40 -look high -perf 20 -perf-out R/match4-bodies4-high.txt -screenshot R/match4-bodies4-high.png
```
