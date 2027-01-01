package planetspec

import (
	"encoding/base64"
	"errors"
	"fmt"
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What a planet's designer put on it by hand (PD-5), over the landscape that
// comes from the seed and the knobs.

// Tool is a kind of Stamp.
type Tool uint8

// The tools. A file has these numbers in it: new ones go at the end.
const (
	Hill     Tool = iota + 1 // raises the ground, or lowers it with a Level below 0, so gently that armies can cross
	Plateau                  // the same with a flat top and steep sides
	Crater                   // digs a bowl with a rim, deeper with Level
	Flatten                  // levels the ground, all the way with Level 1
	Platform                 // a metal plate to build on, higher with Level; Style is its shape and ramps
	Trees                    // plants trees, thicker with Level; Style 0 grows what the climate does, else a kind of tree
	Rocks                    // scatters rocks
	Clear                    // takes trees, plants and rocks away
	Deposit                  // one metal spot
	NoMetal                  // takes metal spots away
	Landing                  // a place where a player starts
	numTools
)

// Styles of a Platform: one of the shapes and one of the ramps.
const (
	PlateRound uint8 = 1 // instead of square
	Ramps1     uint8 = 2
	Ramps2     uint8 = 4 // on opposite sides
	Ramps4     uint8 = 6
	rampBits   uint8 = 6
)

// Ramps is how many ramps a platform of the given style has.
func Ramps(style uint8) int { return [4]int{0, 1, 2, 4}[style&rampBits/2] }

// Stamp is one use of a tool.
type Stamp struct {
	Tool  Tool
	Style uint8
	At    mathx.Vec3 // where, from the planet's middle; length 1
	Size  float64    // how far it reaches, world units
	Level float64    // how much, -1 to 1
	Turn  float64    // which way it faces, radians clockwise from north
}

// StampSize is how large a stamp can be, PlateSize a platform (half of its width).
var (
	StampSize = Range{10, 200}
	PlateSize = Range{36, 140}
)

// maxStyle is the highest Style of each tool.
var maxStyle = [numTools]uint8{Platform: Ramps4 | PlateRound, Trees: 6}

// MaxStamps is how many stamps a body can have, MaxAllStamps a whole system:
// it has to fit the message that tells the other players what will be played on.
const (
	MaxStamps    = 500
	MaxAllStamps = 1500
)

// Stamps are packed into a string, so that a Spec stays a plain value that can
// be compared and copied. The zero value has none.
type Stamps string

// A stamp is this many bytes: tool and style in one, two for each half of where
// it is, size, level and turn.
const stampBytes = 8

// half is 1 as half a place is stored.
const half = 32767

// Len is how many there are.
func (e Stamps) Len() int { return len(e) / stampBytes }

// At is stamp i. It is the same on every computer, to the last bit.
func (e Stamps) At(i int) Stamp {
	b := e[i*stampBytes : (i+1)*stampBytes]
	// The sphere unfolded into a square: an octahedron with its lower half turned out.
	x, y := float64(int(b[1])<<8|int(b[2]))/half-1, float64(int(b[3])<<8|int(b[4]))/half-1
	z := 1 - math.Abs(x) - math.Abs(y)
	if z < 0 {
		x, y = math.Copysign(1-math.Abs(y), x), math.Copysign(1-math.Abs(x), y)
	}
	return Stamp{Tool: Tool(b[0] >> 4), Style: b[0] & 15, At: mathx.V3(x, y, z).Norm(), Size: float64(b[5]),
		Level: float64(int8(b[6])) / 100, Turn: float64(float64(b[7])*math.Pi) / 128}
}

// All lists them in the order they were made.
func (e Stamps) All() []Stamp {
	out := make([]Stamp, e.Len())
	for i := range out {
		out[i] = e.At(i)
	}
	return out
}

// With is e and s after it. What s says is rounded to what a stamp can hold.
func (e Stamps) With(s Stamp) Stamps {
	n := math.Abs(s.At.X) + math.Abs(s.At.Y) + math.Abs(s.At.Z)
	x, y := s.At.X/n, s.At.Y/n
	if s.At.Z < 0 {
		x, y = math.Copysign(1-math.Abs(y), x), math.Copysign(1-math.Abs(x), y)
	}
	place := func(v float64) (byte, byte) {
		q := int(math.Round(float64((mathx.Clamp(v, -1, 1) + 1) * half)))
		return byte(q >> 8), byte(q)
	}
	var b [stampBytes]byte
	b[0] = byte(s.Tool)<<4 | s.Style&15
	b[1], b[2] = place(x)
	b[3], b[4] = place(y)
	b[5] = byte(math.Round(mathx.Clamp(s.Size, 0, 255)))
	b[6] = byte(int8(math.Round(float64(mathx.Clamp(s.Level, -1, 1) * 100))))
	turn := math.Round(s.Turn * 128 / math.Pi)
	b[7] = byte(int(turn-float64(256*math.Floor(turn/256))) & 255)
	return e + Stamps(b[:])
}

// Without is e without stamp i.
func (e Stamps) Without(i int) Stamps { return e[:i*stampBytes] + e[(i+1)*stampBytes:] }

// Set is e with s in place of stamp i.
func (e Stamps) Set(i int, s Stamp) Stamps {
	return e[:i*stampBytes] + Stamps("").With(s) + e[(i+1)*stampBytes:]
}

// check says what is wrong with e, for a planet of kind k.
func (e Stamps) check(k Kind) error {
	switch {
	case len(e)%stampBytes != 0:
		return errors.New("what was placed on it is cut off")
	case e.Len() > MaxStamps:
		return fmt.Errorf("%d things are placed on it, at most %d fit", e.Len(), MaxStamps)
	case e != "" && k.Gas():
		return errors.New("nothing can be placed on a gas giant")
	}
	for i := range e.Len() {
		if err := e.At(i).check(); err != nil {
			return fmt.Errorf("thing %d placed on it: %w", i+1, err)
		}
	}
	return nil
}

// Sizes is how large a stamp of tool t can be.
func (t Tool) Sizes() Range {
	if t == Platform {
		return PlateSize
	}
	return StampSize
}

func (s Stamp) check() error {
	if s.Tool == 0 || s.Tool >= numTools || s.Style > maxStyle[s.Tool] {
		return fmt.Errorf("there is no tool %d of style %d", s.Tool, s.Style)
	}
	return inRange([]limited{{"size", s.Size, s.Tool.Sizes()}, {"level", s.Level, KnobRange}})
}

// fit is e without what check refuses.
func (e Stamps) fit(k Kind) Stamps {
	if e.check(k) == nil {
		return e
	}
	var out Stamps
	if k.Gas() {
		return out
	}
	for i := range min(e.Len(), MaxStamps) {
		if e.At(i).check() == nil {
			out += e[i*stampBytes : (i+1)*stampBytes]
		}
	}
	return out
}

// text is e in a file.
func (e Stamps) text() string { return base64.StdEncoding.EncodeToString([]byte(e)) }

func stampsOf(text string) (Stamps, error) {
	b, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return "", errors.New("what was placed on it can't be read")
	}
	return Stamps(b), nil
}

// Around lists at and its copies, n in all, evenly around the planet's axis:
// every player gets the same if each starts at another one.
func Around(at mathx.Vec3, n int) []mathx.Vec3 {
	out := []mathx.Vec3{at}
	for i := 1; i < n; i++ {
		a := float64(float64(i)*2*math.Pi) / float64(n)
		c, s := mathx.Cos(a), mathx.Sin(a)
		out = append(out, mathx.V3(float64(at.X*c)-float64(at.Z*s), at.Y, float64(at.X*s)+float64(at.Z*c)))
	}
	return out
}
