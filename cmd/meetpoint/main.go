// Command meetpoint is the meeting point for matches over the internet: it
// gives out join codes, introduces the players' games to each other, and passes
// their encrypted bytes on when they can't connect directly.
//
//	go run ./cmd/meetpoint                 # on this computer, for trying it out
//
// docs/MEETING-POINT.md says how to put it online.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/IhsanKhawaja/PA-Recreation/internal/meet"
)

func main() {
	at := flag.String("listen", "", "address to listen at (default: port $PORT, or 127.0.0.1:8080)")
	header := flag.String("ip-header", os.Getenv("IP_HEADER"), "behind a hosting service: the header in which it puts the visitor's address (default: $IP_HEADER)")
	flag.Parse()
	if *at == "" {
		if *at = "127.0.0.1:8080"; os.Getenv("PORT") != "" { // hosting services say so
			*at = ":" + os.Getenv("PORT")
		}
	}
	p := meet.NewPoint()
	p.Header, p.Log = *header, log.Printf
	s := &http.Server{Addr: *at, Handler: p, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: time.Minute, MaxHeaderBytes: 16 << 10}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		s.Close()
	}()
	log.Println("meeting point at", *at)
	if err := s.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
