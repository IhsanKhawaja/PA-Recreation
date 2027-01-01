# Horde speed test: what to measure on the Mac

Only building, running and recording the game. Results go to branch `measure-results/horde`, in
`docs/measure/results/<short commit>/`, with a `README.md` that says which Mac, macOS and settings were used.

```sh
go build -o /tmp/orbitfall-horde ./cmd/game && go build -o /tmp/simbench-horde ./cmd/simbench
```

`G` is `/tmp/orbitfall-horde -mute -settings S -seed 5`, where `S` is the baseline settings file (vsync off, `fps_cap`
0, MSAA on, 1280x800). `R` is the results folder. Every run times itself, writes its report to `-perf-out` and quits.
Nothing else heavy should be running, and the window should be in front.

## 1. The battles

40 seconds each: the armies march at each other, then fight at full strength while the wrecks pile up. 18 runs, about
14 minutes. The same commands as round 1, so the numbers compare.

```sh
for q in high low; do for cam in army front close; do
  G -horde tiny   -horde-cam $cam -look $q -perf 40 -perf-out R/tiny-$cam-$q.txt   -screenshot R/tiny-$cam-$q.png
  G -horde large  -horde-cam $cam -look $q -perf 40 -perf-out R/large-$cam-$q.txt  -screenshot R/large-$cam-$q.png
  G -horde titans -horde-cam $cam -look $q -perf 40 -perf-out R/titans-$cam-$q.txt -screenshot R/titans-$cam-$q.png -fog=false
done; done
```

## 2. The hard cases

```sh
# A battle that has raged for a minute and a half, with its wrecks and without them.
for q in high low; do for k in tiny titans; do
  G -horde $k -horde-cam army -look $q -fog=false -horde-warm 90 -perf 10 -perf-out R/$k-late-$q.txt
  G -horde $k -horde-cam army -look $q -fog=false -horde-warm 90 -perf 10 -perf-skip wrecks -perf-out R/$k-late-$q-no-wrecks.txt
done; done

# The whole army selected, and the computer commanding the enemy.
G -horde tiny -horde-cam front -look high -horde-warm 12 -horde-select -perf 15 -perf-out R/tiny-front-high-selected.txt
G -horde tiny -horde-cam army  -look high -horde-warm 12 -horde-ai     -perf 15 -perf-out R/tiny-army-high-ai.txt

# Full screen: F is S with "fullscreen": true. Say in the README what size the reports' first lines give.
for k in tiny titans; do
  /tmp/orbitfall-horde -mute -settings F -seed 5 -horde $k -horde-cam front -look high -fog=false -horde-warm 12 -perf 10 -perf-out R/$k-full-high.txt
  /tmp/orbitfall-horde -mute -settings F -seed 5 -horde $k -horde-cam front -look low  -fog=false -horde-warm 12 -perf 10 -perf-out R/$k-full-low.txt
done

# Ordinary matches between computer opponents: two armies, and four.
G -demo-match 7.8 -fog=false -demo-sun 40 -look high -perf 20 -perf-out R/match-high.txt
G -demo-match 7 -demo-players 4 -fog=false -demo-sun 40 -look high -perf 20 -perf-out R/match4-high.txt

/tmp/simbench-horde -seed 5 -horde tiny,large,titans -ticks 800 > R/sim.txt
```

## Explosions in a horde

Since the smoke of flying wreckage no longer takes every particle, a battle of 1,000 shows its explosions, which cover
far more of the screen than before. Run this on main and on the branch. 12 runs of 20 s for each, about 5 minutes. The
missile comes down 3 s in. Target: no second under 60 FPS.

```sh
for q in high low; do for cam in army front close; do
  G -horde tiny   -horde-cam $cam -look $q -fog=false -horde-warm 12 -horde-nuke 3 -perf 20 -perf-out R/nuke-tiny-$cam-$q.txt
  G -horde titans -horde-cam $cam -look $q -fog=false -horde-warm 12 -horde-nuke 3 -perf 20 -perf-out R/nuke-titans-$cam-$q.txt
done; done
```

