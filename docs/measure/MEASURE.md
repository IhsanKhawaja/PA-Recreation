# The last commit before the Mac app: what to run on the Mac

Only building, running and recording the game. Install nothing and leave the player's settings file and installed app
alone. Results go to branch `measure-results/final-check-2`, in `docs/measure/results/<short commit>/`, with a short
`README.md`. Same Mac, same settings file S and same rules as `measure/final-check`. Three runs, about one minute.

```sh
go build -o /tmp/orbitfall-final2 ./cmd/game
for k in tiny large titans; do
  /tmp/orbitfall-final2 -mute -settings S -seed 5 -horde $k -horde-cam army -look high -perf 15 -perf-out R/$k-army-high.txt -screenshot R/$k-army-high.png -fog=false
done
```
