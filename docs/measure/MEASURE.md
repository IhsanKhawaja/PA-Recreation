# First launch speed test: what to measure on the Mac

Only building and running the game. Results go to branch `measure-results/first-quality`, in
`docs/measure/results/<short commit>/`, as a short `README.md` (which Mac and macOS, and the printed lines).

The game times itself on its main menu when its settings file doesn't exist yet. Use only throwaway settings files as
below; the player's own settings file must stay as it is. Each run opens the main menu, prints one line that starts
with `first launch:` after a few seconds, and then stays open: stop that run by its process id once the line is there
(or after 20 seconds). Don't click or press anything. The window should be in front and nothing else heavy running.
Five runs, about a minute.

```sh
go build -o /tmp/orbitfall-fq ./cmd/game && mkdir -p /tmp/orbitfall-fq-settings
```

Runs 1 to 5, one after the other, with `N` from 1 to 5 (the file must not exist before the run):

```sh
/tmp/orbitfall-fq -settings /tmp/orbitfall-fq-settings/runN.json
```

Say in the README for each run: the printed line, the `quality` in `runN.json` afterwards, and roughly how long after
the window opened the line came. If nothing is printed, say so and give the program's whole output.
