package main

import (
	"flag"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
)

// effectsFlag sets animations and effects for this run alone, for pictures and
// timings of what each of them does and costs (Settings > Graphics, Animation
// and Effects).
var effectsFlag map[string]string

func init() {
	flag.Func("effects", "for this run, instead of the settings' changes: animations and effects such as 'legs=off,shadows=basic,particles=few' (a wrong name lists them all)", func(s string) (err error) {
		effectsFlag, err = client.ParseEffects(s)
		return err
	})
}
