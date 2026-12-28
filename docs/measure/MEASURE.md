# The hitch with four computer players: what to run on the Mac

Only building, running and recording the game. Install nothing and leave the player's settings file and installed app
alone. Results go to branch `measure-results/hitch`, in `docs/measure/results/<short commit>/`, with a short
`README.md`. Same Mac, same settings file S and same rules as `measure/final-check`. Four runs, about three minutes.

Build both versions: `git worktree add /tmp/orbitfall-main 2ab0cfb`, then in it
`go build -o /tmp/orbitfall-before ./cmd/game`, and here `go build -o /tmp/orbitfall-after ./cmd/game`.

```sh
for v in before after; do for t in 7 11; do
  /tmp/orbitfall-$v -mute -settings S -seed 5 -demo-match $t -demo-players 4 -fog=false -demo-sun 40 -look high -perf 30 -perf-out R/match4-$t-$v.txt
done; done
```

In the README, give for each run the "simulation" line and the slowest frames. Remove the worktree afterwards.
