package client

import (
	"fmt"
	"slices"
	"strings"
)

// Every animation and effect of the picture can be turned down or off by
// itself, for slow computers and for taste (Settings > Graphics, Animation and
// Effects). The quality is the preset: it says how each is by default, and what
// the player changes is kept beside it until they pick another quality.
// Nothing here touches the sim. Pure: no raylib calls.

// effect is one of them.
type effectID uint8

const (
	// Animation.
	effLegs effectID = iota
	effTilt
	effSprings
	effKick
	effTracks
	effMachines
	effFalling
	effLeaving
	effFarMotion

	// Effects.
	effParticles
	effSmoke
	effSparks
	effLights
	effFlashes
	effTrails
	effEngines
	effDust
	effWakes
	effBurning
	effDebris
	effMarks
	effRings
	effHolograms

	// The picture.
	effShadows
	effShadowSize
	effContact
	effGlow
	effClouds
	effGrass
	effPebbles
	effPlants
	effWrecks
	effDetail
	effSmoothing
	numEffects
)

// The levels of the effects that have more than off and on.
const (
	effOff   = 0
	effOn    = 1
	effBasic = 1
	effFull  = 2
)

// effectInfo is one effect's row in the settings.
type effectInfo struct {
	key     string // in the settings file and for -effects
	label   string
	note    string
	tab     settingsTab
	choices []string
	low     uint8   // the choice on Low (and Classic, where it does anything there)
	high    uint8   // on High
	from    Quality // the first quality that has it at all
}

var (
	offOn    = []string{"Off", "On"}
	offToAll = []string{"Off", "Basic", "Full"}
)

var effectInfos = [numEffects]effectInfo{
	effLegs:      {"legs", "Walking legs", "Full: each foot stands on the ground under it", tabAnimation, []string{"Swing only", "Feet stay put", "Full"}, 2, 2, QualityLow},
	effTilt:      {"tilt", "Vehicles follow the ground", "Full: under each corner", tabAnimation, offToAll, 2, 2, QualityClassic},
	effSprings:   {"suspension", "Suspension", "hulls dip and lean as they drive", tabAnimation, offOn, 1, 1, QualityClassic},
	effKick:      {"recoil", "Recoil rocks the hull", "", tabAnimation, offOn, 1, 1, QualityClassic},
	effTracks:    {"tracks", "Moving tracks and wheels", "", tabAnimation, offOn, 1, 1, QualityLow},
	effMachines:  {"machines", "Moving parts on buildings", "radars, arms and cranes", tabAnimation, offOn, 1, 1, QualityClassic},
	effFalling:   {"falling_trees", "Falling trees", "Off: they are gone at once", tabAnimation, offOn, 1, 1, QualityLow},
	effLeaving:   {"leaving", "Units leave their factory", "Off: they appear outside", tabAnimation, offOn, 1, 1, QualityClassic},
	effFarMotion: {"far_motion", "Animate far units", "feet and suspension of small ones too", tabAnimation, []string{"Near only", "Medium", "All"}, 1, 2, QualityClassic},

	effParticles: {"particles", "Particles", "smoke, fire, sparks, dust", tabEffects, []string{"Few", "Some", "Many", "Extra"}, 1, 2, QualityLow},
	effSmoke:     {"smoke", "Smoke close by", "thick smoke costs the most", tabEffects, []string{"Thin", "Medium", "Thick"}, 2, 2, QualityLow},
	effSparks:    {"sparks", "Sparks", "", tabEffects, offOn, 1, 1, QualityLow},
	effLights:    {"lights", "Light from explosions", "", tabEffects, []string{"Off", "4 at a time", "8 at a time"}, 2, 2, QualityLow},
	effFlashes:   {"muzzle_flashes", "Muzzle flashes", "", tabEffects, offOn, 1, 1, QualityLow},
	effTrails:    {"trails", "Missile trails", "", tabEffects, offOn, 1, 1, QualityLow},
	effEngines:   {"engines", "Engine flames", "", tabEffects, offOn, 1, 1, QualityLow},
	effDust:      {"dust", "Dust and exhaust smoke", "", tabEffects, offOn, 1, 1, QualityLow},
	effWakes:     {"wakes", "Ship wakes", "", tabEffects, offOn, 1, 1, QualityLow},
	effBurning:   {"burning", "Damaged units smoke", "", tabEffects, offOn, 1, 1, QualityLow},
	effDebris:    {"debris", "Flying debris", "", tabEffects, offOn, 1, 1, QualityLow},
	effMarks:     {"scorch", "Burn marks", "", tabEffects, offOn, 1, 1, QualityLow},
	effRings:     {"rings", "Dust rings", "shockwaves that do damage always show", tabEffects, offOn, 1, 1, QualityLow},
	effHolograms: {"holograms", "Holograms in factories", "the unit in the works", tabEffects, offOn, 1, 1, QualityClassic},

	effShadows:    {"shadows", "Shadows", "Basic: only near the middle", tabGraphics, offToAll, 1, 2, QualityLow},
	effShadowSize: {"shadow_size", "Shadow sharpness", "", tabGraphics, []string{"Soft", "Normal", "Sharp"}, 1, 1, QualityHigh},
	effContact:    {"contact_shadows", "Contact shadows", "", tabGraphics, offOn, 1, 1, QualityHigh},
	effGlow:       {"glow", "Glow", "", tabGraphics, offOn, 1, 1, QualityHigh},
	effClouds:     {"clouds", "Clouds", "", tabGraphics, offOn, 1, 1, QualityHigh},
	effGrass:      {"grass", "Grass", "", tabGraphics, []string{"Off", "Some", "Full"}, 2, 2, QualityHigh},
	effPebbles:    {"pebbles", "Pebbles", "", tabGraphics, offOn, 1, 1, QualityLow},
	effPlants:     {"plants", "Trees and rocks", "how far away they show", tabGraphics, []string{"Near", "Normal", "Far"}, 1, 1, QualityLow},
	effWrecks:     {"wrecks", "Wrecks", "", tabGraphics, []string{"Near", "Normal", "All"}, 1, 1, QualityClassic},
	effDetail:     {"unit_detail", "Unit detail", "", tabGraphics, []string{"Low", "Normal", "High"}, 1, 1, QualityLow},
	effSmoothing:  {"smoothing", "Extra smoothing", "Auto: as far as the speed allows", tabGraphics, []string{"Auto", "Off", "1.5x", "2x"}, 0, 0, QualityHigh},
}

