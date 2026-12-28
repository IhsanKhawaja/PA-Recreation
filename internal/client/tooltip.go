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
		add(tipPlain, "Weapon: %s dmg/hit, %s DPS", num(w.Damage), num(w.DPS()))
		if w.Splash > 0 {
			add(tipPlain, "Splash: %s dmg within %s", num(w.Splash), num(w.SplashRadius))
		}
		if w.EnergyPerShot > 0 {
			add(tipEnergy, "Uses %s energy per shot", num(w.EnergyPerShot))
		}
		add(tipPlain, "Range %s   Hits %s", num(w.Range), layerList(w.TargetLayers.Layers()))
	}
	if w := df.Special; w.Range > 0 {
		add(tipPlain, "Uber Cannon: %s dmg within %s", num(w.Splash), num(w.SplashRadius))
		add(tipEnergy, "Fires on command, %s energy a shot", num(w.EnergyPerShot))
	}
	if b := df.Blast; b.Damage > 0 {
		add(tipPlain, "Explodes on death: %s dmg within %s", num(b.Damage), num(b.Radius))
	}
	if df.RadarRadius > 0 {
		add(tipPlain, "Radar range %s", num(df.RadarRadius))
	}
	if df.EnergyUse > 0 {
		add(tipEnergy, "Uses %s energy/s, off when energy runs short", num(df.EnergyUse))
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

// tipLaidLine is one laid-out tooltip line: its text, its color kind, whether it
// is the (larger) title, and its y offset from the tooltip's top edge.
type tipLaidLine struct {
	Text  string
	Kind  tipKind
	Title bool
	Y     int32
}

// tipLayout sizes. The 3D model sits in the top-right corner, so lines that
// start within tipModelPx of the top wrap tipModelPx+tipPad narrower.
type tipLayout struct {
	Width, Pad, Font, LineGap, ModelPx int32
}

// layoutTooltip wraps every part of the tooltip (title, description, stat
// lines and the extra footer) to fit inside the box, so no line runs past its
// edge, and returns the lines with their y offsets plus the box height.
// measure(s, size) is the text width at a font size.
func layoutTooltip(c tipContent, extra string, hasModel bool, l tipLayout, measure func(string, int32) int32) ([]tipLaidLine, int32) {
	inner := l.Width - 2*l.Pad
	lineH := l.Font + l.LineGap
	modelBottom := l.Pad + l.ModelPx
	var out []tipLaidLine
	y := l.Pad
	add := func(text string, kind tipKind, title bool) {
		size, step := l.Font, lineH
		if title {
			size, step = l.Font+3, lineH+4
		}
		widthAt := func(y int32) int32 {
			if hasModel && y < modelBottom {
				return inner - l.ModelPx - l.Pad
			}
			return inner
		}
		cur := ""
		flush := func() {
			out = append(out, tipLaidLine{cur, kind, title, y})
			y += step
			cur = ""
		}
		for _, w := range strings.Fields(text) {
			next := w
			if cur != "" {
				next = cur + " " + w
			}
			if cur != "" && measure(next, size) > widthAt(y) {
				flush()
				next = w
			}
			cur = next
		}
		if cur != "" {
			flush()
		}
	}
	add(c.Title, tipPlain, true)
	add(c.Desc, tipDim, false)
	for _, r := range c.Lines {
		add(r.Text, r.Kind, false)
	}
	add(extra, tipDim, false)
	h := y + l.Pad + 4
	if hasModel {
		h = max(h, l.ModelPx+2*l.Pad)
	}
	return out, h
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
