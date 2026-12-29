package connect

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"sync"
	"time"

	"github.com/pion/ice/v4"
	"github.com/pion/logging"
	"github.com/pion/sctp"
	"github.com/pion/stun/v4"
)

// path is one end of a direct way to the other player.
type path struct {
	agent *ice.Agent
	assoc *sctp.Association
	*sctp.Stream

	wmu  sync.Mutex
	in   []byte // a message as it arrived
	rest []byte // what of it hasn't been read yet
	once sync.Once
}

// offer is what the other game needs to know to find this one. It comes from
// a stranger: see check.
type offer struct {
	Frag  string   `json:"frag"`
	Pass  string   `json:"pass"`
	Addrs []string `json:"addrs"` // ICE candidates
}

var noOffer = json.RawMessage(`{}`)

const (
	maxAddrs   = 30
	gatherTime = 3 * time.Second
	message    = 16 << 10 // bytes that a Write sends at a time
)

func (o *offer) check() error {
	if len(o.Frag) < 4 || len(o.Frag) > 256 || len(o.Pass) < 22 || len(o.Pass) > 256 {
		return errors.New("the other game offers none")
	}
	if len(o.Addrs) > maxAddrs {
		o.Addrs = o.Addrs[:maxAddrs]
	}
	return nil
}

// newPath looks for the addresses that this computer has, and returns them for
// the other game.
func newPath(ctx context.Context, o Options) (*path, json.RawMessage, error) {
	servers := o.STUN
	if servers == nil {
		servers = DefaultSTUN
	}
	var urls []*stun.URI
	for _, s := range servers {
		u, err := stun.ParseURI(s)
		if err != nil {
			return nil, nil, err
		}
		urls = append(urls, u)
	}
	wait := gatherTime - time.Second/2
	tries := uint16(25) // five seconds for each pair of addresses: the two don't start at the same moment
	a, err := ice.NewAgent(&ice.AgentConfig{
		Urls:               urls,
		NetworkTypes:       []ice.NetworkType{ice.NetworkTypeUDP4, ice.NetworkTypeUDP6},
		CandidateTypes:     []ice.CandidateType{ice.CandidateTypeHost, ice.CandidateTypeServerReflexive},
		MulticastDNSMode:   ice.MulticastDNSModeDisabled,
		DisableActiveTCP:   true,
		STUNGatherTimeout:  &wait,
		MaxBindingRequests: &tries,
		IncludeLoopback:    o.Loopback,
		// A stranger's list of addresses must not make this computer talk to itself.
		RemoteIPFilter: func(ip net.IP) bool {
			return !ip.IsUnspecified() && !ip.IsMulticast() && (o.Loopback || !ip.IsLoopback()) && !ip.Equal(net.IPv4bcast)
		},
		LoggerFactory: &logging.DefaultLoggerFactory{Writer: io.Discard, DefaultLogLevel: logging.LogLevelDisabled},
	})
	if err != nil {
		return nil, nil, err
	}
	p := &path{agent: a}
	var mine offer
	mu, done, seen := sync.Mutex{}, make(chan struct{}), make(chan struct{}, maxAddrs)
	err = a.OnCandidate(func(c ice.Candidate) {
		mu.Lock()
		defer mu.Unlock()
		if c == nil {
			close(done)
			return
		}
		if len(mine.Addrs) < maxAddrs {
			mine.Addrs = append(mine.Addrs, c.Marshal())
			if c.Type() == ice.CandidateTypeServerReflexive {
				seen <- struct{}{}
			}
		}
	})
	if err == nil {
		mine.Frag, mine.Pass, err = a.GetLocalUserCredentials()
	}
	if err == nil {
		err = a.GatherCandidates()
	}
	if err != nil {
		p.Close()
		return nil, nil, err
	}
	// Once one server has said how this computer looks from outside, the
	// others have a moment longer.
	limit := time.After(gatherTime)
	for more := true; more; {
		select {
		case <-done:
			more = false
		case <-seen:
			limit = time.After(300 * time.Millisecond)
		case <-limit:
			more = false
		case <-ctx.Done():
			p.Close()
			return nil, nil, ctx.Err()
		}
	}
	mu.Lock()
	b, err := json.Marshal(mine)
	mu.Unlock()
	return p, b, err
}