// effectLevels is how each effect is.
type effectLevels [numEffects]uint8

// effects are those in use (setEffects), read all over the drawing code.
var effects = levelsOf(QualityHigh, nil)

func (l *effectLevels) on(e effectID) bool { return l[e] != effOff }

// levelsOf is quality q with the player's changes, by key.
func levelsOf(q Quality, changed map[string]string) (l effectLevels) {
	for e := range numEffects {
		i := &effectInfos[e]
		l[e] = i.preset(q)
		if v, ok := i.index(changed[i.key]); ok {
			l[e] = v
		}
	}
	return l
}

func (i *effectInfo) preset(q Quality) uint8 {
	if q == QualityHigh {
		return i.high
	}
	return i.low
}

// index is the choice called name, however it is written.
func (i *effectInfo) index(name string) (uint8, bool) {
	k := slices.IndexFunc(i.choices, func(c string) bool { return strings.EqualFold(c, name) })
	return uint8(max(k, 0)), k >= 0
}

// cleanEffects drops what names no effect or no choice, and what is as quality q
// has it anyway.
func cleanEffects(changed map[string]string, q Quality) map[string]string {
	var out map[string]string
	for e := range numEffects {
		i := &effectInfos[e]
		if v, ok := i.index(changed[i.key]); ok && v != i.preset(q) {
			if out == nil {
				out = map[string]string{}
			}
			out[i.key] = strings.ToLower(i.choices[v])
		}
	}
	return out
}

// ParseEffects reads "key=choice,key=choice" as the -effects flag has it.
func ParseEffects(list string) (map[string]string, error) {
	out := map[string]string{}
	for _, part := range strings.Split(list, ",") {
		key, choice, _ := strings.Cut(strings.TrimSpace(part), "=")
		if key == "" {
			continue
		}
		at := slices.IndexFunc(effectInfos[:], func(i effectInfo) bool { return i.key == key })
		if at < 0 {
			return nil, fmt.Errorf("no effect %q: there are %s", key, strings.Join(effectKeys(), ", "))
		}
		if _, ok := effectInfos[at].index(choice); !ok {
			return nil, fmt.Errorf("%s can't be %q, only %s", key, choice, strings.ToLower(strings.Join(effectInfos[at].choices, ", ")))
		}
		out[key] = choice
	}
	return out, nil
}

func effectKeys() (out []string) {
	for _, i := range effectInfos {
		out = append(out, i.key)
	}
	return out
}

