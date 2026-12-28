# New graphics: what to measure on the Mac (round 4)

Only building, running and recording the game. Build with `go build -o /tmp/orbitfall-look ./cmd/game`
and run it as `G` below, from the same machine state as the baseline (vsync off, `fps_cap` 0, MSAA on).
Results go in `docs/looktest/results/` on `experiment/look-test-results`, in a new folder and a new section.
`S` is the baseline's settings file; `S2` is the same with `"resolution":"1920x1080"`. Pass a copy of `S` in
section 4, which writes to its settings file.

New since round 3: unit instances go to the graphics card in one upload per pass, times leave out models made on demand and the match camera
leaves finished fights. High should now hold 60 FPS in section 3.

## 1. Same scene as the baseline (two runs each)

```sh
for L in classic low high; do for D in 3.2 1.5; do
  G -settings S -fakeunits 500 -dist $D -frames 300 -look $L -screenshot OUT.png
done; done
```

## 2. A real match between two AIs, camera on the fighting (two runs each)

```sh
for L in classic low high; do
  G -settings S  -mute -seed 5 -demo-match 7.8 -fog=false -demo-sun 40 -clean -frames 1200 -look $L -screenshot match-$L.png
  G -settings S2 -mute -seed 5 -demo-match 7.8 -fog=false -demo-sun 40 -clean -frames 1200 -look $L -screenshot match-hd-$L.png
done
```

## 3. The staged battle (one run each)

```sh
for L in low high; do for V in war war-low war-base war-top fleet; do
  G -settings S -mute -ai=false -fog=false -moon=false -clean -look $L -look-shot $V -record-from 150 -frames 450 -screenshot $L-$V.png
done; done
```

## 4. Loading times (one run; keep the printed "loaded in" lines)

```sh
G -settings COPY_OF_S -look classic -screenshot OUT.png -frames 75 -demo-quality low,high,classic,high,low,high
```

## 5. Clips

Each writes numbered PNGs, exactly 1/60 s apart. Join each into a 60 fps H.264 mp4 as before, commit only the
mp4s, and delete the PNGs.

```sh
G -settings S -mute -seed 5 -demo-match 7.8 -fog=false -demo-sun 40 -clean -look high -frames 1680 -record DIR1   # match-high.mp4
G -settings S -mute -seed 5 -demo-match 7.8 -fog=false -demo-sun 40 -clean -look low  -frames 840  -record DIR2   # match-low.mp4
G -settings S -mute -ai=false -fog=false -moon=false -clean -look high -look-shot film -frames 1140 -record DIR3  # battle-high.mp4
G -settings S -mute -ai=false -fog=false -moon=false -clean -look low  -look-shot film -frames 1140 -record DIR4  # battle-low.mp4
```
