// Package core is the process that carries the traffic: a tsudoku client,
// and with a TUN, the system's traffic through it. It runs one node with
// one configuration; to change them, it starts its successor and ends,
// since a tsudoku client cannot be stopped in place.
package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku/api"
	"github.com/SUDOKU-ASCII/tsudoku/doh"
	"github.com/SUDOKU-ASCII/tsudoku/httpht"
	"github.com/SUDOKU-ASCII/tsudoku/proxy"
	"github.com/SUDOKU-ASCII/tsudoku/route"
	"github.com/SUDOKU-ASCII/tsudoku/session"
	"github.com/SUDOKU-ASCII/tsudoku/sudoku"
	"github.com/sagernet/sing-tun"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-client/profile"
	"github.com/SUDOKU-ASCII/tsudoku-client/sysnet"
	"github.com/SUDOKU-ASCII/tsudoku-client/vpn"
)

type engine struct {
	ctx    context.Context
	cancel context.CancelFunc
	st     *ctl.Start
	cfg    *profile.Config
	cl     *proxy.Client
	open   func(address string) (net.Conn, error) // through the server, always
	rt     *route.Router
	dns    *doh.Resolver
	far    *farDNS      // abroad, through the server, for names no rule routes
	h      http.Handler // tsudoku's API
	ln     net.Listener // the proxy's
	apiLn  net.Listener

	// With a TUN.
	phys    *physical
	fake    *fakeIPs
	flows   *flows
	ds      *dnsServer
	tunIf   tun.Tun
	stack   tun.Stack
	tunName string

	direct struct { // names sent direct by their address, which tsudoku's tracker shows as proxied
		sync.Map
		n atomic.Int32
	}

	sessions struct { // server connections, closed when an in-process core stops
		mu    sync.Mutex
		done  bool
		conns map[*trackedConn]struct{}
	}
	quicPool atomic.Pointer[proxy.Client]
	newQUIC  func() *proxy.Client

	quietCh chan bool // latest quiet state for report

	logMu   sync.Mutex         // the client and the API set the level
	logStop context.CancelFunc // the forwarding of tsudoku's log
}

type trackedConn struct {
	net.Conn
	e    *engine
	once sync.Once
}

func (tc *trackedConn) Close() error {
	tc.once.Do(func() {
		tc.e.sessions.mu.Lock()
		delete(tc.e.sessions.conns, tc)
		tc.e.sessions.mu.Unlock()
	})
	return tc.Conn.Close()
}

// Serve runs a core in the client's own process, for platforms such as
// Android where the system's VpnService lives in the app.
func Serve(control, token string) error {
	c, err := ctl.Dial(control, token)
	if err != nil {
		return err
	}
	defer c.Close()
	var st ctl.Start
	if err := c.Recv(&st); err != nil {
		return err
	}
	if st.Tests != nil {
		tests(c, st.Tests)
		return nil
	}
	next := ""
	defer func() {
		if next == "" {
			vpn.StopService()
		}
	}()
	resetLogState(c)
	defer func() {
		logTo.CompareAndSwap(c, nil)
		setLogQuiet(false, nil)
	}()
	e, err := begin(c, &st)
	if err != nil {
		return err
	}
	next = e.serve(c)
	e.stop()
	if next != "" {
		go Serve(control, next)
	}
	return nil
}

// Run runs the core for the client at control, which proves itself with
// the token in tokenFile, until the client goes or asks for a successor.
func Run(control, tokenFile string) error {
	token, err := os.ReadFile(tokenFile)
	os.Remove(tokenFile)
	if err != nil {
		return err
	}
	c, err := ctl.Dial(control, strings.TrimSpace(string(token)))
	if err != nil {
		return err
	}
	// c closes as the process ends, after its last words: closed before,
	// the client could look for them before they are written.
	quiet(filepath.Dir(tokenFile))
	sig := make(chan os.Signal, 1) // ending as if the client went
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { <-sig; c.Close() }()
	var st ctl.Start
	if err := c.Recv(&st); err != nil {
		return err
	}
	resetLogState(c)
	if st.Tests != nil {
		tests(c, st.Tests)
		return nil
	}
	e, err := begin(c, &st)
	if err != nil {
		return err
	}
	next := e.serve(c)
	if next == "" && st.System != "" {
		// A client that closes us puts the system's settings back first,
		// and removes the file. One killed left them pointing at us, the
		// DNS at the TUN: they go back before it goes, so the machine is
		// not left without a network.
		if err := sysnet.Undo(st.System); err != nil {
			fmt.Fprintln(os.Stderr, "tsudoku-core: the system's settings:", err)
		}
	}
	e.stop()
	if next != "" {
		return spawn(control, tokenFile, next)
	}
	return nil
}

