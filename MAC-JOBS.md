# Jobs for the Mac (branch mac/halley, never merged)

This branch is `sim/planet-smashing` and this file. Work in a clone or worktree of its own, beside the one that films.
Write the results into `MAC-RESULTS.md` at the top of this branch, one section per job as soon as it is done, commit and push
after each. Say which Mac and which commit. Filming comes first when both want the graphics card; jobs 1 to 3 need none.

    git fetch origin && git checkout mac/halley && git pull
    go build -o /tmp/sb ./cmd/simbench && go build -o /tmp/orb ./cmd/game
    git worktree add /tmp/orb-main origin/main && (cd /tmp/orb-main && go build -o /tmp/sb-main ./cmd/simbench && go build -o /tmp/orb-main-game ./cmd/game)

## 1. All tests

    go vet ./... && gofmt -l cmd internal && go test -count=1 ./... 2>&1 | grep -v "no test files" | tee /tmp/tests.txt

Wanted: pass or fail for each package, and the whole text of every failure. A failure that is plainly in a test may be fixed in a commit of its own.

## 2. Matches with belts and moons (the most important one)

    M() { n=$1; shift; /tmp/sb -ai all "$@" > /tmp/m-$n.txt 2>&1; }
    M rain-hard       -planet "Stone Rain" -starts 1,3 -seeds 1-24 -ticks 72000 -levels hard,hard &
    M rain-absurd     -planet "Stone Rain" -starts 1,3 -seeds 1-24 -ticks 72000 -levels absurd,absurd &
    M rain-same       -planet "Stone Rain" -seeds 1-24 -ticks 72000 -levels relentless,relentless &
    wait
    M two-apart       -planets 5 -starts apart -seeds 1-24 -ticks 72000 -levels relentless,hard &
    M four-apart      -planets 6 -starts apart -players 4 -seeds 1-16 -ticks 84000 &
    M three-apart     -planets 5 -starts apart -players 3 -seeds 1-16 -ticks 84000 -levels absurd,absurd,absurd &
    wait
    for f in /tmp/m-*.txt; do echo "== $f"; grep "^wins\|^length (\|^planet engines\|unfinished" $f; grep -o "p[0-9] begins an engine on body [0-9]* at [0-9.]*\|p[0-9] sends body [0-9]* into [0-9]* at [0-9.]*\|body [0-9]* hits [0-9]* at [0-9.]*\|body [0-9]* is stopped at [0-9.]*" $f; done | tee /tmp/matches.txt

Wanted: all of `/tmp/matches.txt`, and any panic or unfinished match.

## 3. The usual 40 matches, old against new

    /tmp/sb-main -ai all -seeds 1-40 -ticks 40000 > /tmp/old.txt & /tmp/sb -ai all -seeds 1-40 -ticks 40000 > /tmp/new.txt; wait
    diff /tmp/old.txt /tmp/new.txt && echo same

Wanted: "same", or the lines that differ.

## 4. Speed (after the films; nothing else running, the window in front)

`-settings` is a new file with `{"vsync":false,"fps_cap":0}`, so that nothing of the player's own settings is read or changed.

    for q in low high; do
      for b in none belt; do
        x=""; [ $b = belt ] && x='-planet "Stone Rain"'
        eval /tmp/orb -mute -settings /tmp/perf.json -seed 5 $x -horde tiny -horde-cam army -look $q -perf 20 -perf-out /tmp/p-tiny-$b-$q.txt
        eval /tmp/orb -mute -settings /tmp/perf.json -seed 5 $x -horde titans -horde-cam army -look $q -fog=false -perf 20 -perf-out /tmp/p-titans-$b-$q.txt
      done
      /tmp/orb-main-game -mute -settings /tmp/perf.json -seed 5 -horde tiny -horde-cam army -look $q -perf 20 -perf-out /tmp/p-tiny-main-$q.txt
      /tmp/orb -mute -settings /tmp/perf.json -planet "Stone Rain" -ai=false -fog=false -demo-engine moon -demo-engine-at 2 -demo-engine-cam body -look $q -perf 40 -perf-out /tmp/p-smash-$q.txt
    done

Wanted: frames a second and the slowest frame of each. The last one has the whole flight (32 s) and the crash in it: the slowest
second there is the number that matters.

## 5. Jobs 1 and 2 once more, on the code of this commit (before job 4)

The first matches showed that asteroids of one belt blocked each other's way for ever, and that is fixed here. Pull, build `/tmp/sb`
again and run job 2 again with the same commands; if job 2 was still running on the old code, stop it and keep what there is under "old code".
Job 1 again too. Job 3 needs no second run if it says "same": tell me if it doesn't.

## 6. Film first: the second round of film/halley (see FILM-ON-MAC.md there, "Second round")

Then job 4 (speed) and job 1 (tests) on the code of this commit. Job 5 may finish on the code that it runs on.

## 7. Don't wait for the matches to film

The films step frame by frame, so they look the same while the matches run. Please stop only the waiting film queue, start the
twelve Halley takes right now beside the running matches, and put them in the artifact as soon as they are done. The matches go on as they are.

## 8. New flights: film first, then tests, matches and speed again (this replaces what is left of jobs 2 to 6)

The flights and the drawing changed on the user's notes, so stop whatever still runs for mac/halley on older code and write down what there
is. Then, on the code of this commit: first the third round of film/halley (FILM-ON-MAC.md there, "Third round"), then job 1, job 3,
job 2 (all six sets) and job 4. Push after each. In job 4 the flight takes 12 s now.
