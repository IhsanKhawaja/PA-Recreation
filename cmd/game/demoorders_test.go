package main

import (
	"fmt"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// TestDemoOrders runs -demo-orders headless: the raider still has its 4
// waypoints, the group its move, and the attackers their attack order.
func TestDemoOrders(t *testing.T) {
	for _, useAI := range aiModes {
		for _, group := range []int{6, 60} {
			t.Run(fmt.Sprintf("ai=%v/group=%d", useAI, group), func(t *testing.T) {
				world, game, _ := newGame(1, useAI, true, true)
				if _, ok := demoOrders(world, game, group); !ok {
					t.Fatal("demoOrders failed")
				}
				notOver(t, world)
				kinds := map[protocol.OrderKind]int{}
				raiderQueue, tanksMoving := 0, 0
				for _, u := range game.Snapshot().Units {
					if u.Owner != world.Players[0].ID {
						continue
					}
					for _, o := range u.OrderQueue {
						kinds[o.Kind]++
					}
					switch {
					case u.Def == defs.BotRaider:
						raiderQueue = len(u.OrderQueue)
					case u.Def == defs.VehicleTank && len(u.OrderQueue) > 0 && u.OrderQueue[0].Kind == protocol.OrderMove:
						tanksMoving++
					}
				}
				if raiderQueue != 4 {
					t.Errorf("raider has %d queued orders, want 4", raiderQueue)
				}
				if tanksMoving != group {
					t.Errorf("%d tanks moving, want %d", tanksMoving, group)
				}
				if kinds[protocol.OrderAttack] != 2 || kinds[protocol.OrderAttackMove] != 1 {
					t.Errorf("order kinds %v, want 2 attack and 1 attack-move", kinds)
				}
			})
		}
	}
}

// TestDemoSelection runs -demo-selection headless: the mix and the combat
// units are all there for the selection panel to group.
func TestDemoSelection(t *testing.T) {
	for _, useAI := range aiModes {
		t.Run(fmt.Sprintf("ai=%v", useAI), func(t *testing.T) {
			world, game, _ := newGame(1, useAI, true, true)
			if _, ok := demoSelection(world, game, 60); !ok {
				t.Fatal("demoSelection failed")
			}
			notOver(t, world)
			n := countOwn(world, game)
			if n[defs.BotFabricator] != 2 || n[defs.AirFabricator] != 1 || n[defs.BotFactory] != 1 || n[defs.Commander] != 1 {
				t.Errorf("mix = %v", n)
			}
			if got := n[defs.VehicleTank] + n[defs.BotRaider] + n[defs.BotHeavy] + n[defs.VehicleScout]; got != 60 {
				t.Errorf("%d combat units, want 60", got)
			}
		})
	}
}
