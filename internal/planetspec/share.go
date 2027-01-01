package planetspec

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode"
)

// A system as a line of text, to send to somebody else, and a planet by itself, to use again
// in another system.

// codeStart is what every code begins with, so that somebody can tell what it is.
const codeStart = "ORBITFALL-"

// Code is s as a line of letters, digits, - and _. FromCode gives back exactly s.
func (s System) Code() (string, error) {
	b, err := s.Encode()
	if err != nil {
		return "", err
	}
	var small, out bytes.Buffer
	if err := json.Compact(&small, b); err != nil {
		return "", err
	}
	w, _ := zlib.NewWriterLevel(&out, zlib.BestCompression)
	w.Write(small.Bytes())
	w.Close()
	return codeStart + base64.RawURLEncoding.EncodeToString(out.Bytes()), nil
}

// MaxCode is longer than any code.
const MaxCode = 2 * maxFile

var errCode = errors.New("there is no system code on the clipboard")

// FromCode reads what Code wrote, in the middle of other text too and with line breaks in it,
// as chat programs put them there.
func FromCode(text string) (System, error) {
	if len(text) > MaxCode {
		return System{}, errCode
	}
	_, text, ok := strings.Cut(text, codeStart)
	if !ok {
		return System{}, errCode
	}
	var code strings.Builder
	for _, r := range text {
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_') {
			code.WriteRune(r)
		} else if r != '\n' && r != '\r' {
			break
		}
	}
	broken := errors.New("the system code is cut off or changed: copy it again")
	b, err := base64.RawURLEncoding.DecodeString(code.String())
	if err != nil {
		return System{}, broken
	}
	z, err := zlib.NewReader(bytes.NewReader(b))
	if err != nil {
		return System{}, broken
	}
	b, err = io.ReadAll(io.LimitReader(z, maxFile+1))
	if err != nil || len(b) > maxFile {
		return System{}, broken
	}
	return Decode(b)
}

// planetFile is a planet by itself as JSON.
type planetFile struct {
	Version int      `json:"version"`
	Planet  bodyFile `json:"planet"`
}

// Alone is body n as a moon without its place in the system and without saying whether players
// start there: what is kept of a planet that is saved by itself.
func (s *System) Alone(n int) Spec {
	b := *s.Body(n)
	if n == 1 {
		b.Moved = !b.Moved
	}
	return b.alone()
}

func (s Spec) alone() Spec {
	s.Name, s.Around, s.Orbit, s.Tilt, s.Angle, s.Back, s.Start = "", 0, OrbitRange.Min, 0, 0, false, false
	return s
}

// SavePlanet writes s, which Alone made and which needs a name of its own, to path.
func (s Spec) SavePlanet(path string) error {
	s = s.alone()
	if strings.TrimSpace(s.Called) == "" {
		return errors.New("the planet has no name")
	}
	// It can have been a first planet, which can be richer than the others.
	if err, other := s.checkNumbers(false), s.checkNumbers(true); err != nil && other != nil {
		return err
	}
	sys := System{Moons: 1}
	sys.Moon[0] = s
	f, _ := sys.encode(2)
	b, err := json.MarshalIndent(planetFile{Version, f}, "", "  ")
	if err != nil {
		return err
	}
	return replaceFile(path, append(b, '\n'))
}

// LoadPlanet reads what SavePlanet wrote.
func LoadPlanet(path string) (Spec, error) {
	b, err := readFile(path)
	if err != nil {
		return Spec{}, err
	}
	var f planetFile
	if err := json.Unmarshal(b, &f); err != nil || f.Version < 1 {
		return Spec{}, errors.New("not a planet file")
	}
	if f.Version > Version {
		return Spec{}, errNewer
	}
	s, err := f.Planet.decode(false)
	if err != nil {
		return Spec{}, err
	}
	if err, other := s.checkNumbers(false), s.checkNumbers(true); err != nil && other != nil {
		return Spec{}, err
	}
	return s.alone(), nil
}