## Units that move like the real thing

Feet that stand, hulls that tilt, weight, 32 settings, and savings to pay for them. `A` is main at 0230708, `B` is this
branch; both as above, with settings file `S` (vsync off, no FPS cap, MSAA on, 1280x800, High). Results go to branch
`measure-results/motion-2`, folder `docs/measure/results/motion-2/`, with a README that says which Mac and macOS.

```sh
git worktree add /tmp/orbitfall-main 0230708
(cd /tmp/orbitfall-main && go build -o /tmp/A ./cmd/game && go build -o /tmp/simA ./cmd/simbench)
go build -o /tmp/B ./cmd/game && go build -o /tmp/simB ./cmd/simbench
```

Before and after, moving and fighting. 40 runs of 15 s, about 16 minutes. Target: no second under 60 FPS.

```sh
for g in A B; do for q in high low; do for run in {tiny,large,titans}:{army,front,close} colossi:army; do
  k=${run%:*} cam=${run#*:}
  /tmp/$g -mute -settings S -seed 5 -horde $k -horde-cam $cam -look $q -fog=false -horde-warm 8 -perf 15 -perf-out R/$g-$k-$cam-$q.txt
done; done; done
/tmp/simA -seed 5 -horde tiny,large,titans,colossi -ticks 800 > R/simA.txt
/tmp/simB -seed 5 -horde tiny,large,titans,colossi -ticks 800 > R/simB.txt
```

What the settings are worth, 7 runs of 10 s:

```sh
b() { /tmp/B -mute -settings S -seed 5 -horde tiny -horde-cam front -look high -fog=false -horde-warm 8 -perf 10 -perf-out R/set-$1.txt -effects "$2"; }
b all ""
b motion-off  "legs=swing only,tilt=off,suspension=off,recoil=off,tracks=off,far_motion=near only"
b shadows-basic "shadows=basic"
b shadows-off "shadows=off"
b picture-off "contact_shadows=off,glow=off,clouds=off,grass=off,smoothing=off"
b effects-few "particles=few,smoke=thin,lights=off,dust=off,sparks=off,debris=off"
b everything-off "legs=swing only,tilt=off,suspension=off,recoil=off,tracks=off,far_motion=near only,shadows=off,contact_shadows=off,glow=off,clouds=off,grass=off,smoothing=off,particles=few,smoke=thin,lights=off,dust=off,sparks=off,debris=off,pebbles=off,plants=near,wrecks=near,unit_detail=low"
```

The first round (M5 Pro, 29 Dec 2026, main 47f9653 against b12e690, branch `measure-results/motion`): no second under 60 FPS
in 40 runs. High gained 2 to 17 FPS, except titans from near (4 and 11 slower), where units out of view were drawn as well.
Low lost 23 to 28 FPS in the largest crowds, to motion too small to see. Both are fixed since, and Low draws its unit shadows
into a map of its own now, so the round above is due again.

## A huge army selected

What is painted for a selection is worked out beside the drawing now, and drawn in a few calls. `A` is main at e6b5696, `B` is main with
that change; both on Low and as above (`S`: vsync off, no FPS cap, MSAA on, 1280x800). 14 runs of 15 s in each of two rounds, the second one
backwards, about 13 minutes in all. Report the FPS and the parts `marks`, `panels`, `input`, `models` and `present` of each run.

