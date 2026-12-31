package netplay

import "testing"

// Games of different versions have to understand hello, lobby and bye, to say who is
// the older one. Released versions have these numbers.
func TestKindsStay(t *testing.T) {
	for want, k := range map[byte]msgKind{1: msgHello, 9: msgSay, 10: msgLobby, 15: msgPing, 16: msgBye, 17: msgSaid} {
		if byte(k) != want {
			t.Errorf("a message kind has number %d, want %d", k, want)
		}
	}
}
