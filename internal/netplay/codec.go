// Package netplay lets players on different computers share a match.
//
// Every computer runs the whole simulation. Only the players' orders cross the
// network, so an army of a thousand costs no more than one of ten. The host's
// computer keeps the clock: every 50 ms it closes a turn, which is one tick
// and the orders that reached it since the last, and sends it to everybody.
// All computers play the same turns, and because the simulation is
// deterministic they stay the same. They compare hashes of the state now and
// then to be sure (host.go).
//
// The package knows nothing about the simulation, the window or how the
// computers found each other: it needs a net.Conn per player. What arrives on
// one is never trusted. It is checked for size, range and sense, and the host
// stamps every order with the player whose connection it came in on.
package netplay

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// What an order may hold. The game never comes near these by itself.
const (
	maxUnits  = 10_000 // units one order names
	maxDef    = 64     // bytes of a DefID
	maxCount  = 1000
	maxCoord  = 1e6 // of a position
	maxRadius = 1e5
	maxPace   = 1000
	maxFacing = 1 + 1e-9 // of a coordinate of a direction
)

// Fields of an order that are there; the others are zero. They take two bytes,
// the low one first.
const (
	hasTarget = 1 << iota
	hasBody
	hasPos
	hasDef
	hasCount
	hasAppend
	hasRadius
	hasUnits
	hasFacing
	hasPace

	hasAll = 1<<iota - 1
)

var errShort = errors.New("netplay: message cut short")

// appendCommand writes c without its Player, which the other side knows.
func appendCommand(b []byte, c *protocol.Command) []byte {
	at := len(b) + 1
	b = append(b, byte(c.Kind), 0, 0)
	mark := func(f uint16, on bool) bool {
		if on {
			b[at] |= byte(f)
			b[at+1] |= byte(f >> 8)
		}
		return on
	}
	if mark(hasTarget, c.Target != 0) {
		b = binary.AppendUvarint(b, uint64(c.Target))
	}
	if mark(hasBody, c.Body != 0) {
		b = binary.AppendUvarint(b, uint64(c.Body))
	}
	if mark(hasPos, c.Pos.X != 0 || c.Pos.Y != 0 || c.Pos.Z != 0) {
		for _, v := range [3]float64{c.Pos.X, c.Pos.Y, c.Pos.Z} {
			b = appendFloat(b, v)
		}
	}
	if mark(hasDef, c.Def != "") {
		b = binary.AppendUvarint(b, uint64(len(c.Def)))
		b = append(b, c.Def...)
	}
	if mark(hasCount, c.Count != 0) {
		b = binary.AppendUvarint(b, uint64(c.Count))
	}
	mark(hasAppend, c.Append)
	if mark(hasRadius, c.Radius != 0) {
		b = appendFloat(b, c.Radius)
	}
	if mark(hasFacing, c.Facing.X != 0 || c.Facing.Y != 0 || c.Facing.Z != 0) {
		for _, v := range [3]float64{c.Facing.X, c.Facing.Y, c.Facing.Z} {
			b = appendFloat(b, v)
		}
	}
	if mark(hasPace, c.Pace != 0) {
		b = appendFloat(b, c.Pace)
	}
	if mark(hasUnits, len(c.Units) > 0) {
		b = binary.AppendUvarint(b, uint64(len(c.Units)))
		prev := int64(0)
		for _, id := range c.Units { // neighbors are often numbered in a row
			b = binary.AppendVarint(b, int64(id)-prev)
			prev = int64(id)
		}
	}
	return b
}

func appendFloat(b []byte, v float64) []byte {
	return binary.LittleEndian.AppendUint64(b, math.Float64bits(v))
}

// reader takes a message apart. After the first thing that doesn't fit, err is
// set and everything reads as zero.
type reader struct {
	b   []byte
	err error
}

func (r *reader) fail(err error) {
	if r.err == nil {
		r.err = err
	}
	r.b = nil
}

func (r *reader) byte() byte {
	if len(r.b) < 1 {
		r.fail(errShort)
		return 0
	}
	v := r.b[0]
	r.b = r.b[1:]
	return v
}

// uint is a number up to most.
func (r *reader) uint(most uint64) uint64 {
	v, n := binary.Uvarint(r.b)
	switch {
	case n <= 0:
		r.fail(errShort)
		return 0
	case v > most:
		r.fail(fmt.Errorf("netplay: %d is more than %d", v, most))
		return 0
	}
	r.b = r.b[n:]
	return v
}

func (r *reader) int() int64 {
	v, n := binary.Varint(r.b)
	if n <= 0 {
		r.fail(errShort)
		return 0
	}
	r.b = r.b[n:]
	return v
}

func (r *reader) u64() uint64 {
	if len(r.b) < 8 {
		r.fail(errShort)
		return 0
	}
	v := binary.LittleEndian.Uint64(r.b)
	r.b = r.b[8:]
	return v
}