```sh
run() { /tmp/$1 -mute -settings S -seed 5 -fog=false -horde-warm 8 -perf 15 -perf-out R/$1-$2-$3.txt "${@:4}"; }
all() {
  for g in $2; do run $g titans $1 -horde titans -horde-cam army -look low; done
  for g in $2; do run $g titans-selected $1 -horde titans -horde-cam army -look low -horde-select; done
  for g in $2; do run $g titans-line $1 -horde titans -horde-cam army -look low -horde-select -horde-line; done
  for g in $2; do run $g titans-close $1 -horde titans -horde-cam close -look low -horde-select; done
  for g in $2; do run $g titans-high $1 -horde titans -horde-cam army -look high -horde-select; done
  for g in $2; do run $g tiny $1 -horde tiny -horde-cam army -look low; done
  for g in $2; do run $g tiny-selected $1 -horde tiny -horde-cam army -look low -horde-select; done
}
all 1 "A B"; all 2 "B A"
```

## Eight colors

Players and teams go up to eight. `-horde-owners 8` splits the same armies over eight players, half of them on each side.
On the cloud machine that took as long as two owners, with 227 draw calls against 194 on Low. 4 runs of 15 s; target: no
second under 60 FPS, and no slower than two owners.

```sh
for o in 2 8; do for k in tiny titans; do
  G -horde $k -horde-owners $o -horde-cam army -look high -fog=false -horde-warm 8 -perf 15 -perf-out R/owners$o-$k-high.txt
done; done
/tmp/simbench-horde -seed 5 -horde tiny,large,titans -horde-owners 8 -ticks 800 > R/sim-owners8.txt
```

## More players

Players and teams go up to 32. What a step of the game takes in whole matches between computers, for the 50 ms that there are, and the memory:

```sh
go build -o /tmp/simbench ./cmd/simbench
/tmp/simbench -ai all -times -stop -ticks 96000 -players 16 -teams 2x8 -planets 6 -starts any -seed 10
/tmp/simbench -ai all -times -stop -ticks 96000 -players 24 -teams 2x12 -planets 4 -seed 14
/tmp/simbench -ai all -times -stop -ticks 96000 -players 32 -teams 2x16 -planets 6 -seed 16
/tmp/simbench -ai all -times -stop -ticks 96000 -players 32 -teams 8x4 -planets 16 -seed 18
/tmp/simbench -ai all -times -stop -ticks 96000 -players 32 -planets 8 -starts any -seed 20
```

On a cloud computer with four cores and nothing else running (Dec 31):

| | 10 minutes in | 15 minutes in | most memory, whole match |
|---|---|---|---|
| 16 on two teams | 2,798 units, 6.7 ms (1 in 100 over 20) | 3,278 units, 11.1 ms (25) | 1.1 GB |
| 24 on two teams | 2,968 units, 9.8 ms (26) | 3,651 units, 13.5 ms (33) | 2.3 GB |
| 32 on two teams | 4,177 units, 15.5 ms (40) | 4,786 units, 23.5 ms (54) | 2.0 GB |
| 32 on eight teams, 16 planets | 2,304 units, 8.3 ms (27) | | 1.8 GB |

Drawing: `-horde tiny -horde-owners 32` as under "Eight colors", against 2. On the same computer, without a graphics card, a frame of 1,000 small units takes 835 ms with 32 owners and 792 with 2 (main: 806).
Target on a player's computer: no second under 60 FPS with 32 colors, and no mean step over 25 ms with 24 players on two teams.

## Icons by distance

Every unit now has its own distance at which it is an icon, tested each frame. `A` is main at 222ffd3, `B` is main with that change; both as
above (`S`: vsync off, no FPS cap, MSAA on, 1280x800). `-horde-dist` is new and puts the camera that many planet radii from the middle of the
planet, so `A` can only do the runs without it. 12 runs of 15 s, and 4 of `B` alone. Target: no second under 60 FPS, `B` no slower than `A`.

```sh
for g in A B; do for q in low high; do for k in tiny large titans; do
  /tmp/$g -mute -settings S -seed 5 -horde $k -horde-cam army -look $q -fog=false -horde-warm 8 -perf 15 -perf-out R/icons-$g-$k-$q.txt
done; done; done
for q in low high; do for k in tiny titans; do
  /tmp/B -mute -settings S -seed 5 -horde $k -horde-dist 2.6 -look $q -fog=false -horde-warm 8 -perf 15 -perf-out R/icons-far-$k-$q.txt
done; done
```

