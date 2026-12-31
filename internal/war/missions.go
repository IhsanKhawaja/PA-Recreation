package war

import ps "github.com/IhsanKhawaja/PA-Recreation/internal/planetspec"

// The seven matches. Each brings one thing the one before it didn't have, and
// opens what the next one needs. The first is for somebody who has only played
// the lessons.
//
// How strong the enemies are was tried with the computer in the player's place
// (warmatch's TestWarBalance, and docs/DEVLOG.md).

var early = []Group{Orbital, Missiles, Titans}

var Missions = []Mission{
	{
		ID: "ground", Title: "First ground", Place: "A small green world",
		Rule: "Bots only. The enemy makes a third of your income and stays at home for 10 minutes.",
		Aim:  "Destroy the enemy commander",
		Seed: 3, Landing: true,
		World:   ps.System{Home: ps.Spec{Name: "First ground", Seed: 12, Radius: 340, Water: 0.12, Relief: 0.05, Metal: 24, Kind: ps.Lush, Knobs: ps.Knobs{Trees: 0.4, Ravines: -0.6, Plateaus: -0.5}}},
		Enemies: []Enemy{{Income: 0.3, Quiet: 10, Easy: true, Barred: Groups}},
		Opens:   []Group{Vehicles}, Picks: []string{"hands", "vanguard"},
	},
	{
		ID: "hold", Title: "Hold the pass", Place: "A desert",
		Rule: "The enemy attacks from the start. Your base is already built.",
		Aim:  "Hold out for 12 minutes",
		Won:  "You held out, and the enemy gave up",
		Goal: Hold, Minutes: 12, Seed: 5,
		World:   ps.System{Home: ps.Spec{Name: "Hold the pass", Seed: 1, Radius: 420, Water: 0.03, Relief: 0.07, Metal: 30, Kind: ps.Desert, Knobs: ps.Knobs{Ravines: 0.5, Plateaus: 0.2}}},
		Enemies: []Enemy{{Income: 0.8, Style: Rusher, Barred: append([]Group{Aircraft, Ships}, early...)}},
		Opens:   []Group{Ships}, Picks: []string{"barrels", "treads"},
	},
	{
		ID: "lakes", Title: "Deep water", Place: "An ocean world",
		Rule:    "Both sides start with a harbor. No aircraft.",
		Aim:     "Destroy the enemy commander",
		Seed:    2,
		World:   ps.System{Home: ps.Spec{Name: "Deep water", Seed: 2, Radius: 560, Water: 0.5, Relief: 0.05, Metal: 48, Kind: ps.Ocean, Knobs: ps.Knobs{Scale: 0.2, Heat: 0.3, Wet: 0.2}}},
		Enemies: []Enemy{{Income: 0.8, Quiet: 5, Easy: true, Barred: append([]Group{Aircraft}, early...)}},
		Opens:   []Group{Aircraft}, Picks: []string{"drills", "ally"},
	},
	{
		ID: "sky", Title: "Black sky", Place: "An ice world",
		Rule: "The enemy has aircraft from the start.",
		Aim:  "Destroy the three airfields",
		Won:  "The airfields are gone, and the enemy gave up",
		Goal: Targets, Seed: 4,
		World:   ps.System{Home: ps.Spec{Name: "Black sky", Seed: 9, Radius: 480, Water: 0.22, Relief: 0.06, Metal: 34, Kind: ps.Ice, Knobs: ps.Knobs{Rough: 0.2}}},
		Enemies: []Enemy{{Income: 0.5, Style: Flyer, Quiet: 5, Barred: early}},
		Opens:   []Group{Advanced}, Picks: []string{"armor", "wings"},
	},
	{
		ID: "clock", Title: "The clock", Place: "A volcano world",
		Rule: "It launches at your commander after 20 minutes.",
		Aim:  "Destroy the silo before it launches",
		Won:  "The silo is gone, and the enemy gave up",
		Goal: Targets, Minutes: 20, Seed: 6,
		World:   ps.System{Home: ps.Spec{Name: "The clock", Seed: 3, Radius: 520, Water: 0.2, Relief: 0.08, Metal: 40, Kind: ps.Volcano, Knobs: ps.Knobs{Rough: 0.3, Ravines: 0.2}}},
		Enemies: []Enemy{{Income: 0.6, Style: Builder, Quiet: 8, Barred: early}},
		Opens:   []Group{Orbital}, Picks: []string{"crash", "stores"},
	},
	{
		ID: "crossing", Title: "The crossing", Place: "A planet and its moon",
		Rule: "You start on the moon. The enemy base shoots down satellites, so send builders and an army across.",
		Aim:  "Destroy the enemy commander",
		Seed: 7,
		World: ps.System{Home: ps.Spec{Name: "The crossing", Seed: 15, Radius: 520, Water: 0.3, Relief: 0.06, Metal: 36, Kind: ps.Earth}, Moons: 1, Moon: [ps.MaxMoons]ps.Moon{
			{Kind: ps.Metal, Seed: 81, Radius: 320, Relief: 0.02, Metal: 34, Knobs: ps.Knobs{Rough: -1, Plateaus: 0.3, Ravines: 0.2}, Orbit: 2500, Tilt: 10}}},
		Enemies: []Enemy{{Income: 0.5, Quiet: 12, Barred: []Group{Missiles, Titans}}},
		Opens:   []Group{Missiles, Titans}, Picks: []string{"yards", "warheads"},
	},
	{
		ID: "crowns", Title: "Two crowns", Place: "Fire, ice and a bare moon",
		Rule: "One enemy attacks early, the other builds. Nothing is barred.",
		Aim:  "Destroy both enemy commanders",
		Seed: 1, Landing: true,
		World: ps.System{Home: ps.Spec{Name: "Two crowns", Seed: 1, Radius: 600, Water: 0.25, Relief: 0.08, Metal: 48, Kind: ps.Volcano, Knobs: ps.Knobs{Rough: 0.3, Ravines: 0.2}}, Moons: 2, Moon: [ps.MaxMoons]ps.Moon{
			{Kind: ps.Barren, Seed: 71, Radius: 220, Relief: 0.06, Metal: 14, Knobs: ps.Knobs{Craters: 0.6}, Orbit: 2300, Tilt: 15},
			{Kind: ps.Ice, Seed: 72, Radius: 450, Water: 0.3, Relief: 0.07, Metal: 30, Knobs: ps.Knobs{Rough: 0.2}, Around: ps.AroundSun, Orbit: 18000, Tilt: 5}}},
		Enemies: []Enemy{{Income: 0.45, Style: Rusher, Quiet: 5}, {Income: 0.55, Style: Builder, Quiet: 12}},
	},
}
