package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// How the computers play in a -demo-match, for pictures of their styles.
var (
	styleFlag = flag.String("demo-styles", "", "with -demo-match: how the computers play, in the players' order: "+strings.Join(ai.StyleNames[:], ", "))
	styleLook = flag.String("demo-look-at", "", "with -demo-match: the camera stays over player 1's 'base', or the thing of this def ID that is closest to player 2's commander, or 'most:' and a def ID for where most of them are")
)

func demoStyles() (out []uint8) {
	for _, f := range strings.FieldsFunc(*styleFlag, func(r rune) bool { return r == ',' }) {
		i := slices.Index(ai.StyleNames[:], f)
		if i < 0 {
			fmt.Fprintf(os.Stderr, "-demo-styles: no style %q\n", f)
			os.Exit(2)
		}
		out = append(out, uint8(i))
	}
	return out
}

// lookAtStyle turns the camera to what -demo-look-at says.
func lookAtStyle(w *sim.World, yaw, pitch *float64) {
	if *styleLook == "" {
		return
	}
	var at mathx.Vec3
	foe := w.Unit(w.Players[1].Commander)
	if c := w.Unit(w.Players[0].Commander); c != nil {
		at = c.Pos
	}
	id, most := strings.CutPrefix(*styleLook, "most:")
	var all []mathx.Vec3
	best := math.Inf(1)
	for _, u := range w.Units {
		if u.Owner != 1 || u.Body != 1 || u.Def.ID != protocol.DefID(id) || u.Built < 1 {
			continue
		}
		all = append(all, u.Pos)
		if foe != nil && !most && u.Pos.Sub(foe.Pos).Len() < best {
			best, at = u.Pos.Sub(foe.Pos).Len(), u.Pos
		}
	}
	crowd := 0
	for _, a := range all {
		n := 0
		for _, b := range all {
			if a.Sub(b).Len() < 80 {
				n++
			}
		}
		if most && n > crowd {
			crowd, at = n, a
		}
	}
	dir := at.Norm()
	*yaw, *pitch = math.Atan2(dir.Z, dir.X), math.Asin(dir.Y)
	fmt.Printf("%d of %s, %.0f from the enemy commander\n", len(all), *styleLook, best)
}
