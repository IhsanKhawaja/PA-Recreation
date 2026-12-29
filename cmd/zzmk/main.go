package main

import (
	"fmt"
	"math"
	"os"

	"github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// writes a planet with everything on it around the first start
func main() {
	s := planetspec.Default().System()
	s.Home.Name, s.Home.Seed = "Plates", 2
	cfg := sim.DefaultConfig()
	cfg.Cliffs = true
	cfg.Planet = &s.Home
	w := sim.New(cfg)
	at := w.StartPositions()[0].Norm()
	fmt.Println(at, math.Asin(at.Y), math.Atan2(at.Z, at.X))
	n := mathx.V3(0, 1, 0).ProjectOnPlane(at).Norm()
	e := n.Cross(at)
	go2 := func(x, z float64) mathx.Vec3 {
		return at.Add(e.Scale(x / 500)).Add(n.Scale(z / 500)).Norm()
	}
	st := s.Home.Stamps
	add := func(t planetspec.Tool, x, z, size, level, turn float64, style uint8) {
		for _, q := range planetspec.Around(go2(x, z), 2) {
			st = st.With(planetspec.Stamp{Tool: t, At: q, Size: size, Level: level, Turn: turn, Style: style})
		}
	}
	P := planetspec.Platform
	add(planetspec.Landing, 0, 0, 40, 0, 0, 0)
	add(planetspec.Deposit, 20, 30, 20, 0, 0, 0)
	add(planetspec.Deposit, -20, 30, 20, 0, 0, 0)
	add(P, 0, 0, 60, -0.5, 0.3, planetspec.Ramps4)
	add(P, 190, 20, 50, 0.2, 0, planetspec.PlateRound|planetspec.Ramps2)
	add(P, -170, 60, 45, -1, 0.5, 0)
	add(planetspec.Trees, 60, 170, 70, 1, 0, 2)
	add(planetspec.Trees, -80, 190, 60, 1, 0, 4)
	add(planetspec.Rocks, -150, -90, 50, 1, 0, 0)
	add(planetspec.Clear, 150, 150, 60, 1, 0, 0)
	add(planetspec.Crater, 100, -170, 70, 0.8, 0, 0)
	add(planetspec.Plateau, -60, -190, 60, 1, 0, 0)
	s.Home.Stamps = st
	if err := s.Save(os.Args[1]); err != nil {
		panic(err)
	}
}