// begin starts st's client and tells c it is ready, or why not.
func begin(c *ctl.Conn, st *ctl.Start) (*engine, error) {
	e, err := start(st)
	if err != nil {
		c.Send(ctl.Event{Fatal: err.Error()})
		return nil, err
	}
	ready := &ctl.Ready{TUN: e.tunName}
	if e.tunName != "" {
		ready.DNS = tunDNS.String()
	}
	if e.apiLn != nil {
		ready.API = e.apiLn.Addr().String()
	}
	c.Send(ctl.Event{Ready: ready})
	go e.report(c)
	return e, nil
}

// start runs st's client.
func start(st *ctl.Start) (e *engine, err error) {
	cfg := &st.Config
	e = &engine{st: st, cfg: cfg, quietCh: make(chan bool, 1)}
	e.sessions.conns = make(map[*trackedConn]struct{})
	e.ctx, e.cancel = context.WithCancel(context.Background())
	undo := e // e is nil once an error is returned
	defer func() {
		if err != nil {
			undo.stop()
		}
	}()
	h3, err := prepare(cfg)
	if err != nil {
		return nil, err
	}
	hc, err := session.NewClient(cfg.ServerKey, cfg.PrivateKey, cfg.PaddingRate)
	if err != nil {
		return nil, err
	}
	if cfg.LowEntropy {
		hc.Layout = sudoku.LowEntropy
	}
	if e.rt, err = route.New(cfg.Mode, cfg.Rules); err != nil {
		return nil, err
	}
	e.dns = resolver(cfg.DNS)

	// With a TUN, the server is reached by its address, found now: through
	// the TUN, finding it would wait on itself.
	server := cfg.Server
	var serverIP netip.Addr
	if st.TUN {
		host, port, err := net.SplitHostPort(cfg.Server)
		if err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(e.ctx, 15*time.Second)
		ips, err := e.dns.Lookup(ctx, host)
		cancel()
		if err == nil && len(ips) == 0 {
			err = errors.New("no address")
		}
		if err != nil {
			return nil, fmt.Errorf("server %s: %w", host, err)
		}
		serverIP = ips[0]
		server = net.JoinHostPort(serverIP.String(), port)
	}
	if cfg.Listen != "" {
		if e.ln, err = net.Listen("tcp", cfg.Listen); err != nil {
			return nil, err
		}
	}

	cl := proxy.NewClient(server, hc, cfg.Conns)
	cl.Router, cl.DNS, cl.Track = e.rt, e.dns, proxy.NewTracker()
	e.cl = cl
	keep := func(c net.Conn, err error) (net.Conn, error) {
		if err != nil {
			return nil, err
		}
		tc := &trackedConn{Conn: c, e: e}
		e.sessions.mu.Lock()
		if e.sessions.done {
			e.sessions.mu.Unlock()
			c.Close()
			return nil, net.ErrClosed
		}
		e.sessions.conns[tc] = struct{}{}
		e.sessions.mu.Unlock()
		return tc, nil
	}
	rawDial := cl.Dial
	cl.Dial = func() (net.Conn, error) { return keep(rawDial()) }
	switch {
	case cfg.HTTPHT.Enable:
		hd := httphtDial(cfg, h3, func(ctx context.Context, network, _ string) (net.Conn, error) {
			return e.dns.Dial(ctx, network, server)
		})
		cl.Dial = func() (net.Conn, error) { return keep(hd()) }
	case cfg.UDP == "on":
		e.newQUIC = func() *proxy.Client {
			q := proxy.NewClient(server, hc, cfg.Conns)
			q.Router, q.DNS, q.Track = e.rt, e.dns, cl.Track
			return q
		}
		e.quicPool.Store(cl)
		cl.OpenUDP = func() (proxy.Datagrams, error) { return e.quicPool.Load().DialUDP() }
	case cfg.UDP == "force":
		e.newQUIC = func() *proxy.Client {
			q := proxy.NewClient(server, hc, cfg.Conns)
			q.Router, q.DNS, q.Track = e.rt, e.dns, cl.Track
			return q
		}
		e.quicPool.Store(cl)
		cl.OpenTCP = func(address string) (net.Conn, error) { return e.quicPool.Load().DialTCP(address) }
		cl.OpenUDP = func() (proxy.Datagrams, error) { return e.quicPool.Load().DialUDP() }
	}
	// tsudoku routes a name by the rules of names alone; what they miss
	// is routed by its address here, as the TUN's flows are.
	e.open = cl.OpenTCP
	e.far = newFarDNS(e.open)
	cl.OpenTCP = func(address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return e.open(address)
		}
		ip, rule := e.byAddress(e.ctx, host)
		if rule == "" {
			return e.open(address)
		}
		e.direct.Store(host, rule)
		if e.direct.n.Add(1) > 4096 {
			e.direct.Clear()
			e.direct.n.Store(0)
		}
		ctx, cancel := context.WithTimeout(e.ctx, testTimeout)
		defer cancel()
		d := &net.Dialer{KeepAlive: doh.KeepAlive}
		if e.phys != nil {
			d = &e.phys.dialer
		}
		return d.DialContext(ctx, "tcp", net.JoinHostPort(ip.String(), port))
	}

	if st.TUN {
		if e.phys, err = newPhysical(); err != nil {
			return nil, err
		}
		e.fake, e.flows = newFakeIPs(st.Handover), newFlows()
		lan := localServers(e.phys.ifName())
		if h := st.Handover; h != nil && len(h.LAN) > 0 {
			lan = lan[:0]
			for _, s := range h.LAN {
				if ip, err := netip.ParseAddr(s); err == nil {
					lan = append(lan, ip)
				}
			}
		}
		if err := e.startTUN(serverIP, lan); err != nil {
			return nil, fmt.Errorf("tun: %w", err)
		}
	}

	if len(cfg.Expose) > 0 {
		if err := cl.Expose(cfg.Expose); err != nil {
			return nil, err
		}
	}
	e.h = (&api.Client{Proxy: cl, DNS: e.dns, Name: cfg.Server, Listen: cfg.Listen}).Handler(cfg.API.UI)
	e.setLevel(cfg.Log)
	if cfg.API.Listen != "" {
		if e.apiLn, err = net.Listen("tcp", cfg.API.Listen); err != nil {
			return nil, fmt.Errorf("api: %w", err)
		}
		go api.Serve(e.apiLn, cfg.API.Secret, e.external())
	}
	// Lists are fetched directly, and if that fails, through the server.
	transport := func(dial func(context.Context, string, string) (net.Conn, error)) *http.Client {
		return &http.Client{Transport: &http.Transport{DialContext: dial, ForceAttemptHTTP2: true,
			TLSHandshakeTimeout: 10 * time.Second, IdleConnTimeout: time.Minute}}
	}
	e.rt.Start(transport(e.dns.Dial), transport(cl.DialProxy))
	if e.ln != nil {
		go cl.Serve(e.ln)
	}
	logf(lInfo, "core › server %s · %s mode · tun %v", cfg.Server, e.rt.Mode(), st.TUN)
	return e, nil
}

