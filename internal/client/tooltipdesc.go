package client

import "github.com/IhsanKhawaja/PA-Recreation/internal/protocol"

// tooltipDescs is the one-line description shown in build-icon tooltips (U6),
// keyed by def ID. DefInfo carries no description, so the table lives here; a
// def missing from it just shows no description line.
var tooltipDescs = map[protocol.DefID]string{
	"commander":        "Your builder and leader. If it dies, you lose.",
	"metal_extractor":  "Mines metal. Must be placed on a metal spot.",
	"energy_plant":     "Generates energy.",
	"metal_storage":    "Raises how much metal you can stockpile.",
	"energy_storage":   "Raises how much energy you can stockpile.",
	"radar":            "Shows enemies far beyond what you can see, as blips.",
	"artillery_turret": "Lobs heavy shells very far, over anything in the way.",
	"laser_tower":      "Fixed gun that shoots enemies in range.",
	"bot_factory":      "Builds bots: a fabricator and combat bots.",
	"vehicle_factory":  "Builds vehicles: a fabricator, anti-air and tanks.",
	"air_factory":      "Builds aircraft: a fabricator, fighters and bombers.",
	"naval_factory":    "Builds ships. Must be placed on water.",
	"fab_bot":          "Bot builder. Constructs structures and assists.",
	"assault_bot":      "Fast, light bot for harassing.",
	"artillery_bot":    "Long-range light artillery bot. Fragile.",
	"fab_vehicle":      "Vehicle builder. Constructs structures and assists.",
	"aa_vehicle":       "Mobile anti-air. Shoots only aircraft, from long range.",
	"aa_turret":        "Anti-air turret. Shoots only aircraft.",
	"light_tank":       "Sturdy main battle tank.",
	"fab_air":          "Flying builder. Ignores terrain.",
	"fighter":          "Fast fighter that shoots down aircraft.",
	"bomber":           "Flies over ground targets and bombs them.",
	"fab_ship":         "Ship builder. Constructs on the water.",
	"frigate":          "Light warship.",
	"destroyer":        "Heavy warship with a long-range gun.",
	"orbital_launcher": "Launches units into orbit.",
	"orbital_fighter":  "Fighter that operates in orbit.",
	"orbital_laser":    "Satellite with a long-range laser.",
	"orbital_lander":   "Carries a builder to another planet.",
}
