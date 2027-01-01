package client

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// The films of the menus, in a window of 1280 x 720.
func init() {
	uiFilms = map[string]func(*film){
		"menu":     filmMenu,
		"lobby":    filmLobby,
		"creator":  filmCreator,
		"war":      filmWar,
		"settings": filmSettings,
		"sandbox":  filmSandbox,
		"lesson":   filmLesson,
		"graphs":   filmGraphs,
		"watch":    filmWatch,
	}
}

var uiFilms map[string]func(*film)

// at goes there and clicks.
func (f *film) go2(x, y float32) {
	f.xy(26, x, y)
	f.wait(6)
	f.click()
	f.wait(12)
}

func filmMenu(f *film) {
	f.hidden = true
	f.xy(60, 1150, 632)
	f.click()
	f.wait(20)
	f.hidden = false
	f.at = rl.NewVector2(700, 420)
	f.pointer = true
	f.wait(50)
	for _, i := range []int{3, 2, 1, 0} {
		p := mainItems(1280, 720)[i].at
		f.xy(18, p.X-50, p.Y+4)
		f.wait(12)
	}
	f.click()
	f.wait(50)
	f.go2(286, 204) // five planets
	f.go2(406, 299) // another system
	f.go2(406, 299)
	f.go2(574, 156)  // an ally
	f.go2(1176, 116) // a third team
	f.wait(20)
	f.go2(780, 624)
	f.wait(170)
}

func filmLobby(f *film) {
	f.pointer = true
	f.skip(60)
	f.wait(60)
	f.go2(484, 114)
	f.wait(10)
	f.go2(1186, 248)
	f.go2(1176, 174)
	f.wait(20)
	f.go2(708, 570)
	f.wait(110)
}

func filmCreator(f *film) {
	f.pointer = true
	f.skip(60)
	f.wait(40)
	f.xy(20, 124, 226)
	f.click()
	f.wait(20)
	f.go2(124, 318)
	f.wait(20)
	f.go2(326, 624)
	f.wait(80)
	f.go2(456, 308)
	f.wait(40)
	f.go2(456, 308)
	f.wait(60)
	f.xy(24, 408, 440)
	f.press(0)
	f.xy(50, 520, 440)
	f.release(0)
	f.wait(60)
	f.go2(142, 204)
	f.wait(16)
	f.go2(142, 456) // a volcano world
	f.wait(170)
}

func filmWar(f *film) {
	f.pointer = true
	f.skip(60)
	f.wait(50)
	f.xy(30, 390, 420)
	f.wait(30)
	f.go2(888, 420)
	f.wait(90)
	f.go2(1016, 546)
	f.wait(110)
	c, _ := findCommander(f.a.curr, localPlayer)
	f.fly(150, c.Pos.Norm(), 1.45)
	f.wait(90)
}

func filmSettings(f *film) {
	f.pointer = true
	f.home1(1.6)
	f.wait(40)
	f.key(rl.KeyEscape)
	f.wait(30)
	i := 0
	for j, it := range f.a.pauseItems() {
		if it.id == pauseSettings {
			i = j
		}
	}
	z := func(r screenRect) (float32, float32) {
		p := rectMid(r)
		k := float32(zoomFor(1280, 720))
		return p.X * k, p.Y * k
	}
	f.go2(z(pauseMenuRects(f.a.pauseItems(), winW(), winH())[i]))
	f.wait(20)
	l := func() settingsLayout {
		return layoutSettings(winW(), winH(), len(settingItems(f.a.pause.tab, f.a.draftQuality())))
	}
	for t := range int(numTabs) {
		f.go2(z(l().tabs[t]))
		if t != int(tabGameplay) {
			f.wait(2)
		}
	}
	f.wait(16)
	ix, iy := z(l().rows[0]) // icons: always, the one before
	f.xy(26, ix, iy)
	f.wait(6)
	f.rclick()
	f.wait(10)
	r := l().rows[2] // and larger
	x, y := z(r)
	x0 := float32(r.Min.X) + float32(r.Max.X-r.Min.X)*0.2
	f.xy(26, x0, y)
	f.press(0)
	f.xy(36, x+60, y)
	f.release(0)
	f.wait(24)
	f.go2(z(l().apply))
	f.wait(24)
	f.go2(z(l().back))
	f.wait(20)
	f.key(rl.KeyEscape)
	f.wait(150)
}

// home1 is over the first player's things, with nothing selected.
func (f *film) home1(dist float64) {
	f.hidden = true
	f.view(f.home(""), dist)
	f.wait(60)
	f.key(rl.KeyEscape)
	f.wait(20)
	f.hidden = false
}

// sandDo clicks the sandbox's button that says text.
func (f *film) sandDo(text string) {
	for _, k := range f.a.sand.keys {
		if k.text == text {
			p := rectMid(k.box)
			f.go2(p.X, p.Y)
			return
		}
	}
	println("film: no button", text)
}

func (f *film) sandTab(name string) {
	for i, t := range f.a.input.roles.tabs {
		if t.def.Name == name && i < len(f.a.input.tabRows) {
			p := rectMid(f.a.input.tabRows[i])
			f.go2(p.X, p.Y)
			return
		}
	}
	println("film: no tab", name)
}

func (f *film) put(def protocol.DefID, x, y float32) {
	f.to(24, f.tile(def))
	f.wait(4)
	f.click()
	f.xy(26, x, y)
	f.wait(4)
	f.click()
	f.wait(6)
	f.key(rl.KeyEscape)
}

func filmSandbox(f *film) {
	f.pointer = true
	f.at = rl.NewVector2(640, 330)
	f.home1(1.55)
	f.wait(40)
	f.sandDo("×10")
	f.sandTab("Tanks")
	f.put("light_tank", 560, 420)
	f.put("tank_adv", 700, 460)
	f.sandTab("Titans")
	f.sandDo("×1")
	f.put("titan_bot", 850, 385)
	f.sandDo("Player 2")
	f.sandDo("×100")
	f.sandTab("Bots")
	f.put("assault_bot", 760, 170)
	f.wait(360)
}

func filmLesson(f *film) {
	f.pointer = true
	f.skip(60)
	f.wait(50)
	f.go2(814, 398)
	f.wait(45)
	f.skip(230)
	f.wait(400)
	c, _ := findCommander(f.a.curr, localPlayer)
	spots := f.metalNear(c.Pos.Norm(), 3)
	f.to(34, f.tile("metal_extractor"))
	f.wait(10)
	f.click()
	f.wait(10)
	f.keyDown(rl.KeyLeftShift)
	for _, s := range spots {
		f.to(26, f.spot(s.Norm()))
		f.wait(6)
		f.click()
	}
	f.keyUp(rl.KeyLeftShift)
	f.wait(10)
	f.key(rl.KeyEscape)
	f.xy(20, 760, 470)
	f.lapse = 6
	f.done(2400, 3, "metal_extractor")
	f.lapse = 1
	f.wait(150)
}

func filmGraphs(f *film) {
	f.pointer = true
	f.skip(230)
	f.wait(70)
	f.go2(494, 484)
	f.wait(50)
	f.xy(50, 180, 260)
	f.xy(130, 590, 260)
	f.wait(20)
	f.xy(40, 740, 520)
	f.xy(110, 1080, 520)
	f.wait(50)
}

func filmWatch(f *film) {
	f.pointer = true
	f.wait(300)
}