// domestic are the DoH servers that resolve what is dialed direct, unless
// the config names others: a server abroad would answer with a CDN's
// address abroad, and keeping to the one that answered last, tsudoku's
// resolver would keep to it.
var domestic = []string{"https://223.5.5.5/dns-query", "https://1.12.12.12/dns-query"}

// dohAddrs are the addresses of the DoH servers resolver asks, of those
// given by one.
func dohAddrs(servers []string) []netip.Addr {
	if len(servers) == 0 {
		servers = domestic
	}
	var l []netip.Addr
	for _, s := range servers {
		if u, err := url.Parse(s); err == nil {
			if ip, err := netip.ParseAddr(u.Hostname()); err == nil {
				l = append(l, ip.Unmap())
			}
		}
	}
	return l
}

func resolver(servers []string) *doh.Resolver {
	if len(servers) == 0 {
		servers = domestic
	}
	return doh.New(servers)
}

// byAddress is the address of host, found over DoH abroad, through the
// server, then in China if it is there, and the rule that
// routes it direct, if pac mode would send host through the server for
// want of a rule of names: a site in China off the lists of names is
// still on the list of its networks. "" if not.
func (e *engine) byAddress(ctx context.Context, host string) (netip.Addr, string) {
	if _, err := netip.ParseAddr(host); err == nil || e.rt.Mode() != "pac" {
		return netip.Addr{}, ""
	}
	if a, rule := e.rt.Route(host, netip.Addr{}); a != route.Proxy || rule != "" {
		return netip.Addr{}, ""
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if e.far == nil { // in tests: the system's
		ips, err := e.dns.Lookup(ctx, host)
		if err != nil || len(ips) == 0 || fakeNet.Contains(ips[0]) {
			return netip.Addr{}, ""
		}
		a, rule := e.rt.Route("", ips[0])
		if a != route.Direct {
			return netip.Addr{}, ""
		}
		return ips[0], rule
	}
	ip := e.far.lookup(ctx, host)
	if !ip.IsValid() || fakeNet.Contains(ip) {
		return netip.Addr{}, ""
	}
	a, rule := e.rt.Route("", ip)
	if a != route.Direct {
		return netip.Addr{}, ""
	}
	// In China, then: its resolvers may ask, and answer with a nearer CDN.
	if ips, err := e.dns.Lookup(ctx, host); err == nil && len(ips) > 0 && !fakeNet.Contains(ips[0]) {
		ip = ips[0]
	}
	return ip, rule
}

// prepare checks cfg and fills in what it leaves to be worked out,
// reporting whether httpht runs over HTTP/3.
func prepare(cfg *profile.Config) (h3 bool, err error) {
	ht := &cfg.HTTPHT
	if cfg.UDP != "off" && cfg.UDP != "on" && cfg.UDP != "force" {
		return false, fmt.Errorf(`udp: %q: "off", "on" or "force"`, cfg.UDP)
	}
	if ht.Enable && ht.Host == "" {
		ht.Host = "http://" + cfg.Server
	}
	h3 = ht.Enable && cfg.UDP == "force"
	if h3 && !strings.HasPrefix(ht.Host, "https://") {
		return false, fmt.Errorf(`udp: "force" with httpht takes HTTP/3, which needs an https host, not %q`, ht.Host)
	}
	if ht.Enable && cfg.Server == "" {
		u, err := url.Parse(ht.Host)
		if err != nil {
			return false, err
		}
		port := u.Port()
		if port == "" {
			port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
		}
		cfg.Server = net.JoinHostPort(u.Hostname(), port)
	}
	return h3, nil
}

// httphtDial connects to the server over httpht, dial reaching its host.
func httphtDial(cfg *profile.Config, h3 bool, dial func(context.Context, string, string) (net.Conn, error)) func() (net.Conn, error) {
	if h3 {
		return httpht.NewH3Dialer(cfg.HTTPHT.Host, cfg.ServerKey, dial).Dial
	}
	return httpht.NewDialer(cfg.HTTPHT.Host, cfg.ServerKey, dial).Dial
}

// resetUpstream drops cached DNS answers, idle DoH sockets, and upstream
// TCP/QUIC sessions bound to a stale source address so the next flow
// reconnects immediately over the active physical network.
func (e *engine) resetUpstream() {
	if e.dns != nil {
		e.dns.Flush()
	}
	e.sessions.mu.Lock()
	var conns []*trackedConn
	if !e.sessions.done {
		conns = make([]*trackedConn, 0, len(e.sessions.conns))
		for tc := range e.sessions.conns {
			conns = append(conns, tc)
			delete(e.sessions.conns, tc)
		}
	}
	e.sessions.mu.Unlock()
	for _, tc := range conns {
		tc.Conn.Close()
	}
	if e.newQUIC != nil {
		e.quicPool.Store(e.newQUIC())
	}
	if e.ds != nil && e.ds.hc != nil {
		e.ds.hc.CloseIdleConnections()
	}
}

// stop undoes what the system sees: the TUN and its routes, and the
// listeners, so that a successor may take them. The rest ends with the
// process.
func (e *engine) stop() {
	e.cancel()
	if e.cl != nil {
		e.closeConn("*")
	}
	e.sessions.mu.Lock()
	e.sessions.done = true
	conns := make([]*trackedConn, 0, len(e.sessions.conns))
	for tc := range e.sessions.conns {
		conns = append(conns, tc)
	}
	e.sessions.conns = nil
	e.sessions.mu.Unlock()
	for _, tc := range conns {
		tc.Conn.Close()
	}
	e.stopTUN()
	if e.phys != nil {
		e.phys.close()
	}
	for _, ln := range []net.Listener{e.ln, e.apiLn} {
		if ln != nil {
			ln.Close()
		}
	}
}

// serve carries out the client's commands until it goes, returning the
// successor's token if it asks for one.
func (e *engine) serve(c *ctl.Conn) string {
	for {
		var cmd ctl.Command
		if err := c.Recv(&cmd); err != nil {
			return ""
		}
		switch {
		case cmd.Respawn != "":
			h := &ctl.Handover{}
			if e.fake != nil {
				h = e.fake.export()
				for _, s := range *e.ds.lan.Load() {
					h.LAN = append(h.LAN, s.String())
				}
			}
			c.Send(ctl.Event{Handover: h})
			return cmd.Respawn
		case cmd.Mode != "":
			if err := e.rt.SetMode(cmd.Mode); err != nil {
				logf(lWarn, "core › %v", err)
			}
		case cmd.Log != "":
			e.setLevel(cmd.Log)
		case cmd.Quiet != nil:
			e.setQuiet(*cmd.Quiet, c)
		case cmd.Conns:
			c.Send(ctl.Event{Conns: e.conns()})
		case cmd.Close != "":
			e.closeConn(cmd.Close)
		case cmd.Delay != "":
			go func(u string) { c.Send(ctl.Event{Delay: e.delay(u)}) }(cmd.Delay)
		case cmd.Test != nil:
			go func(t *ctl.Test) { c.Send(ctl.Event{Delay: e.test(t)}) }(cmd.Test)
		case cmd.Lists:
			c.Send(ctl.Event{Lists: e.lists()})
		case cmd.Refresh != "":
			go func(name string) {
				ctx, cancel := context.WithTimeout(e.ctx, time.Minute)
				defer cancel()
				if err := e.rt.Refresh(ctx, name); err != nil {
					logf(lWarn, "core › %s: %v", name, err)
				}
				c.Send(ctl.Event{Lists: e.lists()})
			}(cmd.Refresh)
		case cmd.Rebind:
			e.resetUpstream()
		}
	}
}

// totals are the bytes carried, by the proxy and the TUN.
func (e *engine) totals() (up, down uint64) {
	up, down = e.cl.Track.Totals()
	if e.flows != nil {
		u, d := e.flows.totals()
		up, down = up+u, down+d
	}
	return up, down
}

func (e *engine) setQuiet(q bool, c *ctl.Conn) {
	setLogQuiet(q, c)
	select {
	case <-e.quietCh:
	default:
	}
	e.quietCh <- q
}

// report sends the traffic every second while watched. While quiet it
// keeps each second's, the last few minutes of them, for the window's
// chart when it shows again, and sends only on the hour, to keep the
// hourly usage whole if bytes moved. Quiet and with no bytes moving, it
// looks every few seconds rather than every one, the seconds between held
// as empty, and the bytes a look finds, if any, as the last: a phone's
// screen off, or the app away, it wakes the less.
func (e *engine) report(c *ctl.Conn) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	var held [heldSeconds][2]uint64
	n, next := 0, 0 // held, and where the next goes
	quiet := false
	still := 0           // quiet looks in a row that found no bytes
	last := time.Now()   // the last look, or send
	every := time.Second // between looks
	hour := time.Now().Hour()
	hold := func(s [2]uint64) {
		held[next] = s
		next, n = (next+1)%heldSeconds, min(n+1, heldSeconds)
	}
	pace := func(d time.Duration) {
		if every != d {
			every = d
			tick.Reset(d)
		}
	}

	up, down := e.totals() // as last sent
	lu, ld := up, down     // as last held
	send := func() bool {
		u, d := e.totals()
		t := &ctl.Traffic{Up: u - up, Down: d - down, UpTotal: u, DownTotal: d}
		if n > 0 {
			t.Seconds = make([][2]uint64, 0, n)
			for i := range n {
				t.Seconds = append(t.Seconds, held[(next-n+i+heldSeconds)%heldSeconds])
			}
			if u != lu || d != ld { // the moment since the last second
				t.Seconds = append(t.Seconds, [2]uint64{u - lu, d - ld})
			}
			n = 0
		}
		if c.Send(ctl.Event{Traffic: t}) != nil {
			return false
		}
		up, down, lu, ld = u, d, u, d
		last = time.Now()
		return true
	}

	for {
		select {
		case <-e.ctx.Done():
			return
		case q := <-e.quietCh:
			if q == quiet {
				continue
			}
			quiet, still = q, 0
			if quiet {
				continue
			}
			// The whole seconds since the last look, slowed, moved nothing.
			for range min(int(time.Since(last)/time.Second), heldSeconds) {
				hold([2]uint64{})
			}
			pace(time.Second)
			if !send() {
				return
			}
		case now := <-tick.C:
			if !quiet {
				if !send() {
					return
				}
				continue
			}
			u, d := e.totals()
			k := max(1, int((now.Sub(last)+time.Second/2)/time.Second))
			for range min(k-1, heldSeconds) {
				hold([2]uint64{})
			}
			hold([2]uint64{u - lu, d - ld})
			if u != lu || d != ld {
				still = 0
				pace(time.Second)
			} else if still++; still >= stillLooks {
				pace(stillEvery)
			}
			lu, ld, last = u, d, now
			if h := now.Hour(); h != hour {
				hour = h
				if (u != up || d != down) && !send() {
					return
				}
			}
		}
	}
}

