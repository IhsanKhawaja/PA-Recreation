package client

import "testing"

func TestAudioLevels(t *testing.T) {
	m, mu := audioLevels(AudioSettings{Master: 1, Music: 0.5})
	if m != float32(audioMaster) || mu != float32(audioMusic*0.5) {
		t.Fatalf("got %v %v", m, mu)
	}
	m, mu = audioLevels(AudioSettings{Master: -1, Music: 9})
	if m != 0 || mu != float32(audioMusic) {
		t.Fatalf("clamp: %v %v", m, mu)
	}
}