// connect finds the way to the game that made theirs, and starts the stream on
// it. One of the two leads: the guest.
func (p *path) connect(ctx context.Context, theirs json.RawMessage, lead bool) (net.Conn, error) {
	var o offer
	if err := json.Unmarshal(theirs, &o); err != nil {
		return nil, err
	}
	if err := o.check(); err != nil {
		return nil, err
	}
	for _, s := range o.Addrs {
		if c, err := ice.UnmarshalCandidate(s); err == nil {
			p.agent.AddRemoteCandidate(c) // one that doesn't work is just not used
		}
	}
	reach := p.agent.Accept
	if lead {
		reach = p.agent.Dial
	}
	c, err := reach(ctx, o.Frag, o.Pass)
	if err != nil {
		return nil, err
	}
	// From here on closing the agent is what ends every wait.
	defer context.AfterFunc(ctx, func() { p.agent.Close() })()
	log := sctp.WithLoggerFactory(&logging.DefaultLoggerFactory{Writer: io.Discard, DefaultLogLevel: logging.LogLevelDisabled})
	// Orders are few and small, so a lost packet is mostly noticed by the clock
	// and not by later ones: a second, SCTP's usual shortest wait, would be
	// felt by every player.
	quick := sctp.WithRTOMin(150)
	slowest := sctp.WithRTOMax(2000)
	if lead {
		if p.assoc, err = sctp.ClientContext(ctx, sctp.WithNetConn(c), log, quick, slowest, sctp.WithBlockWrite(true)); err == nil {
			p.Stream, err = p.assoc.OpenStream(0, sctp.PayloadTypeWebRTCBinary)
		}
	} else {
		if p.assoc, err = sctp.ServerWithOptions(sctp.WithNetConn(c), log, quick, slowest, sctp.WithBlockWrite(true)); err == nil {
			p.Stream, err = p.assoc.AcceptStream()
		}
	}
	if err != nil {
		return nil, err
	}
	p.Stream.SetReliabilityParams(false, sctp.ReliabilityTypeReliable, 0)
	p.in = make([]byte, 64<<10)
	return p, nil
}

func (p *path) Read(b []byte) (int, error) {
	if len(p.rest) == 0 {
		n, err := p.Stream.Read(p.in)
		if err != nil {
			return 0, err
		}
		p.rest = p.in[:n]
	}
	n := copy(b, p.rest)
	p.rest = p.rest[n:]
	return n, nil
}

func (p *path) Write(b []byte) (int, error) {
	p.wmu.Lock()
	defer p.wmu.Unlock()
	n := 0
	for n < len(b) {
		k, err := p.Stream.Write(b[n:min(len(b), n+message)])
		if n += k; err != nil {
			return n, err
		}
	}
	return n, nil
}

// Close hangs up. What was written before still arrives, if it can within a
// second or two.
func (p *path) Close() error {
	p.once.Do(func() {
		closing.Add(1)
		go func() {
			defer closing.Done()
			if p.assoc != nil {
				ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
				p.assoc.Shutdown(ctx)
				stop()
				p.assoc.Close()
			}
			p.agent.Close()
		}()
	})
	return nil
}

func (p *path) LocalAddr() net.Addr  { return p.addr(true) }
func (p *path) RemoteAddr() net.Addr { return p.addr(false) }

func (p *path) addr(local bool) net.Addr {
	if pair, err := p.agent.GetSelectedCandidatePair(); err == nil && pair != nil {
		c := pair.Remote
		if local {
			c = pair.Local
		}
		return &net.UDPAddr{IP: net.ParseIP(c.Address()), Port: c.Port()}
	}
	return &net.UDPAddr{}
}
