# The drawing hitch when new models come into view: what to run on the Mac

Only building, running and recording the game. Install nothing and leave the player's settings file and installed app
alone. Results go to branch `measure-results/uploads`, in `docs/measure/results/<short commit>/`, with a short
`README.md`. Same Mac, same settings file S and same rules as `measure/hitch`. Four runs, about two minutes.

"Before" is `2ab0cfb`, the build of the last round (`/tmp/orbitfall-before`); "after" is this commit
(`go build -o /tmp/orbitfall-uploads ./cmd/game`). Matches are the same in both.

```sh
for n in 1 2; do for v in before uploads; do
  /tmp/orbitfall-$v -mute -settings S -seed 5 -demo-match 7 -demo-players 4 -fog=false -demo-sun 40 -look high -perf 15 -perf-out R/match4-$v-$n.txt
done; done
```

In the README, give the slowest frames of each run.
