# Look test: how far the graphics can go

An experiment on `experiment/look-test`, not merged. One tank, one factory and the ground are remade, with
Low and High settings. Without `-look` the game is unchanged.

## Try it

```sh
go run ./cmd/game -look high            # or low; classic is the default
go run ./cmd/game -look high -look-shot tank -ai=false -fog=false -moon=false -clean
```

- `-look-shot tank|factory|base|rts|clip` stages the test scene; `clip@8` holds the clip's camera at 8 s.
- `-look-scale 1` turns High's supersampling off (2 is the default).
- `-fast` gives classic the same speed-ups as Low and High (see below).
- `-record DIR -frames N` writes one PNG per 1/60 s of game time.

## How it works

Everything is made in code: no new dependency, no model or texture files, nothing by anyone else.

- `internal/client/lookgen`: builds the models (beveled solids, three detail levels, soft shading baked
  into the corners), the tiling textures, and the finer ground. Pure Go, no raylib.
- **High:** two shadow maps, physically based materials, HDR with bloom and a film tone curve, ambient
  occlusion, 2x supersampling, swaying grass, clouds with shadows, animated water.
- **Low:** the same models at lower detail, one cheap shader, today's flat shadows, no grass or clouds.

## Speed (M5 Pro, 1280x800, no frame cap)

| Scene | Today | Low | High |
|---|---|---|---|
| 500 mixed units, from far (`-dist 3.2`) | 9.5 ms, 106 FPS | 8.2 ms, 122 FPS | 12.5 ms, 80 FPS |
| 500 mixed units, close (`-dist 1.5`) | 11.0 ms, 91 FPS | 5.7 ms, 177 FPS | 13.1 ms, 77 FPS |
| 1,500 tanks and factories, daylight | 26.7 ms, 37 FPS | 8.5 ms, 118 FPS | 13.0 ms, 77 FPS |
| The staged test scene | 1.8 to 2.1 ms | 2.0 to 2.1 ms | 7.5 to 9.6 ms |

Full tables: `experiment/look-test-results`. Frame times were taken on a fake army that stands still, without
the simulation's own cost in a real match. **Only this Mac was measured.** Low has not run on a weak computer.

### The speed-up works for today's look too

Most of a frame went into preparing, not drawing: the light pools under units went to the graphics card one
corner at a time, and units outside the view or behind the planet were drawn as well. With `-fast`, classic
goes from 106 to 149 FPS from far and from 91 to 201 FPS close, with the picture unchanged (0 pixels
differed in two test scenes, compared under software rendering). It could be merged on its own.

## How close to AAA

It reads as a polished indie game, not AAA. What is missing:

- Only 2 of 27 models are remade; the rest are still primitives, under the new light.
- Tracks don't roll, and explosions, smoke and muzzle flashes are the old ones.
- No trees, no distant cloud layer, metal spots are still plain pads.
- The hex grid on the ground is gone in the new look. Whether it should come back, for example while placing
  buildings, is open.
- Low or High is a flag, not in Settings yet.

The hard ceiling is OpenGL 4.1 on the Mac: no compute shaders, so none of the techniques recent AAA games lean on
(millions of triangles per model, traced lighting, modern upscaling). The other is art: AAA models are
sculpted by teams.

## Size of the whole job (an estimate)

This test took under an hour of agent time. All 25 remaining models, effects, the settings screen and tuning
look like 6 to 10 agent hours. After that, every new unit also needs a detailed model.

## Needs Ihsan if it goes ahead

`CLAUDE.md` says "Art: primitive shapes only … No asset pipeline yet." Agents don't edit that file. Proposed:

> - Art: models, textures and ground are generated in Go (`internal/client/lookgen`), colored by team, with
>   three detail levels. Low and High settings; Low must stay as fast as the old look. No asset files from
>   anyone else without asking first.
