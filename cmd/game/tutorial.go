package main

import (
	"github.com/IhsanKhawaja/PA-Recreation/internal/client"
	"github.com/IhsanKhawaja/PA-Recreation/internal/lessons"
)

// lessonMatch makes the match of a tutorial lesson, as the player sees it.
func lessonMatch(id string, fog bool) client.LessonMatch {
	g, err := lessons.New(id)
	if err != nil {
		panic(err) // a lesson the client knows and internal/lessons doesn't: a test finds that
	}
	spots := make(map[string]client.LessonSpot, len(g.Spots))
	for name, s := range g.Spots {
		spots[name] = client.LessonSpot(s)
	}
	return client.LessonMatch{Sim: playerView(g, fog), Terrain: g.Terrains(), Spots: spots}
}