// heldSeconds is how many seconds of traffic the core keeps while quiet:
// those of the window's chart.
const heldSeconds = 300

// Quiet, after stillLooks seconds in a row without a byte, the core looks
// every stillEvery.
const (
	stillLooks = 3
	stillEvery = 5 * time.Second
)

// conns lists the open connections, oldest first.
func (e *engine) conns() []ctl.Connection {
	l := []ctl.Connection{}
	for _, t := range e.cl.Track.Conns() {
		r, rule := t.Action.String(), t.Rule
		if v, ok := e.direct.Load(t.Host); ok && t.Action == route.Proxy && rule == "" {
			r, rule = "direct", v.(string)
		}
		l = append(l, ctl.Connection{ID: t.ID, Network: t.Network, Inbound: t.Type, Source: addrString(t.Source),
			Host: t.Host, IP: ipString(t.IP), Port: t.Port, Route: r, Rule: rule,
			Start: t.Start, Up: t.Up(), Down: t.Down()})
	}
	if e.flows != nil {
		for _, f := range e.flows.list() {
			l = append(l, ctl.Connection{ID: f.ID, Network: f.Network, Inbound: "TUN", Source: addrString(f.Source),
				Host: f.Host, IP: ipString(f.IP), Port: f.Port, Route: f.Action.String(), Rule: f.Rule,
				Start: f.Start, Up: uint64(f.up.Load()), Down: uint64(f.down.Load())})
		}
	}
	slices.SortFunc(l, func(a, b ctl.Connection) int { return a.Start.Compare(b.Start) })
	return l
}

