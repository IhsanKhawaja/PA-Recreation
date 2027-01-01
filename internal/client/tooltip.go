package client

import (
	"fmt"
	"math"
	"strings"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Rich tooltips for build and production icons (U6). Pure (no raylib);
// tooltipdraw.go draws them.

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

// tipInfo is what d's tooltip describes: d, or for a titan's frame the titan it
// becomes, at the frame's cost.
func (a *App) tipInfo(d protocol.DefInfo) protocol.DefInfo {
	if t, ok := a.catalog[d.Becomes]; ok && d.Becomes != "" {
		t.ID, t.Cost = d.ID, d.Cost
		return t
	}
	return d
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
			add(tipDim, "Build time: %.0fs", total/builderRate)
		}
	}
	if d.EnergyPerMetal > 0 { // E2: builders and factories pay for energy, not items
		add(tipEnergy, "Uses %s energy/s while building", num(d.EnergyPerMetal*d.BuildRate))
	}
	if p := d.Production; p.Metal > 0 || p.Energy > 0 {
		if p.Metal > 0 {
			add(tipMetal, "Produces +%s metal/s", num(p.Metal))
		}
		if p.Energy > 0 {
			add(tipEnergy, "Produces +%s energy/s", num(p.Energy))
		}
	}
	if s := d.Storage; s.Metal > 0 || s.Energy > 0 {
		if s.Metal > 0 {
			add(tipMetal, "Stores +%s metal", num(s.Metal))
		}
		if s.Energy > 0 {
			add(tipEnergy, "Stores +%s energy", num(s.Energy))
		}
	}
	if d.MaxHealth > 0 && !d.Ammo {
		if d.Speed > 0 {
			add(tipPlain, "HP %s   Speed %s", num(d.MaxHealth), num(d.Speed))
		} else {
			add(tipPlain, "HP %s", num(d.MaxHealth))
		}
	}
	if d.WeaponRange > 0 && d.WeaponDamage > 0 && !d.Trigger { // a bomb's blast is its weapon
		add(tipPlain, "Weapon: %s dmg/hit, %s DPS", num(d.WeaponDamage), num(d.WeaponDPS))
		if d.WeaponSplash > 0 {
			add(tipPlain, "Splash: %s dmg within %s", num(d.WeaponSplash), num(d.WeaponSplashRadius))
		}
		if d.WeaponEnergy > 0 {
			add(tipEnergy, "Uses %s energy per shot", num(d.WeaponEnergy))
		}
		add(tipPlain, "Range %s   Hits %s", num(d.WeaponRange), layerList(d.TargetLayers.Layers()))
	}
	if d.WeaponThrows != "" {
		if d.Layer == protocol.LayerNaval {
			add(tipPlain, "Launches drones at targets within %s", num(d.WeaponRange))
		} else {
			add(tipPlain, "Throws units as far as %s", num(d.WeaponRange))
		}
		add(tipMetal, "Uses %s metal per shot", num(d.WeaponMetal))
	}
	if d.Holds > 0 {
		add(tipPlain, "Holds %d until it has a rally point", d.Holds)
	}
	if d.Lifetime > 0 {
		add(tipPlain, "Lasts %s seconds", num(d.Lifetime))
	}
	if d.Sub {
		add(tipPlain, "Only torpedoes hit it")
	}
	if d.SecondTorpedo {
		add(tipPlain, "Torpedoes: %s dmg/hit, %s DPS, range %s", num(d.SecondDamage), num(d.SecondDPS), num(d.SecondRange))
	} else if d.SecondRange > 0 {
		add(tipPlain, "Second gun: %s dmg/hit, %s DPS", num(d.SecondDamage), num(d.SecondDPS))
		add(tipPlain, "Range %s   Hits %s", num(d.SecondRange), layerList(d.SecondLayers.Layers()))
	}
	if d.Magazine > 0 {
		add(tipPlain, "Holds %d", d.Magazine)
	}
	if d.Ammo && d.Interplanetary {
		add(tipPlain, "Hits other planets only")
	}
	if d.Intercept > 0 {
		add(tipPlain, "Shoots down missiles within %s", num(d.Intercept))
	}
	if d.SpecialRange > 0 {
		add(tipPlain, "%s: %s dmg within %s", specialName(d), num(d.SpecialSplash), num(d.SpecialRadius))
	}
	if d.SpecialEnergy > 0 {
		add(tipEnergy, "Fires on command, %s energy a shot", num(d.SpecialEnergy))
	}
	if d.BlastDamage > 0 {
		what := "Explodes on death"
		if d.Trigger {
			what = "Blast"
		}
		add(tipPlain, "%s: %s dmg within %s", what, num(d.BlastDamage), num(d.BlastRadius))
	}
	if d.FalloutDamage > 0 {
		add(tipPlain, "Radiation: %s dmg/s for %s s", num(d.FalloutDamage), num(d.FalloutSeconds))
	}
	if d.RadarSeen > 0 && d.RadarSeen < 1 {
		add(tipPlain, "Enemy radar finds it at %.0f%% of its range", 100*d.RadarSeen)
	}
	if d.RadarRadius > 0 {
		add(tipPlain, "Radar range %s", num(d.RadarRadius))
	}
	if d.Teleporter {
		add(tipEnergy, "Uses %s energy/s while linked", num(d.EnergyUse))
	} else if d.EnergyUse > 0 {
		add(tipEnergy, "Uses %s energy/s, off without it", num(d.EnergyUse))
	}
	if d.BuildRate > 0 {
		add(tipPlain, "Build rate %s/s", num(d.BuildRate))
	}
	if v := d.VisionRadius; v > 0 && !d.Ammo {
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

// tipSpot finds a place for a w x h tooltip of the tile at anchor on the panel
// pod where it hides the fewest units (covered counts them): over the tile,
// over the panel, or beside it. Places that hide the tile come last.
func tipSpot(anchor, pod screenRect, w, h, sw, sh float64, covered func(screenRect) int) screenRect {
	const gap, margin = 6.0, 4.0
	at := func(x, y float64) screenRect {
		x, y = max(margin, min(x, sw-w-margin)), max(margin, min(y, sh-h-margin))
		return screenRect{Min: screenPt{x, y}, Max: screenPt{x + w, y + h}}
	}
	mid := (anchor.Min.X+anchor.Max.X)/2 - w/2
	best, least := screenRect{}, math.MaxInt
	for i, r := range [...]screenRect{
		placeTooltip(anchor, w, h, sw, sh),
		at(mid, pod.Min.Y-gap-h),
		at(pod.Max.X+gap, sh-h),
		at(pod.Min.X-gap-w, sh-h),
		at(pod.Max.X+gap, pod.Min.Y-gap-h),
		at(pod.Min.X-gap-w, pod.Min.Y-gap-h),
	} {
		n := covered(r)
		if i > 0 && r.overlaps(anchor) {
			n += 1 << 20
		}
		if n < least {
			best, least = r, n
		}
	}
	return best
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
