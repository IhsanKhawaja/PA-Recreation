package main

import (
	"flag"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// Starts on several planets, without the menu.
var (
	demoMarks = flag.String("starts", "", `without the menu, with -planets or -planet: the planets to start on, like "1,3", or "all"; with -landing the player chooses one, and -focus says which is in view first`)
	demoOn    = flag.String("start-on", "", `with -starts and without -landing: the planet that each player starts on, in ID order, like "3,1"`)
)

// markStarts marks the planets of -starts on the flags' system.
func markStarts() error {
	if *demoMarks == "" {
		return nil
	}
	if flagPlanet == nil {
		return fmt.Errorf("-starts: say -planets or -planet too")
	}
	marks, err := planetList(*demoMarks)
	if err != nil && *demoMarks != "all" {
		return fmt.Errorf("-starts %s: %w", *demoMarks, err)
	}
	for n := 2; n <= flagPlanet.Bodies(); n++ {
		flagPlanet.SetStart(n, *demoMarks == "all" || slices.Contains(marks, protocol.BodyID(n)))
	}
	return nil
}

// demoStartOn is Config.StartOn from -start-on.
func demoStartOn(cfg *sim.Config) {
	if on, err := planetList(*demoOn); err == nil && *demoOn != "" {
		cfg.StartOn = on
	}
}

func planetList(s string) (out []protocol.BodyID, err error) {
	for _, f := range strings.Split(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil || n < 1 {
			return nil, fmt.Errorf("%q is no planet", f)
		}
		out = append(out, protocol.BodyID(n))
	}
	return out, nil
}
