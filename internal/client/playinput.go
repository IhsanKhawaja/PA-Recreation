package client

import rl "github.com/gen2brain/raylib-go/raylib"

// Filming a match (branch film/practice-match, not for main): the input functions
// the client reads, which answer from a recorded or scripted hand when there
// is one, and from the mouse and keyboard otherwise.

// playInput is one frame of a player's hands.
type playInput struct {
	X, Y  float32
	Btn   uint8 // 1 left, 2 right, 4 middle
	Shift bool
	Ctrl  bool
	Alt   bool
	Wheel float32
	Keys  []int32
}

type playState struct {
	now, was playInput
	keys     []int32
	chars    []int32
	frame    int
}

// playing is the hand that plays, nil in the game itself.
var playing *playState

func (p *playState) begin(in playInput) {
	p.was, p.now = p.now, in
	p.keys, p.chars = append(p.keys[:0], in.Keys...), append(p.chars[:0], in.Keys...)
	p.frame++
}

func btnBit(b rl.MouseButton) uint8 {
	switch b {
	case rl.MouseButtonLeft:
		return 1
	case rl.MouseButtonRight:
		return 2
	case rl.MouseButtonMiddle:
		return 4
	}
	return 0
}

func mouseAt() rl.Vector2 {
	if p := playing; p != nil {
		return rl.NewVector2(p.now.X, p.now.Y)
	}
	return rl.GetMousePosition()
}

func mouseMoved() rl.Vector2 {
	if p := playing; p != nil {
		return rl.NewVector2(p.now.X-p.was.X, p.now.Y-p.was.Y)
	}
	return rl.GetMouseDelta()
}

func mouseDown(b rl.MouseButton) bool {
	if p := playing; p != nil {
		return p.now.Btn&btnBit(b) != 0
	}
	return rl.IsMouseButtonDown(b)
}

func mousePressed(b rl.MouseButton) bool {
	if p := playing; p != nil {
		return p.now.Btn&btnBit(b) != 0 && p.was.Btn&btnBit(b) == 0
	}
	return rl.IsMouseButtonPressed(b)
}

func mouseReleased(b rl.MouseButton) bool {
	if p := playing; p != nil {
		return p.now.Btn&btnBit(b) == 0 && p.was.Btn&btnBit(b) != 0
	}
	return rl.IsMouseButtonReleased(b)
}

func wheelMoved() float32 {
	if p := playing; p != nil {
		return p.now.Wheel
	}
	return rl.GetMouseWheelMove()
}

func keyDown(k int32) bool {
	if p := playing; p != nil {
		return k == rl.KeyLeftShift && p.now.Shift || k == rl.KeyLeftControl && p.now.Ctrl || k == rl.KeyLeftAlt && p.now.Alt
	}
	return rl.IsKeyDown(k)
}

func keyPressed(k int32) bool {
	if p := playing; p != nil {
		for _, q := range p.now.Keys {
			if q == k {
				return true
			}
		}
		return false
	}
	return rl.IsKeyPressed(k)
}

func keyRepeat(k int32) bool { return playing == nil && rl.IsKeyPressedRepeat(k) }

func nextKey() int32 {
	if p := playing; p != nil {
		if len(p.keys) == 0 {
			return 0
		}
		k := p.keys[0]
		p.keys = p.keys[1:]
		return k
	}
	return rl.GetKeyPressed()
}

func nextChar() int32 {
	if p := playing; p != nil { // digits are all there is to type
		for len(p.chars) > 0 {
			k := p.chars[0]
			p.chars = p.chars[1:]
			if k >= rl.KeyZero && k <= rl.KeyNine {
				return k
			}
		}
		return 0
	}
	return rl.GetCharPressed()
}

func clockNow() float64 {
	if p := playing; p != nil {
		return float64(p.frame) / 60
	}
	return rl.GetTime()
}

func frameTime() float32 {
	if playing != nil {
		return 1.0 / 60
	}
	return rl.GetFrameTime()
}
