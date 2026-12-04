package protocol

import (
	"bytes"
	"encoding/gob"
	"reflect"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The contract must stay plain data: a gob round trip proves there are no
// funcs, channels or unexported state hiding in it.
func roundTrip[T any](t *testing.T, in T) T {
	t.Helper()
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(in); err != nil {
		t.Fatalf("encode: %v", err)
	}
	var out T
	if err := gob.NewDecoder(&buf).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out
}

func TestCommandRoundTrip(t *testing.T) {
	in := Command{
		Player: 1, Kind: CmdBuild, Units: []EntityID{3, 7}, Body: 1,
		Pos: mathx.Vec3{X: 1, Y: 2, Z: 3}, Def: "metal_extractor", Count: 1, Append: true,
	}
	if out := roundTrip(t, in); !reflect.DeepEqual(in, out) {
		t.Fatalf("got %+v want %+v", out, in)
	}
}

func TestSnapshotRoundTrip(t *testing.T) {
	in := Snapshot{
		Tick:   42,
		Bodies: []BodyState{{ID: 1, Pos: mathx.Vec3{X: 10}, Radius: 500}},
		Units: []UnitState{{
			ID: 5, Def: "commander", Owner: 1, Layer: LayerLand, Body: 1,
			Pos: mathx.Vec3{Z: 500}, Forward: mathx.Vec3{X: 1}, Health: 900, MaxHealth: 1000, Built: 1,
		}},
		Players:     []PlayerState{{ID: 1, Metal: Resource{Stored: 100, Capacity: 1000, Income: 5, Demand: 3}, Alive: true, Kills: 4}},
		Projectiles: []ProjectileState{{ID: 9, Owner: 1, Body: 1, Pos: mathx.Vec3{X: 3, Y: 4, Z: 499}, Target: 5}},
	}
	if out := roundTrip(t, in); !reflect.DeepEqual(in, out) {
		t.Fatalf("got %+v want %+v", out, in)
	}
}

func TestTerrainRoundTrip(t *testing.T) {
	in := TerrainData{
		Body: 1, Radius: 500, SeaLevel: 499,
		Cells:   []mathx.Vec3{{X: 1}, {Y: 1}, {Z: 1}},
		Heights: []float64{498, 501, 502}, Water: []bool{true, false, false},
		Triangles: []int32{0, 1, 2}, Neighbors: [][]int32{{1, 2}, {0, 2}, {0, 1}},
		MetalSpots: []int32{2},
	}
	if out := roundTrip(t, in); !reflect.DeepEqual(in, out) {
		t.Fatalf("got %+v want %+v", out, in)
	}
}

func TestDefInfoRoundTrip(t *testing.T) {
	in := []DefInfo{{
		ID: "commander", Name: "Commander", Kind: DefUnit, Layer: LayerLand, Chassis: ChassisSphere,
		Radius: 8, Cost: Cost{Metal: 1000, Energy: 5000}, Builds: []DefID{"metal_extractor"}, Hotkey: "c",
	}}
	if out := roundTrip(t, in); !reflect.DeepEqual(in, out) {
		t.Fatalf("got %+v want %+v", out, in)
	}
}

func TestLayerString(t *testing.T) {
	for l, want := range map[Layer]string{LayerNone: "none", LayerLand: "land", LayerNaval: "naval", LayerAir: "air", LayerOrbital: "orbital"} {
		if got := l.String(); got != want {
			t.Errorf("Layer(%d).String() = %q, want %q", l, got, want)
		}
	}
}

// P1 protocol batch: order queues, follow/delete commands, fog-of-war types
// and resource efficiency must all survive serialization.
func TestP1TypesRoundTrip(t *testing.T) {
	cmds := []Command{
		{Player: 1, Kind: CmdFollow, Units: []EntityID{3, 4}, Target: 9, Append: true},
		{Player: 2, Kind: CmdDeleteStructures, Units: []EntityID{11, 12}},
	}
	if out := roundTrip(t, cmds); !reflect.DeepEqual(cmds, out) {
		t.Fatalf("commands: got %+v want %+v", out, cmds)
	}
	in := Snapshot{
		Tick:   7,
		Viewer: 2,
		Units: []UnitState{{
			ID: 5, Def: "commander", Owner: 2, Layer: LayerLand, Body: 1, Orders: 3, Building: 8,
			OrderQueue: []OrderState{
				{Kind: OrderMove, Body: 1, Pos: mathx.Vec3{X: 500}},
				{Kind: OrderBuild, Body: 1, Pos: mathx.Vec3{Y: 501}, Target: 8, Def: "energy_plant", Facing: mathx.Vec3{Z: 1}},
				{Kind: OrderFollow, Body: 1, Pos: mathx.Vec3{Z: 499}, Target: 6},
			},
		}},
		Players: []PlayerState{{ID: 2, Metal: Resource{Demand: 10, Efficiency: 0.25}, Energy: Resource{Efficiency: 1}, Alive: true}},
		Ghosts: []GhostState{{
			ID: 40, Def: "energy_plant", Owner: 1, Body: 1, Pos: mathx.Vec3{X: 3, Y: 4, Z: 499},
			Forward: mathx.Vec3{Y: 1}, Built: 0.5, LastSeen: 3,
		}},
	}
	if out := roundTrip(t, in); !reflect.DeepEqual(in, out) {
		t.Fatalf("snapshot: got %+v want %+v", out, in)
	}
	defs := []DefInfo{{ID: "vehicle_scout", Kind: DefUnit, VisionRadius: 260}}
	if out := roundTrip(t, defs); !reflect.DeepEqual(defs, out) {
		t.Fatalf("defs: got %+v want %+v", out, defs)
	}
}

// A1: UnitState.WeaponTarget survives a round trip alongside Forward (hull
// facing), which the client keeps separate from the weapon's aim.
func TestWeaponTargetRoundTrip(t *testing.T) {
	in := Snapshot{
		Tick: 11,
		Units: []UnitState{
			{ID: 3, Def: "defense_turret", Owner: 1, Layer: LayerLand, Body: 1, Forward: mathx.Vec3{X: 1}, Built: 1, WeaponTarget: 9},
			{ID: 9, Def: "bot_raider", Owner: 2, Layer: LayerLand, Body: 1, Forward: mathx.Vec3{Y: 1}, Built: 1},
		},
	}
	if out := roundTrip(t, in); !reflect.DeepEqual(in, out) {
		t.Fatalf("got %+v want %+v", out, in)
	}
}

func TestOrderKindString(t *testing.T) {
	want := map[OrderKind]string{
		OrderNone: "none", OrderMove: "move", OrderAttackMove: "attack-move", OrderAttack: "attack",
		OrderBuild: "build", OrderAssist: "assist", OrderEngage: "engage", OrderFollow: "follow",
	}
	for k, s := range want {
		if got := k.String(); got != s {
			t.Errorf("OrderKind(%d).String() = %q, want %q", k, got, s)
		}
	}
}
