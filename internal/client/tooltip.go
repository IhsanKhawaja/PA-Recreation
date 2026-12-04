package client

import (
	"fmt"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
)

// Rich tooltips for build and production icons (U6). Pure (no raylib);
// tooltipdraw.go draws them.
//
// DefInfo carries only name, cost, vision and menu data, so the stats (HP,
// speed, weapon, production, storage, build rate) are read straight from the
// static sim/defs table. That table is read-only and pure; moving these stats
// into protocol.DefInfo is a follow-up (a protocol change).

type tipKind int

const (
	tipPlain tipKind = iota
	tipMetal
	tipEnergy
	tipDim
)

type tipRow struct {
	Text string
	Kind tipKind
}

// tipContent is a tooltip's text: title, description and stat lines.
type tipContent struct {
	Def   protocol.DefID // shown as a 3D model in the tooltip (I1)
	Title string
	Desc  string
	Lines []tipRow
}

// tooltipFor builds the tooltip for d. builderRate is the build rate of the
// builder or factory that would build it (0 = unknown, no build time line).
func tooltipFor(d protocol.DefInfo, builderRate float64) tipContent {
	t := tipContent{Def: d.ID, Title: d.Name, Desc: tooltipDescs[d.ID]}
	add := func(k tipKind, f string, a ...any) { t.Lines = append(t.Lines, tipRow{fmt.Sprintf(f, a...), k}) }

	if d.Cost.Metal > 0 || d.Cost.Energy > 0 {
		add(tipMetal, "Cost: %.0f metal", d.Cost.Metal)
		if d.Cost.Energy > 0 {
			t.Lines[len(t.Lines)-1].Text += fmt.Sprintf("  %.0f energy", d.Cost.Energy)
		}
		if builderRate > 0 {
			total := d.Cost.Metal // build rate is metal per second (econ.RequestFor)
			if total <= 0 {
				total = d.Cost.Energy
			}
			add(tipDim, "Build time: %.0fs at build rate %.0f", total/builderRate, builderRate)
		}
	}
	df := defs.Get(d.ID)
	if df == nil {
		return t
	}
	if df.EnergyPerMetal > 0 { // E2: builders and factories pay for energy, not items
		add(tipEnergy, "Drains %s energy per metal built (%s energy/s at full rate)",
			num(df.EnergyPerMetal), num(float64(df.EnergyPerMetal*df.BuildRate)))
	}
	if p := df.Production; p.Metal > 0 || p.Energy > 0 {
		if p.Metal > 0 {
			add(tipMetal, "Produces +%s metal/s", num(p.Metal))
		}
		if p.Energy > 0 {
			add(tipEnergy, "Produces +%s energy/s", num(p.Energy))
		}
	}
	if s := df.Storage; s.Metal > 0 || s.Energy > 0 {
		if s.Metal > 0 {
			add(tipMetal, "Stores +%s metal", num(s.Metal))
		}
		if s.Energy > 0 {
			add(tipEnergy, "Stores +%s energy", num(s.Energy))
		}
	}
	if df.MaxHealth > 0 {
		if df.Speed > 0 {
			add(tipPlain, "HP %s   Speed %s", num(df.MaxHealth), num(df.Speed))
		} else {
			add(tipPlain, "HP %s", num(df.MaxHealth))
		}
	}
	if w := df.Weapon; w.Range > 0 && w.Damage > 0 {
		dps := w.Damage
		if w.Reload > 0 {
			dps = w.Damage / w.Reload
		}
		add(tipPlain, "Weapon: %s dmg/hit, %s DPS", num(w.Damage), num(dps))
		add(tipPlain, "Range %s   Hits %s", num(w.Range), layerList(w.TargetLayers.Layers()))
	}
	if df.BuildRate > 0 {
		add(tipPlain, "Build rate %s/s", num(df.BuildRate))
	}
	if v := df.Vision(); v > 0 {
		add(tipDim, "Vision %s", num(v))
	}
	return t
}

// num formats v with no decimals when whole, else one.
func num(v float64) string {
	if v == float64(int64(v)) {
		return fmt.Sprintf("%d", int64(v))
	}
	return fmt.Sprintf("%.1f", v)
}

func layerList(ls []protocol.Layer) string {
	parts := make([]string, len(ls))
	for i, l := range ls {
		parts[i] = l.String()
	}
	return strings.Join(parts, "/")
}

// wrapText breaks s into lines no wider than maxW by the measure func,
// splitting on spaces (a single over-long word gets its own line).
func wrapText(s string, maxW int32, measure func(string) int32) []string {
	var out []string
	cur := ""
	for _, w := range strings.Fields(s) {
		next := w
		if cur != "" {
			next = cur + " " + w
		}
		if cur != "" && measure(next) > maxW {
			out = append(out, cur)
			cur = w
		} else {
			cur = next
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

// placeTooltip positions a w x h tooltip next to the anchor tile: centered
// above it, or below if there is no room above, then clamped to stay fully on
// a sw x sh screen with a margin.
func placeTooltip(anchor screenRect, w, h, sw, sh float64) screenRect {
	const gap, margin = 6.0, 4.0
	x := (anchor.Min.X+anchor.Max.X)/2 - w/2
	y := anchor.Min.Y - gap - h
	if y < margin {
		y = anchor.Max.Y + gap
	}
	x = max(margin, min(x, sw-w-margin))
	y = max(margin, min(y, sh-h-margin))
	return screenRect{Min: screenPt{x, y}, Max: screenPt{x + w, y + h}}
}
