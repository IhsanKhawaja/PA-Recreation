# Look test: what to measure on the Mac (round 2)

Only building, running and recording the game. Build with `go build -o /tmp/orbitfall-look ./cmd/game`
and run it as `G` below, from the same machine state as the baseline (vsync off, `fps_cap` 0, MSAA on).
Results go in `docs/looktest/results/` on `experiment/look-test-results`, in a new folder and a new section.
`S` is the baseline's settings file.

Round 1 found that most of a frame at 500 units is not drawing but preparing: the light pools under
units are sent to the graphics card one corner at a time, and units on the far side of the planet are drawn
too. This round measures the fix (`-fast`, always on with Low and High).

## 1. Same scene as the baseline (three runs each)

```sh
for D in 3.2 1.5; do
  G -settings S -fakeunits 500 -dist $D -frames 300 -look classic       -screenshot OUT.png
  G -settings S -fakeunits 500 -dist $D -frames 300 -look classic -fast -screenshot OUT.png
  G -settings S -fakeunits 500 -dist $D -frames 300 -look low           -screenshot OUT.png
  G -settings S -fakeunits 500 -dist $D -frames 300 -look high          -screenshot OUT.png
done
```

## 2. Armies of only the two remade models, by daylight (two runs each)

```sh
for L in low high; do for N in 500 1500; do
  G -settings S -fakeunits $N -fake-detailed -demo-sun 40 -fog=false -dist 1.5 -frames 300 -look $L -screenshot OUT.png
done; done
G -settings S -fakeunits 1500 -fake-detailed -demo-sun 40 -fog=false -dist 1.5 -frames 300 -look classic -screenshot OUT.png
```

## 3. The staged scene (one run each)

```sh
for L in classic low high; do for V in tank factory base rts; do
  G -settings S -mute -ai=false -fog=false -moon=false -clean -look $L -look-shot $V -frames 300 -screenshot $L-$V.png
done; done
```

## 4. The clip again (the camera path and the far clouds changed)

```sh
G -settings S -mute -ai=false -fog=false -moon=false -clean -look high -look-shot clip -frames 1200 -record DIR
```

Join the 1200 PNGs into a 60 fps H.264 mp4 as in round 1, commit only the mp4, and delete the PNGs.