// effectItems are the rows of the effects on tab for a game drawn in quality q.
func effectItems(tab settingsTab, q Quality) []settingItem {
	var out []settingItem
	for e := range numEffects {
		i := &effectInfos[e]
		if i.tab != tab {
			continue
		}
		if q < i.from {
			where := "only on High"
			if i.from == QualityLow {
				where = "only on Low and High"
			}
			out = append(out, settingItem{label: i.label, kind: kindInfo, text: where})
			continue
		}
		choices, note := i.choices, i.note
		if e == effShadows && q == QualityLow { // flat ones, everywhere or nowhere
			choices, note = offOn, "flat on Low"
		}
		out = append(out, settingItem{label: i.label, note: note, kind: kindChoice, choices: choices,
			get: func(s *Settings) int { return min(int(levelsOf(q, s.Effects)[e]), len(choices)-1) },
			set: func(s *Settings, v int) {
				changed := map[string]string{}
				for k, old := range s.Effects { // settings are copied to try things on: never write into the map
					changed[k] = old
				}
				changed[i.key] = i.choices[v]
				s.Effects = cleanEffects(changed, q)
			}})
	}
	return out
}

// presetItem is the row that picks the quality, which sets every effect.
func presetItem(label string) settingItem {
	it := choiceOf(label, "", []string{"Classic", "Low", "High"}, qualityNames, func(s *Settings) *string { return &s.Graphics.Quality })
	pick := it.set
	it.set = func(s *Settings, i int) {
		pick(s, i)
		s.Effects = nil
	}
	it.noteOf = func(s *Settings) string {
		switch n := len(s.Effects); n {
		case 0:
			return "Low suits slower computers"
		case 1:
			return "1 change of yours"
		default:
			return fmt.Sprintf("%d changes of yours", n)
		}
	}
	return it
}

// resetEffects takes the player's changes on tab back.
func resetEffects(s *Settings, tab settingsTab) {
	left := map[string]string{}
	for k, v := range s.Effects {
		if at := slices.IndexFunc(effectInfos[:], func(i effectInfo) bool { return i.key == k }); at >= 0 && effectInfos[at].tab != tab {
			left[k] = v
		}
	}
	s.Effects = left
}

// ---------------------------------------------------------------- what the levels mean

// particleAmount is how many particles an event gets, and how many there can be.
func (l *effectLevels) particleAmount() (amount float64, limit int) {
	k := min(l[effParticles], 3)
	return [4]float64{0.2, 0.45, 1, 1.6}[k], [4]int{600, 1200, 5000, 8000}[k]
}

// smokeLayers is how many times over thick smoke may cover the window.
func (l *effectLevels) smokeLayers() float64 {
	return [3]float64{8, 16, mostLayers}[min(l[effSmoke], 2)]
}

func (l *effectLevels) lamps() int { return [3]int{0, 4, maxLamps}[min(l[effLights], 2)] }

// stillPx is the size on screen, in pixels, below which units don't move their parts.
func (l *effectLevels) stillPx() float64 { return [3]float64{26, 11, 0}[min(l[effFarMotion], 2)] }

// finePx is the size below which feet only swing and hulls only follow the slope:
// nobody can see more.
func (l *effectLevels) finePx() float64 { return [3]float64{60, 36, 20}[min(l[effFarMotion], 2)] }

// shadowSize is the side of a shadow map in texels.
func (l *effectLevels) shadowSize() int32 {
	return [3]int32{1536, 3072, 4096}[min(l[effShadowSize], 2)]
}

func (l *effectLevels) grass() float64 { return [3]float64{0, 0.4, 1}[min(l[effGrass], 2)] }

// plantReach multiplies how far away plants look before they get simpler and go.
func (l *effectLevels) plantReach() float64 { return [3]float64{2, 1, 0.6}[min(l[effPlants], 2)] }

// wreckPx multiplies how large a wreck has to be on screen to show.
func (l *effectLevels) wreckPx() float64 { return [3]float64{4, 1, 0.4}[min(l[effWrecks], 2)] }

// detail multiplies how large a unit looks to the choice of its model.
func (l *effectLevels) detail() float64 { return [3]float64{0.5, 1, 1.8}[min(l[effDetail], 2)] }

// smoothing is how many scene pixels High draws per window pixel, each way; 0 = as it sees fit.
func (l *effectLevels) smoothing() float64 { return [4]float64{0, 1, 1.5, 2}[min(l[effSmoothing], 3)] }