// closeConn closes the connection of that ID, or all for "*".
func (e *engine) closeConn(id string) {
	if id == "*" {
		e.cl.Track.Close("")
	} else if e.cl.Track.Close(id) {
		return
	}
	if e.flows != nil {
		e.flows.closeID(id)
	}
}

func (e *engine) lists() []ctl.List {
	l := []ctl.List{}
	for _, r := range e.rt.Lists() {
		l = append(l, ctl.List{Name: r.Name, URL: r.URL, Route: r.Action.String(), Size: r.Size,
			Updated: r.Updated, Heeded: r.Heeded})
	}
	return l
}

// delay times a HEAD of u through the server, a new connection each time.
func (e *engine) delay(u string) *ctl.Delay { return head(e.ctx, e.open, u) }

const testTimeout = 10 * time.Second

// head times a HEAD of u over open.
func head(ctx context.Context, open func(string) (net.Conn, error), u string) *ctl.Delay {
	ctx, cancel := context.WithTimeout(ctx, testTimeout)
	defer cancel()
	tr := &http.Transport{DialContext: func(_ context.Context, _, a string) (net.Conn, error) { return open(a) }, DisableKeepAlives: true, ForceAttemptHTTP2: true}
	defer tr.CloseIdleConnections()
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, u, nil)
	if err == nil {
		var resp *http.Response
		if resp, err = (&http.Client{Transport: tr}).Do(req); err == nil {
			resp.Body.Close()
			if resp.StatusCode >= 500 {
				err = errors.New(resp.Status)
			}
		}
	}
	if err != nil {
		if ctx.Err() != nil {
			err = errors.New("timeout")
		}
		return &ctl.Delay{Error: err.Error()}
	}
	return &ctl.Delay{MS: int(max(time.Since(start).Milliseconds(), 1))}
}

