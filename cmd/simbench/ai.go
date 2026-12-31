package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/ai"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
)

// withAI wraps w in an AI driver for the comma-separated player IDs in list
// ("" = no AI, plain world; "all" = every player).
func withAI(w *sim.World, list string) (ai.Sim, error) {
	if list == "" {
		return w, nil
	}
	return withAIOver(w, w, list)
}

// withAIOver is withAI for a game that wraps w.
func withAIOver(game ai.Sim, w *sim.World, list string) (ai.Sim, error) {
	if list == "all" {
		list = allPlayers(len(w.Players), nil)
	}
	var players []*ai.Player
	cfg := w.Config()
	for _, f := range strings.Split(list, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(f))
		if err != nil || n < 1 || n > len(w.Players) {
			return nil, fmt.Errorf("-ai: bad player %q (have players 1..%d)", f, len(w.Players))
		}
		td, ok := w.Terrain(homeOf(protocol.PlayerID(n)))
		if !ok {
			return nil, fmt.Errorf("-ai: body %d has no terrain", homeOf(protocol.PlayerID(n)))
		}
		players = append(players, ai.New(protocol.PlayerID(n), td).At(w.Config().Levels).Playing(cfg.Styles, cfg.FirstAttacks).Without(cfg.LockedFor(protocol.PlayerID(n))))
	}
	return ai.NewDriver(game, players...), nil
}
