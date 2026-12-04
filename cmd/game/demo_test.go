package main

import (
	"fmt"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// These tests run each -demo-* flag's setup headless (no window) on the
// default seed, so a balance change that stops a screenshot demo from
// reaching its state fails here instead of silently giving a wrong capture.
// -demo-place and -demo-pause are client-only (nothing runs before the
// window opens), so they have nothing to check here.

// countOwn counts player 1's finished units of each def in game's snapshot.
func countOwn(world *sim.World, game client.Sim) map[protocol.DefID]int {
	n := map[protocol.DefID]int{}
	for _, u := range game.Snapshot().Units {
		if u.Owner == world.Players[0].ID && u.Built >= 1 {
			n[u.Def]++
		}
	}
	return n
}

// notOver fails t if the game has ended (a demo meant to show play lost).
func notOver(t *testing.T, world *sim.World) {
	t.Helper()
	if over, winner, tick := world.GameOver(); over {
		t.Fatalf("game over at tick %d (winner %d)", tick, winner)
	}
}

// aiModes are the -ai settings each demo must work with: the default (on)
// and -ai=false, which the README suggests for some demos.
var aiModes = []bool{true, false}

func TestDemoFactory(t *testing.T) {
	for _, useAI := range aiModes {
		t.Run(fmt.Sprintf("ai=%v", useAI), func(t *testing.T) {
			world, game, _ := newGame(1, useAI, true, true)
			if _, ok := demoFactory(world, game, 2); !ok {
				t.Fatal("demoFactory failed")
			}
			notOver(t, world)
			if n := countOwn(world, game)[defs.BotFactory]; n != 2 {
				t.Fatalf("%d finished bot factories, want 2", n)
			}
		})
	}
}

func TestDemoUnfinishedFactory(t *testing.T) {
	for _, useAI := range aiModes {
		t.Run(fmt.Sprintf("ai=%v", useAI), func(t *testing.T) {
			world, game, _ := newGame(1, useAI, true, true)
			if _, ok := demoUnfinishedFactory(world, game); !ok {
				t.Fatal("demoUnfinishedFactory failed")
			}
			notOver(t, world)
			found := false
			for _, u := range game.Snapshot().Units {
				if u.Owner == world.Players[0].ID && u.Def == defs.BotFactory {
					found = true
					if u.Built >= 1 || len(u.Queue) != 3 {
						t.Fatalf("factory built %.2f queue %v, want unfinished with 3 queued", u.Built, u.Queue)
					}
				}
			}
			if !found {
				t.Fatal("no bot factory")
			}
		})
	}
}

func TestDemoBuilders(t *testing.T) {
	for _, useAI := range aiModes {
		t.Run(fmt.Sprintf("ai=%v", useAI), func(t *testing.T) {
			world, game, _ := newGame(1, useAI, true, true)
			if _, ok := demoBuilders(world, game); !ok {
				t.Fatal("demoBuilders failed")
			}
			notOver(t, world)
			if n := countOwn(world, game)[defs.BotFabricator]; n < 1 {
				t.Fatal("no finished bot fabricator")
			}
		})
	}
}

func TestDemoBeams(t *testing.T) {
	for _, mode := range []string{"full", "low"} {
		for _, useAI := range aiModes {
			t.Run(fmt.Sprintf("%s/ai=%v", mode, useAI), func(t *testing.T) {
				world, game, _ := newGame(1, useAI, true, true)
				if _, ok := demoBeams(world, game, mode); !ok {
					t.Fatal("demoBeams failed")
				}
				notOver(t, world)
				s := game.Snapshot()
				p := world.Players[0].ID
				building := 0
				for _, u := range s.Units {
					if u.Owner == p && u.Building != 0 {
						building++
					}
				}
				if building < 4 {
					t.Fatalf("%d units building, want 4", building)
				}
				eff := 1.0
				for _, ps := range s.Players {
					if ps.ID == p {
						eff = min(ps.Metal.Efficiency, ps.Energy.Efficiency)
					}
				}
				if mode == "full" && eff < 1 || mode == "low" && eff >= 0.6 {
					t.Fatalf("efficiency %.2f in mode %s", eff, mode)
				}
			})
		}
	}
}

func TestDemoShots(t *testing.T) {
	for _, useAI := range aiModes {
		t.Run(fmt.Sprintf("ai=%v", useAI), func(t *testing.T) {
			world, game, _ := newGame(1, useAI, true, true)
			if _, ok := demoShots(world, game); !ok {
				t.Fatal("demoShots failed")
			}
			notOver(t, world)
			if n := len(game.Snapshot().Projectiles); n < 3 {
				t.Fatalf("%d shots in flight, want a volley of 3+", n)
			}
		})
	}
}

// TestDemoAim: all three tanks are alive and at least two of player 1's
// turreted units are aiming at something (A2's screenshot needs both).
func TestDemoAim(t *testing.T) {
	for _, useAI := range aiModes {
		t.Run(fmt.Sprintf("ai=%v", useAI), func(t *testing.T) {
			world, game, _ := newGame(1, useAI, true, true)
			if _, ok := demoAim(world, game); !ok {
				t.Fatal("demoAim failed")
			}
			notOver(t, world)
			p := world.Players[0].ID
			aiming, tanks := 0, 0
			for _, u := range game.Snapshot().Units {
				if u.Owner != p {
					continue
				}
				if u.Def == defs.VehicleTank {
					tanks++
				}
				if (u.Def == defs.VehicleTank || u.Def == defs.DefenseTurret) && u.WeaponTarget != 0 {
					aiming++
				}
			}
			if tanks != 3 || aiming < 2 {
				t.Fatalf("%d tanks, %d turrets aiming; want 3 tanks and 2+ aiming", tanks, aiming)
			}
		})
	}
}

// TestDemoAir uses -ai=false only, as the README says: the units take ~5
// minutes to build, and with the AI on its raiders may already be picking
// off player 1's.
func TestDemoAir(t *testing.T) {
	for _, useAI := range []bool{false} {
		t.Run(fmt.Sprintf("ai=%v", useAI), func(t *testing.T) {
			world, game, _ := newGame(1, useAI, true, true)
			if _, ok := demoAir(world, game); !ok {
				t.Fatal("demoAir failed")
			}
			notOver(t, world)
			n := countOwn(world, game)
			if n[defs.BotRaider] < 4 || n[defs.AirFighter]+n[defs.AirBomber] < 4 {
				t.Fatalf("raiders %d, air %d; want 4 and 4", n[defs.BotRaider], n[defs.AirFighter]+n[defs.AirBomber])
			}
		})
	}
}

func TestDemoOrbital(t *testing.T) {
	for _, useAI := range aiModes {
		t.Run(fmt.Sprintf("ai=%v", useAI), func(t *testing.T) {
			world, game, _ := newGame(1, useAI, true, true)
			if _, ok := demoOrbital(world, game); !ok {
				t.Fatal("demoOrbital failed")
			}
			notOver(t, world)
			orbital := 0
			for _, u := range game.Snapshot().Units {
				if u.Owner == world.Players[0].ID && u.Layer == protocol.LayerOrbital {
					orbital++
				}
			}
			if orbital != len(demoOrbitalUnits) {
				t.Fatalf("%d orbital units, want %d", orbital, len(demoOrbitalUnits))
			}
			if countOwn(world, game)[defs.OrbitalLauncher] != 1 {
				t.Fatal("no finished orbital launcher")
			}
		})
	}
}

func TestDemoTransfer(t *testing.T) {
	for _, stage := range []string{"transit", "landed", "ready"} {
		t.Run(stage, func(t *testing.T) {
			world, game, _ := newGame(1, true, true, true)
			if _, ok := demoTransfer(world, game, stage); !ok {
				t.Fatal("demoTransfer failed")
			}
			notOver(t, world)
			n := countOwn(world, game)
			switch stage {
			case "ready":
				if n[defs.OrbitalLander] != 1 {
					t.Fatal("no lander")
				}
			case "transit":
				inTransit := false
				for _, u := range world.Units {
					inTransit = inTransit || (u.Owner == world.Players[0].ID && u.InTransit())
				}
				if !inTransit {
					t.Fatal("no unit in transit")
				}
			case "landed":
				onMoon := false
				for _, u := range world.Units {
					onMoon = onMoon || (u.Owner == world.Players[0].ID && u.Body == sim.MoonID && u.Def.ID == defs.BotFabricator)
				}
				if !onMoon {
					t.Fatal("no bot fabricator on the moon")
				}
			}
		})
	}
}

func TestDemoGameOver(t *testing.T) {
	for _, outcome := range []string{"victory", "defeat", "draw"} {
		t.Run(outcome, func(t *testing.T) {
			world, game, _ := newGame(1, true, true, true)
			if _, ok := demoGameOver(world, game, outcome); !ok {
				t.Fatal("demoGameOver failed")
			}
		})
	}
}

// TestDemoBattle covers several seeds, not just the default: a fight must
// be found on each, not only on lucky ones.
func TestDemoBattle(t *testing.T) {
	if testing.Short() {
		t.Skip("plays whole AI games")
	}
	for seed := uint64(1); seed <= 6; seed++ {
		t.Run(fmt.Sprintf("seed=%d", seed), func(t *testing.T) {
			_, _, terrain := newGame(seed, true, true, true)
			home, _ := homeTerrain(terrain)
			newWorld := func() (*sim.World, client.Sim) {
				w, g, _ := newGame(seed, true, true, true)
				return w, g
			}
			world, game, dir, ok := runDemoBattle(newWorld, home, demoBattleMinShots)
			if !ok || dir.Len() < 0.5 {
				t.Fatalf("no fight (ok=%v dir=%v)", ok, dir)
			}
			notOver(t, world)
			if _, n := densestShots(game.Snapshot().Projectiles); n < demoBattleMinShots {
				t.Fatalf("%d shots near one spot, want %d+", n, demoBattleMinShots)
			}
			// The client gets the same fog-filtered view as a normal game
			// (G7): main wraps the returned game in playerView.
			view, ok := playerView(game, true).(fogView)
			if !ok {
				t.Fatalf("demo game %T is not fog-filtered", game)
			}
			if f, all := len(view.Snapshot().Units), len(game.Snapshot().Units); f >= all {
				t.Errorf("fog view shows %d of %d units, want some hidden", f, all)
			}
		})
	}
}

// TestDemoBattleFailure: when no fight is big enough, runDemoBattle reports
// failure and hands back no world, so main exits instead of capturing the
// end of the AI game with an unaimed camera.
func TestDemoBattleFailure(t *testing.T) {
	if testing.Short() {
		t.Skip("plays a whole AI game")
	}
	_, _, terrain := newGame(1, true, true, true)
	home, _ := homeTerrain(terrain)
	newWorld := func() (*sim.World, client.Sim) {
		w, g, _ := newGame(1, true, true, true)
		return w, g
	}
	world, game, _, ok := runDemoBattle(newWorld, home, 1000)
	if ok || world != nil || game != nil {
		t.Fatalf("ok=%v world=%v game=%v, want false, nil, nil", ok, world != nil, game != nil)
	}
}

func TestDemoHolograms(t *testing.T) {
	for _, useAI := range aiModes {
		t.Run(fmt.Sprintf("ai=%v", useAI), func(t *testing.T) {
			world, game, _ := newGame(1, useAI, true, true)
			if _, ok := demoHolograms(world, game); !ok {
				t.Fatal("demoHolograms failed")
			}
			notOver(t, world)
			c := world.Players[0].Commander
			for _, u := range game.Snapshot().Units {
				if u.ID != c {
					continue
				}
				builds := 0
				for _, o := range u.OrderQueue {
					if o.Kind == protocol.OrderBuild && o.Def == defs.EnergyPlant {
						builds++
					}
				}
				if builds != demoHoloPlants || u.Building == 0 {
					t.Fatalf("commander has %d plant orders (building %d), want %d and building", builds, u.Building, demoHoloPlants)
				}
				return
			}
			t.Fatal("commander not in snapshot")
		})
	}
}
