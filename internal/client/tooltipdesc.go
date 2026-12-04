package client

import "github.com/IhsanKhawaja/PA-Recreation/internal/protocol"

// tooltipDescs is the one-line description shown in build-icon tooltips (U6),
// keyed by def ID. DefInfo carries no description, so the table lives here; a
// def missing from it just shows no description line.
var tooltipDescs = map[protocol.DefID]string{
	"commander":          "Your builder and leader. If it dies, you lose.",
	"metal_extractor":    "Mines metal. Must be placed on a metal spot.",
	"energy_plant":       "Generates energy.",
	"metal_storage":      "Raises how much metal you can stockpile.",
	"energy_storage":     "Raises how much energy you can stockpile.",
	"defense_turret":     "Fixed gun that shoots enemies in range.",
	"bot_factory":        "Builds bots: a fabricator and combat bots.",
	"vehicle_factory":    "Builds vehicles: a fabricator, scouts and tanks.",
	"air_factory":        "Builds aircraft: a fabricator, fighters and bombers.",
	"naval_factory":      "Builds ships. Must be placed on water.",
	"bot_fabricator":     "Bot builder. Constructs structures and assists.",
	"bot_raider":         "Fast, light bot for harassing.",
	"bot_heavy":          "Slow, tough bot with a strong gun.",
	"vehicle_fabricator": "Vehicle builder. Constructs structures and assists.",
	"vehicle_scout":      "Fast, fragile scout that sees far.",
	"vehicle_tank":       "Sturdy main battle tank.",
	"air_fabricator":     "Flying builder. Ignores terrain.",
	"air_fighter":        "Fast fighter that shoots down aircraft.",
	"air_bomber":         "Flies over ground targets and bombs them.",
	"naval_fabricator":   "Ship builder. Constructs on the water.",
	"naval_frigate":      "Light warship.",
	"naval_destroyer":    "Heavy warship with a long-range gun.",
	"orbital_launcher":   "Launches units into orbit.",
	"orbital_fighter":    "Fighter that operates in orbit.",
	"orbital_laser":      "Satellite with a long-range laser.",
	"orbital_lander":     "Carries a builder to another planet.",
}
