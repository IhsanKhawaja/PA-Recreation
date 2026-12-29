package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
)

// Playing and filming a match (branch film/full-match, not for main).
var (
	playLog   = flag.String("play-log", "", "play the match whose hand is in this file (internal/client/play.go)")
	playLive  = flag.String("play-live", "", "with -play-log: go on after it, with orders from the files in this folder")
	playOut   = flag.String("play-film", "", "with -play-log: film it into this video")
	playFrom  = flag.Int("play-from", 1, "with -play-film: the first frame")
	playTo    = flag.Int("play-to", 0, "with -play-film: the last frame (0 = the last there is)")
	playEvery = flag.Int("play-every", 1, "with -play-film: only every Nth frame")
	playChunk = flag.Int("play-chunk", 0, "with -play-film: a new video every so many frames (its name needs a %d)")
	playTail  = flag.Bool("play-tail", false, "with -play-film: at the end of the log wait for more")
	playEnc   = flag.String("play-enc", "-c:v libx264 -preset veryfast -crf 14", "with -play-film: ffmpeg's video arguments")
	playSound = flag.String("play-sounds", "", "with -play-log: write what there is to hear into this file")
	playCheck = flag.String("play-check", "", "with -play-log: write the state every ten seconds into this file")
	playSkip  = flag.String("play-skip", "", "with -play-film: leave these parts out, as -perf-skip")
	playWaves = flag.String("play-waves", "", "write the game's sounds into this folder and quit")
	playSize  = flag.String("play-size", "1280x720", "with -play-log: size of the picture")
)

func setupPlay(cfg *client.Config) {
	if *playWaves != "" {
		if err := client.PlaySounds(*playWaves); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	if *playLog == "" {
		return
	}
	fmt.Sscanf(*playSize, "%dx%d", &cfg.Width, &cfg.Height)
	cfg.Audio, cfg.SettingsPath = false, ""
	cfg.Play = &client.PlayConfig{Log: *playLog, Live: *playLive, Out: *playOut, From: *playFrom, To: *playTo, Every: *playEvery, Enc: *playEnc, Chunk: *playChunk, Tail: *playTail, Sound: *playSound, Check: *playCheck, Skip: *playSkip}
}
