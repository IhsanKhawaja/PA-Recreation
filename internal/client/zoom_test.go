package client

import "testing"

var windows = [][2]float64{{960, 600}, {1024, 640}, {1280, 720}, {1280, 800}, {1512, 982}, {1920, 1080}, {2560, 1440}, {3840, 2160}, {3440, 1440}}

// A menu made for 1280 × 800 fits every larger window at that window's scale, and a
// narrower one: at 960 the setup's lists of levels and styles had no room for a letter.
func TestZoomLeavesRoomForTheMenus(t *testing.T) {
	for _, sz := range windows {
		k := zoomFor(sz[0], sz[1])
		if sz[0]/k < 1279.9 {
			t.Errorf("%v at %.2f is %.0f wide", sz, k, sz[0]/k)
		}
		if usual := sz[0] >= 1280 && (sz[0] == 1280 || sz[1] <= 800); usual != (k == 1) {
			t.Errorf("%v: scale %.2f", sz, k)
		}
		if sz[0] > 1280 && sz[1] > 800 && (sz[0]/k < 1279.9 || sz[1]/k < 799.9) {
			t.Errorf("%v at %.2f leaves %.0f × %.0f", sz, k, sz[0]/k, sz[1]/k)
		}
	}
}

// At both ends of the UI scale the panels of a match are on the screen and beside
// each other.
func TestPanelsFitAtEveryUIScale(t *testing.T) {
	defer func(k float64) { hudK = k }(hudK)
	for _, sz := range windows {
		for _, own := range []float64{uiScaleRange[0], 1, uiScaleRange[1]} {
			w, h := sz[0], sz[1]
			hudK = hudScaleFor(w, h) * own
			corner := cornerPlate(w, h)
			orders := orderRects(orderCols*orderRows, mapRect(w, h))
			if last := orders[orderCols-1]; last.Max.X > w {
				t.Errorf("%v × %.2f: the orders end at %.0f", sz, own, last.Max.X)
			}
			build := tileRects(24, px(14), h-px(10))
			sel := selectionPanelRects(8, w, h-px(29))
			if l, r := sel[0].Min.X, sel[len(sel)-1].Max.X; l < podWidth() || r > corner.Min.X {
				t.Errorf("%v × %.2f: the selection reaches from %.0f to %.0f, and between the panels is %.0f to %.0f", sz, own, l, r, podWidth(), corner.Min.X)
			}
			if top, banners := build[0].Min.Y-px(panelEdge), px(132); top < banners {
				t.Errorf("%v × %.2f: the build menu begins at %.0f, above the warnings", sz, own, top)
			}
			if bar := resourceBarRects(w); bar[0].Min.X < 0 || bar[1].Max.X > w {
				t.Errorf("%v × %.2f: the gauges are off the screen", sz, own)
			}
		}
	}
}
