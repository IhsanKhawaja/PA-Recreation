package main

import (
	"flag"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
)

// The feature films (internal/client/films.go).
var (
	filmName  = flag.String("film", "", "play this film's script and write its frames to -film-out")
	filmOut   = flag.String("film-out", "", "with -film: the raw RGBA frames go here")
	filmWav   = flag.String("film-wav", "", "with -film: and the sound here")
	filmEvery = flag.Int("film-every", 1, "with -film: draw only every so many frames, for a look")
	filmSeed  = flag.Uint64("film-seed", 1, "with -film: which music and takes")
)

func setupFilm(cfg *client.Config) {
	if *filmName == "" {
		return
	}
	cfg.Film = &client.FilmConfig{Name: *filmName, Out: *filmOut, Wav: *filmWav, Every: *filmEvery, Seed: *filmSeed}
	cfg.RecordDir, cfg.Audio, cfg.ScreenshotFrames = "film", false, 1<<30
}
