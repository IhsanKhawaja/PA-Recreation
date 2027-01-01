# Filming the Planet Engines on a Mac

This branch is for filming only and is never merged. It is `sim/planet-smashing` plus the filming tool
(`internal/client/film*.go`, `cmd/game/demofilm*.go`, `film/`).

A film is a script that plays real mouse and key input into the game at exactly 60 frames a second, however fast the
machine draws. So a take is never jerky, and a slow one only takes longer.

## Build

    git fetch origin film/halley && git checkout film/halley && git pull
    go build -o film/orbitfall-film ./cmd/game

Nothing else has to be installed: Go, the Xcode command line tools and ffmpeg. Without ffmpeg `film/encode.swift` does the same.

## One look first (a minute or so)

    film/take.sh far1 60        # draws every 60th frame only, as JPEGs in film/out/far1/

A window of 1280x800 opens and plays by itself. Nobody should move the mouse over it. Look at the 8 pictures: a grey moon with
**six** engines on it, then the view of the system with the sun, and a yellow line from the moon around the sun to a planet.

## Third round (Jan 1, morning): nine new takes

The user's notes on the last clip: the engines must always push from behind, and nothing may slow down near the target. Both are
done: the moon turns, and a close flight takes 12 seconds now, one across the sun 52. So please build again (`rm -f film/orbitfall-film`
first) and make these nine with `CRF=19 film/take.sh NAME`:

| take | what | about |
|---|---|---|
| near1 | the player aims and sends the close moon off | 380 frames |
| near2, near3 | all of its flight from the side | 290 and 360 |
| near4 | the hit | 260 |
| far1 | aim and send the far moon off | 480 |
| far2 | it turns its engines behind it, from the side | 420 |
| far3 | around the sun, six times as fast | 440 |
| far4 | the last seconds, over its shoulder | 360 |
| far5 | the hit | 440 |

Put them into the same private artifact in place of the old ones (take the old far6, far7 and near5 away), **each under 4,000,000
bytes** (a higher CRF where one is over). No need to wait for running matches. Three stills, too: far2 at 5 s, near3 at 3 s, far5 at 3 s.

## Second round (Jan 1, 5:55am Chicago): all twelve once more

The first round looks great. Since then the flights changed a little (a close moon now takes 25 seconds, and asteroids reach each other),
so please build again and make all twelve takes again, in the same way, and put them in place of the old ones in the same private
artifact. The "Loading" picture at the start is gone now. Two things: **each file under 4,000,000 bytes**, because I can't fetch larger
ones. Don't wait for the running matches: the films step frame by frame, so they look the same beside them. (`CRF=21 film/take.sh far7`, and the same for near1 if it is over), and the three stills once more.

## The takes, most wanted first

    for t in far1 far2 far3 far4 far5 far6 far7 near1 near2 near3 near4 near5; do film/take.sh $t || break; done

Each makes `film/out/NAME.mp4` (60 fps, at most 1920 wide) and prints its frames and seconds. Two or three can run side by side if the
graphics card has room. `LOOK=high` is the default and right.

| Take | Length | What it should show |
|---|---|---|
| far1 | about 8 s | Six engines are selected, D opens the view of the system, it zooms out, the pointer goes to planet 1 across the sun: "Ram planet 1 in 2:32". A click, and the time runs at the top |
| far2 | 3.3 s | The engines light up, seen from the ground |
| far3 | about 4 s | The view of the system, 16 times as fast: the moon goes around the sun, the countdown from about 2:25 to 1:18 |
| far4 | about 4 s | The same going on, to 0:11 |
| far5 | 5.5 s | Beside the moon, the planet grows; flames point up, away from it |
| far6 | 3.3 s | By planet 1: the moon comes down on it, cracks run over both |
| far7 | 5 s | The flash, and both break apart |
| near1 | about 6 s | Another system: five engines on a moon, aimed at its own planet: "Ram planet 1 in 0:25" |
| near2, near3 | 6 s each | The last 15 seconds at true speed, with the countdown: the moon falls in an arc, faster and faster |
| near4 | 2.7 s | It hits |
| near5 | 4.3 s | Both break apart |

far4 begins with the picture after far3's last one, and so do far7 after far6, and near3, near4 and near5 each after the one before.

## Checking a take

    ffprobe -v error -show_entries stream=r_frame_rate,nb_frames,width,height -of csv=p=0 film/out/far1.mp4
    ffmpeg -y -loglevel error -i film/out/far1.mp4 -vf "select='not(mod(n,60))',scale=640:-1,tile=4x3" -frames:v 1 film/out/far1-sheet.jpg

- 60/1, and as many frames as the script said it drew.
- The sheet matches the table. No black pictures, no picture without the planets.
- If a file is over 30 MB: `ffmpeg -y -i film/out/X.mp4 -c:v libx264 -preset slow -crf 20 -pix_fmt yuv420p film/out/X-small.mp4`.

## Also wanted

1. Three stills as PNG or JPEG at full size: far1 at about 1 s (the moon with its whole set of engines), far1 at about 6 s (the line around the sun), far7 at about 2 s.
2. How many seconds each take took, so that we know what the Mac can do.

The sound and the cutting are done elsewhere. Commit nothing of `film/out/` (it is ignored).
