# The detailed look: Low and High graphics

On `experiment/look-test`, not merged. Every unit, building, the ground, the sky and the effects have a new
look, made entirely in code. The original look is still there as Classic.

## Try it

```sh
go run ./cmd/game                       # opens in the saved quality, High by default
go run ./cmd/game -look classic         # or low, high: overrides the setting for one run
```

**Settings > Graphics > Quality** switches between Classic, Low and High while the game runs. If the graphics
card can't run a level, the game falls back to the next simpler one and says so.

**Tile outlines**, just below it, shows or hides the hex tiles, in the new look too.

For pictures and clips:

- `-look-shot tank|factory|base|rts` stages the test scene; `war|war-low|war-base|war-top|fleet` a battle.
  `clip` and `film` move through them.
- `-demo-match 7.8` lets the AI play every side, starting 7.8 minutes in; the camera follows the fighting.
- `-record DIR -frames N` writes one PNG per 1/60 s of game time; `-record-from N` skips the first N.
- `-demo-lineup -lineup-sheet DIR` saves a close-up of every model.
- `-demo-quality low,high,classic` switches while running and prints the loading times.
- `-look-scale 1` turns High's supersampling off.

## How it works

No new dependency, no model or texture files, nothing by anyone else.

- `internal/client/lookgen` builds the models, textures and finer ground. Pure Go, no raylib. A model is a
  function: `All` maps each def to one. `kit.go` has the shared parts (tracks, legs, guns, engines). Every
  model comes in three detail levels with soft shading baked into its corners.
- `lookunits.go` draws them, posed by the game's existing animation rig (`anim.go`). The two lighter levels
  are built at start; the finest is built in the background the first time a unit comes close.
- `lookinst.go` sends a whole pass of units to the graphics card in one upload.
- `lookfx.go` is the effects: explosions, smoke, sparks, wreckage, scorch marks, muzzle flashes, trails,
  wakes, dust and engine flames, with up to eight moving lights.
- `graphics.go` loads and frees everything that depends on the quality.

**High** has shadow maps, physically based materials, HDR with bloom and a film tone curve, ambient occlusion,
supersampling (less in a bigger window, so the cost stays about the same), swaying grass, clouds that cast
shadows and animated water. **Low** has the same models at lower detail, one cheap shader, flat shadows and
fewer particles; no grass or clouds.

A unit's state is in its matrix: how much is built (it fills in from the ground up), damage (soot, then smoke
and fire) and team color.

## Speed (M5 Pro, 1280x800, no frame cap)

| Scene | Classic | Low | High |
|---|---|---|---|
| Real match between two AIs, about 120 units | 5.8 ms, 172 FPS | 1.7 ms, 583 FPS | 6.5 ms, 155 FPS |
| 500 mixed units, from far (`-dist 3.2`) | 9.4 ms, 106 FPS | 4.0 ms, 247 FPS | 9.0 ms, 112 FPS |
| 500 mixed units, close (`-dist 1.5`) | 11.0 ms, 91 FPS | 2.5 ms, 394 FPS | 7.6 ms, 131 FPS |
| The staged battle, five close views | not measured | 6.3 to 6.4 ms, 155 to 160 FPS | 9.6 to 11.6 ms, 87 to 105 FPS |

In a 1728x980 window the match runs at 521 FPS on Low and 145 on High. Loading takes 0.5 s for Low and 0.8 s
for High. The times leave out the finest models, which a recording builds before it draws them; in play they
are built in the background.

Full tables: `experiment/look-test-results`. **Only this Mac was measured. Low has not run on a weak computer.**

## Limits

- It reads as a polished indie game, not AAA. OpenGL 4.1 on the Mac has no compute shaders, and AAA models are
  sculpted by teams.
- Every new unit now needs a model function in `lookgen`. Until it has one it borrows its chassis' fallback.
- No trees. Water does not mirror units. The panels and icons keep their old style.
- Classic still sends ground decals corner by corner; `-fast` fixes that with the same picture and could
  become the default.

## Needs Ihsan before it can merge

`CLAUDE.md` says "Art: primitive shapes only … No asset pipeline yet." Agents don't edit that file. Proposed:

> - Art: models, textures and ground are generated in Go (`internal/client/lookgen`), colored by team, with
>   three detail levels. Low and High settings; Low must stay as fast as the old look. No asset files from
>   anyone else without asking first.
