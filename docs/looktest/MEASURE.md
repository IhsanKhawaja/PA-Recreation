# Look test: what to measure on the Mac

Only building, running and recording the game. Build with `go build -o /tmp/orbitfall-look ./cmd/game`
and run it as `G` below, from the same machine state as the baseline (vsync off, `fps_cap` 0, MSAA on).
Results go in `docs/looktest/results/` on `experiment/look-test-results`.

`S` is the baseline's settings file. `S2` is the same with `"resolution":"2560x1440"`.

## 1. Same scene as the baseline (three runs each, note the printed average)

```sh
for L in classic low high; do for D in 3.2 1.5; do
  G -settings S -fakeunits 500 -dist $D -frames 300 -look $L -screenshot OUT.png
done; done
```

## 2. An army of only the two remade models, by daylight (two runs each)

```sh
G -settings S -fakeunits 500 -fake-detailed -demo-sun 40 -fog=false -dist 1.5 -frames 300 -look low  -screenshot OUT.png
G -settings S -fakeunits 500 -fake-detailed -demo-sun 40 -fog=false -dist 1.5 -frames 300 -look high -screenshot OUT.png
G -settings S -fakeunits 500 -fake-detailed -demo-sun 40 -fog=false -dist 1.5 -frames 300 -look high -look-scale 1 -screenshot OUT.png
G -settings S -fakeunits 1500 -fake-detailed -demo-sun 40 -fog=false -dist 1.5 -frames 300 -look high -screenshot OUT.png
```

## 3. A bigger window (two runs each)

```sh
G -settings S2 -fakeunits 500 -fake-detailed -demo-sun 40 -fog=false -dist 1.5 -frames 300 -look high -screenshot OUT.png
G -settings S2 -fakeunits 500 -fake-detailed -demo-sun 40 -fog=false -dist 1.5 -frames 300 -look high -look-scale 1 -screenshot OUT.png
G -settings S2 -fakeunits 500 -fake-detailed -demo-sun 40 -fog=false -dist 1.5 -frames 300 -look low -screenshot OUT.png
```

Note the real window size it got.

## 4. The staged scene (one run each: a picture and a frame time)

```sh
for L in classic low high; do for V in tank factory base rts; do
  G -settings S -mute -ai=false -fog=false -moon=false -clean -look $L -look-shot $V -frames 300 -screenshot $L-$V.png
done; done
```

## 5. The clip

```sh
G -settings S -mute -ai=false -fog=false -moon=false -clean -look high -look-shot clip -frames 1200 -record DIR
```

It writes 1200 numbered PNGs (`f00001.png` ...), each exactly 1/60 s after the last. Join them into a 60 fps
H.264 mp4 with whatever is already on the Mac (nothing new installed), commit only the mp4, and delete the
PNGs. If there is no encoder, skip this step and say so. Also say how long the loading screen took (from
launch to the first frame) with `-look high`.