## Cheaper panels

The panels go to the graphics card in one piece now. `A` is main at 21a4e71, `B` is main with that change; both as above (`S`: vsync off, no FPS
cap, MSAA on, 1280x800). Compare `panels` and `present` together: raylib sent the last of the panels in `present`, and now all of it is in `panels`.
12 runs of 15 s. Target: the two together at least 0.12 ms less than `A`.

```sh
for r in 1 2; do for g in A B; do
  /tmp/$g -mute -settings S -seed 5 -horde titans -horde-cam army -look low -fog=false -horde-warm 8 -perf 15 -perf-out R/panels-$g-low-$r.txt
  /tmp/$g -mute -settings S -seed 5 -horde titans -horde-cam army -look low -fog=false -horde-warm 8 -horde-select -perf 15 -perf-out R/panels-$g-selected-$r.txt
  /tmp/$g -mute -settings S -seed 5 -horde titans -horde-cam army -look high -fog=false -horde-warm 8 -horde-select -perf 15 -perf-out R/panels-$g-high-$r.txt
done; done
```

## Ten thousand

Two crowds of Firecrackers run into each other and blow up. `A` is main at 5e494b7 with `-horde bombs` (54a2acb), `B` is main with
the changes for 10,000 units, simulation and client; both as above (`S`: vsync off, no FPS cap, MSAA on, 1280x800). 16 runs of 15 s and two of the
simulation alone. Report the FPS, the worst frame, the mean tick and the parts `changes`, `units`, `models`, `shadows` and `present`. Target for `B`:
no second under 60 FPS with 6,000, no tick over 50 ms with 10,000.

```sh
for g in A B; do for n in 3000 5000; do for cam in army front; do for q in low high; do
  /tmp/$g -mute -settings S -seed 5 -horde bombs -horde-n $n -horde-cam $cam -look $q -horde-warm 2 -perf 15 -perf-out R/bombs-$g-$n-$cam-$q.txt
done; done; done; done
for g in A B; do /tmp/sim$g -seed 5 -horde bombs -horde-n 5000 -ticks 400 > R/sim-bombs-$g.txt; done
```

## Icons at one size

Icons are smaller and lie on models that are drawn farther out. `A` is main at 5e494b7, `B` is main with that change; both as above (`S`: vsync off,
no FPS cap, MSAA on, 1280x800). 16 runs of 15 s. Target: no second under 60 FPS, `B` within 3% of `A`.

```sh
for g in A B; do for q in low high; do for k in tiny titans; do
  /tmp/$g -mute -settings S -seed 5 -horde $k -horde-cam army -look $q -fog=false -horde-warm 8 -perf 15 -perf-out R/one-size-$g-$k-$q.txt
  /tmp/$g -mute -settings S -seed 5 -horde $k -horde-dist 2.6 -look $q -fog=false -horde-warm 8 -perf 15 -perf-out R/one-size-$g-$k-far-$q.txt
done; done; done
```

## Settings

What the longest frame is when settings open, at each tab and when changes apply. `A` is branch `measure/settings-before` (main at 5e494b7 with
only the timing added), `B` is branch `client/settings-apply`. Settings file `S` as above, once with `quality` high and once low, in the window size that is
played in. Each run opens the game, goes through the settings twice by itself, prints a list and quits, in well under a minute. Report both columns.

```sh
for g in A B; do for q in high low; do
  /tmp/$g -settings S -seed 5 -look $q -settings-tour > R/$g-menu-$q.txt
  /tmp/$g -settings S -seed 5 -look $q -horde titans -horde-warm 5 -settings-tour > R/$g-titans-$q.txt
done; done
```
