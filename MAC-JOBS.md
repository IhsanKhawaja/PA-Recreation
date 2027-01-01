# Jobs for the Mac (branch mac/drone-burner, never merged)

This branch is `units/drone-burner` (the Drone Burner on top of `sim/planet-smashing`) and this file. Work in a clone or
worktree of its own, beside the ones that film. Write the results into `MAC-RESULTS.md` at the top of this branch, one section
per job as soon as it is done, commit and push after each. Say which commit. Filming comes first when both want
the graphics card; jobs 1 to 3 need none and can run side by side.

    git fetch origin && git checkout mac/drone-burner && git pull
    mkdir -p /tmp/db && go build -o /tmp/db/sb ./cmd/simbench && go build -o /tmp/db/orb ./cmd/game
    git worktree add /tmp/db/base origin/sim/planet-smashing && (cd /tmp/db/base && go build -o /tmp/db/sb-base ./cmd/simbench)

## NEW, first of all (Jan 1, the radiation does twice the damage and is a sphere now)

Whatever is left of the old jobs 2 to 4 below is out of date: stop it, and skip it, except that job 4 (speed) comes back once the new
look is in (a commit here will say so). Run these three side by side and push after each. Write to new sections "A", "B" and "C".

    git pull && go build -o /tmp/db/sb ./cmd/simbench

A. The walks, with 720 health and with 3,000:

    ORBITFALL_BURNER_TRIALS=1 go test -timeout 60m -count=1 -run TestBurnerTrials -v ./internal/ai 2>&1 | grep guard > /tmp/db/trials-720.txt &
    ORBITFALL_BURNER_HEALTH=3000 ORBITFALL_BURNER_TRIALS=1 go test -timeout 60m -count=1 -run TestBurnerTrials -v ./internal/ai 2>&1 | grep guard > /tmp/db/trials-3000.txt; wait

Wanted: all of both files.

B. All tests: the two lines of job 1 below.

C. Matches: the first two lines of job 3 below (40 seeds, old against new).

## 1. All tests

    go vet ./... && gofmt -l cmd internal; go test -count=1 ./... 2>&1 | grep -v "no test files" | tee /tmp/db/tests.txt
    go test -race -count=1 -run 'Burner|Fallout|Detonate' ./internal/sim ./internal/ai 2>&1 | tail -5

Wanted: pass or fail for each package, and the whole text of every failure. A failure that is plainly in a test may be fixed in a commit of its own.

## 2. What the Drone Burner does for its price (the most important one)

    ORBITFALL_BURNER_TRIALS=1 go test -timeout 60m -count=1 -run TestBurnerTrials -v ./internal/ai 2>&1 | grep guard | tee /tmp/db/trials.txt
    for s in 1-6 7-12 13-18 19-24; do ORBITFALL_BURNER_GIFT=1 ORBITFALL_BURNER_SWEEP=$s go test -timeout 60m -count=1 -run TestBurnerSweep -v ./internal/ai > /tmp/db/gift-$s.txt 2>&1 & done; wait
    grep -h "all:" /tmp/db/gift-*.txt

Wanted: all of trials.txt, the "all:" lines, and two or three of the single matches' lines.

## 3. Matches

    /tmp/db/sb-base -ai all -seeds 1-40 -ticks 40000 > /tmp/db/old.txt & /tmp/db/sb -ai all -seeds 1-40 -ticks 40000 > /tmp/db/new.txt; wait
    grep -h "^wins\|^length (\|unfinished\|NaN\|panic" /tmp/db/old.txt /tmp/db/new.txt; diff /tmp/db/old.txt /tmp/db/new.txt | head -60
    /tmp/db/sb -ai all -seeds 1-16 -ticks 84000 -players 4 -teams 1122 > /tmp/db/teams.txt & /tmp/db/sb -ai all -planet "Stone Rain" -starts 1,3 -seeds 1-16 -ticks 72000 -levels hard,hard > /tmp/db/rain.txt; wait
    grep -h "^wins\|^length (\|unfinished\|NaN\|panic" /tmp/db/teams.txt /tmp/db/rain.txt

Wanted: those lines. A few of the 40 may differ between old and new, none may be unfinished.

## 4. Speed (after the films; nothing else running, the window in front)

`/tmp/db/perf.json` is a new file with `{"vsync":false,"fps_cap":0}`, so that nothing of the player's own settings is read or changed.

    for q in low high; do for k in tiny large titans; do for n in 0 1 4; do
      /tmp/db/orb -mute -settings /tmp/db/perf.json -seed 5 -horde $k -horde-cam front -fog=false -horde-burners $n -look $q -perf 20 -perf-out /tmp/db/p-$k-$q-$n.txt
    done; done; done

Wanted: frames a second and the slowest frame of each of the 18, in one table. The armies shrink where a blast goes off, so 0 against 1 and 4 says
what the blast itself costs only together with the slowest frame; also run `-perf-skip fallout` with `-horde-burners 4` for each kind on High and give those three.
