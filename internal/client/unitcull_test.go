package client

import "testing"

func TestModelTooSmall(t *testing.T) {
	const h, fov = 800.0, 45.0
	if p := modelPx(5, 6000, h, fov); p > 2 || p < 0.5 {
		t.Errorf("far px = %v", p)
	}
	if modelPx(5, 100, h, fov) < 60 {
		t.Error("near unit should be big")
	}
	if modelPx(5, 0, h, fov) < 1e9 {
		t.Error("zero distance is never small")
	}
	if !modelTooSmall(10, 9) || modelTooSmall(11, 9) || modelTooSmall(30, 9) {
		t.Error("threshold not at tinyModelFrac of the icon")
	}
	if !modelTooSmall(35, 30) || modelTooSmall(37, 30) {
		t.Error("threshold must scale with the icon")
	}
}
