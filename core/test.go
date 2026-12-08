package core

import (
	"context"
	"net"
	"net/netip"
	"strconv"
	"sync"

	"github.com/SUDOKU-ASCII/tsudoku/proxy"
	"github.com/SUDOKU-ASCII/tsudoku/session"
	"github.com/SUDOKU-ASCII/tsudoku/sudoku"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
)

// test times t through its node. With a TUN, the node is dialed on the
// physical network, which the TUN would otherwise carry through the node
// in use; its name is still resolved over DoH.
func (e *engine) test(t *ctl.Test) *ctl.Delay {
	dns := resolver(t.Config.DNS)
	dial := dns.Dial
	if e.phys != nil {
		dial = func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			ips, err := dns.Lookup(ctx, host)
			if err != nil {
				return nil, err
			}
			p, _ := strconv.Atoi(port)
			return e.phys.dialer.DialContext(ctx, network, netip.AddrPortFrom(ips[0], uint16(p)).String())
		}
	}
	return testNode(e.ctx, t, dial)
}

// tests runs a core's Tests, eight at once, and ends: the client's when
// no core runs.
func tests(c *ctl.Conn, l []ctl.Test) {
	slots := make(chan struct{}, 8)
	var wg sync.WaitGroup
	for i := range l {
		slots <- struct{}{}
		wg.Go(func() {
			dns := resolver(l[i].Config.DNS)
			c.Send(ctl.Event{Delay: testNode(context.Background(), &l[i], dns.Dial)})
			<-slots
		})
	}
	wg.Wait()
}

// testNode times a HEAD of t.URL through t's node, handshake and all,
// with a client of its own. A client can't be closed; what it dialed is,
// once done, which ends its sessions.
func testNode(ctx context.Context, t *ctl.Test, dial func(context.Context, string, string) (net.Conn, error)) *ctl.Delay {
	d := func(err error) *ctl.Delay { return &ctl.Delay{ID: t.ID, Error: err.Error()} }
	cfg := t.Config
	h3, err := prepare(&cfg)
	if err != nil {
		return d(err)
	}
	hs, err := session.NewClient(cfg.ServerKey, cfg.PrivateKey, cfg.PaddingRate)
	if err != nil {
		return d(err)
	}
	if cfg.LowEntropy {
		hs.Layout = sudoku.LowEntropy
	}
	var mu sync.Mutex
	var conns []net.Conn
	done := false
	keep := func(c net.Conn, err error) (net.Conn, error) {
		if err == nil {
			mu.Lock()
			if done {
				c.Close()
			}
			conns = append(conns, c)
			mu.Unlock()
		}
		return c, err
	}
	defer func() {
		mu.Lock()
		done = true
		for _, c := range conns {
			c.Close()
		}
		mu.Unlock()
	}()
	raw := dial
	dial = func(ctx context.Context, network, address string) (net.Conn, error) {
		return keep(raw(ctx, network, address))
	}
	cl := proxy.NewClient(cfg.Server, hs, 1)
	cl.Dial = func() (net.Conn, error) {
		ctx, cancel := context.WithTimeout(ctx, testTimeout)
		defer cancel()
		return dial(ctx, "tcp", cfg.Server)
	}
	if cfg.HTTPHT.Enable {
		hd := httphtDial(&cfg, h3, func(ctx context.Context, network, _ string) (net.Conn, error) {
			return dial(ctx, network, cfg.Server)
		})
		cl.Dial = func() (net.Conn, error) { return keep(hd()) }
	}
	r := head(ctx, cl.OpenTCP, t.URL)
	r.ID = t.ID
	return r
}