// float is a number from lo to hi, which rules out NaN and infinities.
func (r *reader) float(lo, hi float64) float64 {
	v := math.Float64frombits(r.u64())
	if !(v >= lo && v <= hi) {
		r.fail(errors.New("netplay: a number out of range"))
		return 0
	}
	return v
}

func (r *reader) string(most uint64) string {
	n := r.uint(most)
	if uint64(len(r.b)) < n {
		r.fail(errShort)
		return ""
	}
	s := string(r.b[:n])
	r.b = r.b[n:]
	return s
}

// done is the error, or that something follows the message.
func (r *reader) done() error {
	if r.err == nil && len(r.b) > 0 {
		r.err = errors.New("netplay: something follows the message")
	}
	return r.err
}

// command reads what appendCommand wrote.
func (r *reader) command() protocol.Command {
	c := protocol.Command{Kind: protocol.CommandKind(r.byte())}
	f := uint16(r.byte())
	f |= uint16(r.byte()) << 8
	if f > hasAll {
		r.fail(errors.New("netplay: an order with something unknown in it"))
	}
	if c.Kind == protocol.CmdNone || c.Kind > protocol.CmdLast {
		r.fail(fmt.Errorf("netplay: there is no order %d", c.Kind))
	}
	if f&hasTarget != 0 {
		c.Target = protocol.EntityID(r.uint(math.MaxUint32))
	}
	if f&hasBody != 0 {
		c.Body = protocol.BodyID(r.uint(math.MaxUint16))
	}
	if f&hasPos != 0 {
		c.Pos.X, c.Pos.Y, c.Pos.Z = r.float(-maxCoord, maxCoord), r.float(-maxCoord, maxCoord), r.float(-maxCoord, maxCoord)
	}
	if f&hasDef != 0 {
		c.Def = protocol.DefID(r.string(maxDef))
	}
	if f&hasCount != 0 {
		c.Count = int(r.uint(maxCount))
	}
	c.Append = f&hasAppend != 0
	if f&hasRadius != 0 {
		c.Radius = r.float(0, maxRadius)
	}
	if f&hasFacing != 0 {
		c.Facing.X, c.Facing.Y, c.Facing.Z = r.float(-maxFacing, maxFacing), r.float(-maxFacing, maxFacing), r.float(-maxFacing, maxFacing)
	}
	if f&hasPace != 0 {
		c.Pace = r.float(0, maxPace)
	}
	if f&hasUnits != 0 {
		n := int(r.uint(maxUnits))
		if n > len(r.b) { // each takes a byte at least: no memory for a lie
			r.fail(errShort)
			return protocol.Command{}
		}
		if n > 0 {
			c.Units = make([]protocol.EntityID, 0, n)
		}
		seen := make(map[protocol.EntityID]struct{}, n)
		id := int64(0)
		for range n {
			id += r.int()
			if id <= 0 || id > math.MaxUint32 {
				r.fail(errors.New("netplay: an order for a unit that can't be"))
				return protocol.Command{}
			}
			u := protocol.EntityID(id)
			if _, twice := seen[u]; twice {
				r.fail(errors.New("netplay: an order that names a unit twice"))
				return protocol.Command{}
			}
			seen[u] = struct{}{}
			c.Units = append(c.Units, u)
		}
	}
	if r.err != nil {
		return protocol.Command{}
	}
	return c
}

// tidy is c as it may be sent: what the other side would refuse is cut down,
// and an order that makes no sense is left out.
func tidy(c protocol.Command) (protocol.Command, bool) {
	for _, v := range [3]float64{c.Pos.X, c.Pos.Y, c.Pos.Z} {
		if !(math.Abs(v) <= maxCoord) {
			return c, false
		}
	}
	if !(c.Pace >= 0 && c.Pace <= maxPace) {
		c.Pace = 0
	}
	if !(c.Radius >= 0 && c.Radius <= maxRadius) || len(c.Def) > maxDef || c.Kind == protocol.CmdNone || c.Kind > protocol.CmdLast {
		return c, false
	}
	c.Count = min(max(c.Count, 0), maxCount)
	for _, v := range [3]float64{c.Facing.X, c.Facing.Y, c.Facing.Z} {
		if !(math.Abs(v) <= maxFacing) {
			c.Facing = mathx.Vec3{} // as if nobody had turned it
			break
		}
	}
	seen := make(map[protocol.EntityID]struct{}, len(c.Units))
	var units []protocol.EntityID
	for _, id := range c.Units {
		if _, twice := seen[id]; id == 0 || twice || len(units) == maxUnits {
			continue
		}
		seen[id] = struct{}{}
		units = append(units, id)
	}
	c.Units = units
	return c, true
}

// Tidy is orders as a match with other people would take them. They stay as
// they are when they were tidied before.
func Tidy(orders []protocol.Command) []protocol.Command {
	var out []protocol.Command
	for _, c := range orders {
		if t, ok := tidy(c); ok {
			out = append(out, t)
		}
	}
	return out
}

// weight is how much of a turn's room c takes.
func weight(c *protocol.Command) int { return 4 + len(c.Units) }