// setLevel sets the level we send at, and that tsudoku's log is
// forwarded at. tsudoku writes only its errors to standard error, which
// is the core's last words. Its log is internal to it, so it is reached
// through its API.
func (e *engine) setLevel(level string) {
	if level == "" {
		level = "info"
	}
	l := int32(slices.Index(levelNames[:], levelName(level)))
	if l < 0 {
		logf(lWarn, "core › log: %q: error, warn, info or debug", level)
		return
	}
	e.logMu.Lock()
	defer e.logMu.Unlock()
	logWant.Store(l)
	if e.logStop == nil {
		r := httptest.NewRequest(http.MethodPatch, "/configs", strings.NewReader(`{"log-level":"error"}`))
		e.h.ServeHTTP(httptest.NewRecorder(), r)
	} else {
		e.logStop()
	}
	ctx, stop := context.WithCancel(e.ctx)
	e.logStop = stop
	go e.forwardLogs(ctx, levelNames[l])
}

// forwardLogs sends tsudoku's log lines of level and above as its API
// streams them, until ctx is done.
func (e *engine) forwardLogs(ctx context.Context, level string) {
	r := httptest.NewRequest(http.MethodGet, "/logs?level="+level+"&format=structured", nil).WithContext(ctx)
	e.h.ServeHTTP(&lineWriter{header: http.Header{}, line: func(b []byte) {
		var l struct{ Level, Message string }
		if json.Unmarshal(b, &l) != nil {
			return
		}
		for i, n := range levelNames {
			if n == l.Level {
				logf(int32(i), "%s", l.Message)
				return
			}
		}
	}}, r)
}

// lineWriter takes a stream of JSON lines, one per Write.
type lineWriter struct {
	header http.Header
	line   func([]byte)
}

func (w *lineWriter) Header() http.Header         { return w.header }
func (w *lineWriter) WriteHeader(int)             {}
func (w *lineWriter) Flush()                      {}
func (w *lineWriter) Write(b []byte) (int, error) { w.line(b); return len(b), nil }

// spawn starts the successor, handing it the token in a file as the
// client does.
func spawn(control, tokenFile, token string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(tokenFile), ".ctl-*")
	if err != nil {
		return err
	}
	_, err = f.WriteString(token)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = detach(self, "-control", control, "-token-file", f.Name())
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}

func addrString(ap netip.AddrPort) string {
	if !ap.IsValid() {
		return ""
	}
	return ap.String()
}

func ipString(ip netip.Addr) string {
	if !ip.IsValid() {
		return ""
	}
	return ip.String()
}
