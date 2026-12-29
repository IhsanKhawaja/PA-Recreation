package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/connect"
	"github.com/IhsanKhawaja/PA-Recreation/internal/nostr"
)

// more are public relays that could take the place of one of
// connect.DefaultRelays that stops working. The list is from Trystero
// (github.com/dmotz/trystero), which uses them for the same thing.
var more = []string{
	"wss://fanfares.nostr1.com", "wss://no.str.cr", "wss://nostr.azzamo.net", "wss://nostr.chaima.info", "wss://nostr.data.haus",
	"wss://nostr.hifish.org", "wss://nostr.liberty.fans", "wss://nostr.overmind.lol", "wss://nostr.sathoarder.com", "wss://nostrelay.circum.space",
	"wss://relay.angor.io", "wss://relay.dwadziesciajeden.pl", "wss://relay.fundstr.me", "wss://relay.guggero.org", "wss://relay.masize.com",
	"wss://relay.minibolt.info", "wss://relay.mostro.network", "wss://relay.nostr.com", "wss://relay.nostrhub.fr", "wss://relay.notoshi.win",
	"wss://soloco.nl", "wss://yabu.me",
}

// relays sends a message as big as a player's through each relay, one at a time.
func relays() {
	list := append(slices.Clone(connect.DefaultRelays), more...)
	says := make([]string, len(list))
	var all sync.WaitGroup
	for i, u := range list {
		all.Go(func() { says[i] = tryRelay(u) })
	}
	all.Wait()
	good := 0
	for i, u := range list {
		mark := " "
		if i < len(connect.DefaultRelays) {
			mark = "*"
			if strings.HasPrefix(says[i], "works") {
				good++
			}
		}
		fmt.Printf("%s %-36s %s\n", mark, u, says[i])
	}
	fmt.Printf("%d of the game's own %d (*) work\n", good, len(connect.DefaultRelays))
}

func tryRelay(url string) string {
	ctx, stop := context.WithTimeout(context.Background(), 12*time.Second)
	defer stop()
	raw := make([]byte, 64)
	rand.Read(raw)
	last := make(chan string, 100)
	log := func(f string, a ...any) {
		select {
		case last <- fmt.Sprintf(f, a...):
		default:
		}
	}
	here, there := hex.EncodeToString(raw[:32]), hex.EncodeToString(raw[32:])
	began := time.Now()
	a, b := nostr.Open(ctx, []string{url}, here, log), nostr.Open(ctx, []string{url}, there, log)
	for a.Up() == 0 || b.Up() == 0 {
		if ctx.Err() != nil {
			return "doesn't answer: " + reason(last)
		}
		time.Sleep(5 * time.Millisecond)
	}
	open := time.Since(began)
	began = time.Now()
	a.Put(there, strings.Repeat("Orbitfall", 400)+"====", 5*time.Second)
	select {
	case <-b.Got():
		return fmt.Sprintf("works: open after %v, a message takes %v", open.Round(time.Millisecond), time.Since(began).Round(time.Millisecond))
	case <-ctx.Done():
		return "passes nothing on: " + reason(last)
	}
}

func reason(last chan string) string {
	select {
	case s := <-last:
		return s
	default:
		return "no word"
	}
}
