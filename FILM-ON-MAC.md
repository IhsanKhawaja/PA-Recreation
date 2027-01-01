# Filming the Drone Burner on a Mac

This branch is for filming only and is never merged. It is `units/drone-burner` plus the filming tool
(`internal/client/film*.go`, `cmd/game/demofilm*.go`, `film/`).

A film is a script that plays real mouse and key input into the game at exactly 60 frames a second, however fast the
machine draws. So a take is never jerky, and a slow one only takes longer.

## NEW (Jan 1, about 13:50 UTC): the white sun, film all takes again

The ground no longer glows. What the bomb leaves is a solid white ball of light with a blue edge, and a wide white beam. The player said yes
to this look. Do this before the speed job on mac/drone-burner, or after it if that is running already, never at the same time.

    git pull && go build -o film/orbitfall-film ./cmd/game
    for t in burn7 burn2 burn1 burn3 burn4 burn6 burn5a burn5b; do film/burner.sh $t || break; done

burn7 is new: 6 s from behind the own army, the light comes up before it. **Every mp4 has to come back under 4,000,000 bytes**, or it can't be
fetched: where one is bigger, `ffmpeg -y -i film/out/X.mp4 -c:v libx264 -preset slow -crf 22 -pix_fmt yuv420p -c:a aac -b:a 160k film/out/X-s.mp4`,
with a higher crf until it fits (burn2 may be split into burn2-a and burn2-b at 8 s instead). Publish them as new files of the same private
artifact as before ("Orbitfall Drone Burner takes"), in a folder `sun/`, each as soon as it is there.

## Build

    git fetch origin film/drone-burner && git checkout film/drone-burner && git pull
    go build -o film/orbitfall-film ./cmd/game

## One look first (a minute or so)

    film/burner.sh burn2 120        # draws every 120th frame only, as JPEGs in film/out/burn2/

A window of 1280x800 opens and plays by itself. Nobody should move the mouse over it. The 8 pictures: a red base seen from a tilted
camera with two dark bots in it, a red circle around them and the pointer on the last order button, then a blue beam and a blue circle, and
at the end burnt ground.

## The takes, most wanted first

    for t in burn2 burn1 burn3 burn5a burn5b burn4 burn6; do film/burner.sh $t || break; done

Each makes `film/out/NAME.mp4` (60 fps, at most 1920 wide, with the game's own sound) and prints its frames and seconds. Two or three can run
side by side if the graphics card has room. `LOOK=high` is the default and right.

| Take | Length | What it should show |
|---|---|---|
| burn1 | 5 s | Two bots walk by from the side with the bomb between them, close; four feet that don't slide |
| burn2 | about 16 s | The player's view: the bots are selected, a red circle around them, the pointer goes to **Detonate** in the order buttons and clicks; white-blue blast, blue beam, the circle stays 10 s and the pieces inside its edge go out one by one; then burnt ground |
| burn3 | 6 s | From beside the line: six own tanks drive into the circle and blow up at its edge |
| burn4 | 5 s | The whole planet from space: the blast at the top, and the beam goes up and out of the picture |
| burn5a | 4 s | Over the sea: a red Mauler and a red Drone Burner walk side by side (everything visible) |
| burn5b | 4 s | The same with fog: one red diamond where the Mauler is, and **nothing** where the Drone Burner is |
| burn6 | 6 s | The last three seconds of the circle from a little higher, until it goes out |

## Checking a take

    ffprobe -v error -show_entries stream=r_frame_rate,nb_frames,width,height -of csv=p=0 film/out/burn2.mp4
    ffmpeg -y -loglevel error -i film/out/burn2.mp4 -vf "select='not(mod(n,60))',scale=640:-1,tile=5x4" -frames:v 1 film/out/burn2-sheet.jpg

- 60/1, and as many frames as the script said it drew.
- The sheet matches the table. No black pictures.
- If a file is over 30 MB: `ffmpeg -y -i film/out/X.mp4 -c:v libx264 -preset slow -crf 20 -pix_fmt yuv420p -c:a copy film/out/X-small.mp4`.

## Also wanted

1. The seven takes and their sheets, back as private artifacts.
2. How many seconds each took.

The cutting is done elsewhere. Commit nothing of `film/out/` (it is ignored). Tests and timings are on the branch mac/drone-burner (MAC-JOBS.md).
