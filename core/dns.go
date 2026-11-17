package core

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

// dnsServer answers the queries the TUN catches. A name gets a fake
// address, so that the connection that follows is routed by name and the
// name is resolved where it goes: by the server, or by DoH if direct. No
// query leaves in the clear but for local names, which only the local
// network's servers know.
type dnsServer struct {
	fake *fakeIPs
	phys *physical
	lan  atomic.Pointer[[]netip.Addr] // the local network's servers

	far   *farDNS         // for the types not faked, but the local network's
	doh   []string        // DoH servers, for those without far
	hosts map[string]bool // their names, which are resolved locally
	hc    *http.Client
	best  atomic.Int32

	slots chan struct{} // bounds the queries forwarded at once
}

const (
	fakeTTL     = 1 // second: a name keeps no stale fake address for long
	dnsTimeout  = 4 * time.Second
	maxForwards = 256
)

func newDNSServer(fake *fakeIPs, phys *physical, servers []string, lan []netip.Addr) *dnsServer {
	if len(servers) == 0 {
		servers = domestic
	}
	d := &dnsServer{fake: fake, phys: phys, doh: servers, hosts: make(map[string]bool),
		slots: make(chan struct{}, maxForwards)}
	for _, s := range servers {
		if u, err := url.Parse(s); err == nil {
			if _, err := netip.ParseAddr(u.Hostname()); err != nil {
				d.hosts[strings.ToLower(u.Hostname())] = true
			}
		}
	}
	d.lan.Store(&lan)
	// The servers are reached directly over the physical network, and
	// their names resolved by the local one: through the TUN, they would
	// wait on themselves.
	d.hc = &http.Client{Timeout: dnsTimeout, Transport: &http.Transport{
		ForceAttemptHTTP2: true, MaxIdleConnsPerHost: 1, IdleConnTimeout: 2 * time.Minute,
		TLSHandshakeTimeout: dnsTimeout,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			ip, err := netip.ParseAddr(host)
			if err != nil {
				if ip, err = d.lookupLocal(ctx, host); err != nil {
					return nil, err
				}
			}
			return phys.dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		},
	}}
	return d
}

// A query, as far as it is read.
type query struct {
	h    dnsmessage.Header
	q    dnsmessage.Question
	name string // in lower case, without the final dot
	size int    // of the largest UDP answer the asker takes
}

// answer answers m at once if it can. If not, it returns nil and whether
// to ask the local network rather than DoH; a nil query is no query, to
// be dropped.
func (d *dnsServer) answer(m []byte) (resp []byte, q *query, local bool) {
	q = &query{size: 512}
	var p dnsmessage.Parser
	var err error
	if q.h, err = p.Start(m); err != nil || q.h.Response {
		return nil, nil, false
	}
	if q.h.OpCode != 0 {
		return d.reply(q, dnsmessage.RCodeNotImplemented, nil), q, false
	}
	if q.q, err = p.Question(); err != nil {
		return d.reply(q, dnsmessage.RCodeFormatError, nil), q, false
	}
	if p.SkipAllQuestions() == nil && p.SkipAllAnswers() == nil && p.SkipAllAuthorities() == nil {
		for {
			h, err := p.AdditionalHeader()
			if err != nil {
				break
			}
			if h.Type == dnsmessage.TypeOPT {
				q.size = max(int(h.Class), 512)
				break
			}
			p.SkipAdditional()
		}
	}
	q.name = strings.ToLower(strings.TrimSuffix(q.q.Name.String(), "."))
	if localName(q.name) {
		return nil, q, true
	}
	switch q.q.Type {
	case dnsmessage.TypeA:
		ip := d.fake.addr(q.name).As4()
		return d.reply(q, dnsmessage.RCodeSuccess, func(b *dnsmessage.Builder) error {
			return b.AResource(d.rh(q), dnsmessage.AResource{A: ip})
		}), q, false
	case dnsmessage.TypeAAAA, dnsmessage.TypeHTTPS, dnsmessage.TypeSVCB:
		// None: so IPv4 is asked for, and faked. HTTPS records would give
		// real addresses as hints.
		return d.reply(q, dnsmessage.RCodeSuccess, nil), q, false
	case dnsmessage.TypePTR:
		ip, ok := reverseAddr(q.name)
		if !ok {
			break
		}
		if name, fake := d.fake.name(ip); fake {
			if name == "" {
				return d.reply(q, dnsmessage.RCodeNameError, nil), q, false
			}
			n, err := dnsmessage.NewName(name + ".")
			if err != nil {
				return d.reply(q, dnsmessage.RCodeNameError, nil), q, false
			}
			return d.reply(q, dnsmessage.RCodeSuccess, func(b *dnsmessage.Builder) error {
				return b.PTRResource(d.rh(q), dnsmessage.PTRResource{PTR: n})
			}), q, false
		}
		if ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || shared.Contains(ip) {
			return nil, q, true
		}
	}
	return nil, q, false
}

var shared = netip.MustParsePrefix("100.64.0.0/10")

func (d *dnsServer) rh(q *query) dnsmessage.ResourceHeader {
	return dnsmessage.ResourceHeader{Name: q.q.Name, Type: q.q.Type, Class: q.q.Class, TTL: fakeTTL}
}

// reply builds the answer to q of rcode, with the records add adds.
func (d *dnsServer) reply(q *query, rcode dnsmessage.RCode, add func(*dnsmessage.Builder) error) []byte {
	b := dnsmessage.NewBuilder(make([]byte, 0, 128), dnsmessage.Header{ID: q.h.ID, Response: true,
		OpCode: q.h.OpCode, RecursionDesired: q.h.RecursionDesired, RecursionAvailable: true, RCode: rcode})
	if q.q.Name.Length > 0 {
		b.StartQuestions()
		b.Question(q.q)
		if add != nil {
			b.StartAnswers()
			if add(&b) != nil {
				return nil
			}
		}
	}
	m, _ := b.Finish()
	return m
}

// forward answers q from elsewhere, or with a failure: the asker should
// not wait out its own timeout for nothing.
func (d *dnsServer) forward(m []byte, q *query, local, tcp bool) []byte {
	ctx, cancel := context.WithTimeout(context.Background(), 2*dnsTimeout)
	defer cancel()
	var resp []byte
	var err error
	if local {
		resp, err = d.askLocal(ctx, m, tcp)
	} else {
		resp, err = d.askDoH(ctx, m)
	}
	if err != nil {
		logf(lDebug, "dns › %s %s: %v", q.name, q.q.Type, err)
		return d.reply(q, dnsmessage.RCodeServerFailure, nil)
	}
	if !tcp && len(resp) > q.size { // too large for the asker: it asks again over TCP
		r := d.reply(q, dnsmessage.RCodeSuccess, nil)
		r[2] |= 0x02 // TC
		return r
	}
	return resp
}

// askDoH asks the DoH servers, from the one that answered last, one after
// another.
func (d *dnsServer) askDoH(ctx context.Context, m []byte) ([]byte, error) {
	id := binary.BigEndian.Uint16(m)
	m = bytes.Clone(m)
	m[0], m[1] = 0, 0 // as RFC 8484 asks, for caches
	if d.far != nil { // no name leaves by a resolver in China
		resp, err := d.far.ask(ctx, m)
		if err == nil {
			binary.BigEndian.PutUint16(resp, id)
		}
		return resp, err
	}
	var err error
	for i := range d.doh {
		s := (int(d.best.Load()) + i) % len(d.doh)
		var resp []byte
		if resp, err = d.post(ctx, d.doh[s], m); err == nil {
			d.best.Store(int32(s))
			binary.BigEndian.PutUint16(resp, id)
			return resp, nil
		}
		if ctx.Err() != nil {
			break
		}
	}
	return nil, err
}

func (d *dnsServer) post(ctx context.Context, server string, m []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, dnsTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server, bytes.NewReader(m))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/dns-message")
	req.Header.Set("Accept", "application/dns-message")
	resp, err := d.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("doh: " + resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err == nil && len(b) < 12 {
		err = errors.New("doh: a short answer")
	}
	return b, err
}

var errNoLocal = errors.New("dns: no local server")

// askLocal asks the local network's servers, one after another, over the
// physical network.
func (d *dnsServer) askLocal(ctx context.Context, m []byte, tcp bool) ([]byte, error) {
	servers := *d.lan.Load()
	err := errNoLocal
	for _, s := range servers {
		var resp []byte
		if resp, err = d.exchange(ctx, netip.AddrPortFrom(s, 53), m, tcp); err == nil {
			return resp, nil
		}
		if ctx.Err() != nil {
			break
		}
	}
	return nil, err
}

func (d *dnsServer) exchange(ctx context.Context, server netip.AddrPort, m []byte, tcp bool) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, dnsTimeout/2)
	defer cancel()
	network := "udp"
	if tcp {
		network = "tcp"
	}
	c, err := d.phys.dialer.DialContext(ctx, network, server.String())
	if err != nil {
		return nil, err
	}
	defer c.Close()
	deadline, _ := ctx.Deadline()
	c.SetDeadline(deadline)
	if tcp {
		return exchangeTCP(c, m)
	}
	if _, err := c.Write(m); err != nil {
		return nil, err
	}
	b := make([]byte, 64<<10)
	for {
		n, err := c.Read(b)
		if err != nil {
			return nil, err
		}
		if n >= 12 && b[0] == m[0] && b[1] == m[1] && b[2]&0x80 != 0 {
			return b[:n:n], nil
		}
	}
}

func exchangeTCP(c net.Conn, m []byte) ([]byte, error) {
	if _, err := c.Write(binary.BigEndian.AppendUint16(nil, uint16(len(m)))); err != nil {
		return nil, err
	}
	if _, err := c.Write(m); err != nil {
		return nil, err
	}
	return readTCP(c)
}

func readTCP(r io.Reader) ([]byte, error) {
	var n [2]byte
	if _, err := io.ReadFull(r, n[:]); err != nil {
		return nil, err
	}
	b := make([]byte, binary.BigEndian.Uint16(n[:]))
	_, err := io.ReadFull(r, b)
	return b, err
}

// lookupLocal resolves host to an IPv4 address through the local
// network's servers.
func (d *dnsServer) lookupLocal(ctx context.Context, host string) (netip.Addr, error) {
	name, err := dnsmessage.NewName(strings.TrimSuffix(host, ".") + ".")
	if err != nil {
		return netip.Addr{}, err
	}
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{ID: uint16(time.Now().UnixNano()), RecursionDesired: true})
	b.StartQuestions()
	b.Question(dnsmessage.Question{Name: name, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET})
	m, err := b.Finish()
	if err != nil {
		return netip.Addr{}, err
	}
	resp, err := d.askLocal(ctx, m, false)
	if err != nil {
		return netip.Addr{}, err
	}
	var p dnsmessage.Parser
	if _, err := p.Start(resp); err != nil {
		return netip.Addr{}, err
	}
	p.SkipAllQuestions()
	for {
		h, err := p.AnswerHeader()
		if err != nil {
			return netip.Addr{}, errors.New("dns: no address for " + host)
		}
		if h.Type != dnsmessage.TypeA {
			p.SkipAnswer()
			continue
		}
		a, err := p.AResource()
		if err != nil {
			return netip.Addr{}, err
		}
		return netip.AddrFrom4(a.A), nil
	}
}

// serveTCP answers queries over a TCP connection, which a client tries
// when a UDP answer was too large, until it is idle.
func (d *dnsServer) serveTCP(c net.Conn) {
	defer c.Close()
	for {
		c.SetReadDeadline(time.Now().Add(30 * time.Second))
		m, err := readTCP(c)
		if err != nil {
			return
		}
		resp, q, local := d.answer(m)
		if q == nil {
			return
		}
		if resp == nil {
			resp = d.forward(m, q, local, true)
		}
		if resp == nil {
			return
		}
		if _, err := c.Write(append(binary.BigEndian.AppendUint16(make([]byte, 0, 2+len(resp)), uint16(len(resp))), resp...)); err != nil {
			return
		}
	}
}

// acquire takes a slot for a forward, or reports there is none: a flood of
// queries is dropped, to be asked again, rather than held.
func (d *dnsServer) acquire() bool {
	select {
	case d.slots <- struct{}{}:
		return true
	default:
		return false
	}
}

func (d *dnsServer) release() { <-d.slots }

// localName reports whether a name is one only the local network knows,
// as tsudoku's router has it.
func localName(host string) bool {
	i := strings.LastIndexByte(host, '.')
	switch host[i+1:] {
	case "local", "localhost", "internal", "lan":
		return true
	case "arpa":
		return strings.HasSuffix(host, ".home.arpa")
	}
	return i < 0
}

// reverseAddr returns the address a whole reverse name (…in-addr.arpa or
// …ip6.arpa) is for.
func reverseAddr(name string) (netip.Addr, bool) {
	if s, ok := strings.CutSuffix(name, ".in-addr.arpa"); ok {
		l := strings.Split(s, ".")
		if len(l) != 4 {
			return netip.Addr{}, false
		}
		var b [4]byte
		for i, v := range l {
			n, err := strconv.ParseUint(v, 10, 8)
			if err != nil {
				return netip.Addr{}, false
			}
			b[3-i] = byte(n)
		}
		return netip.AddrFrom4(b), true
	}
	if s, ok := strings.CutSuffix(name, ".ip6.arpa"); ok && len(s) == 63 {
		var b [16]byte
		for i := range 32 {
			c, dot := s[2*i], byte('.')
			if i < 31 {
				dot = s[2*i+1]
			}
			n := strings.IndexByte("0123456789abcdef", c)
			if n < 0 || dot != '.' {
				return netip.Addr{}, false
			}
			b[15-i/2] |= byte(n) << (4 * (i % 2))
		}
		return netip.AddrFrom16(b).Unmap(), true
	}
	return netip.Addr{}, false
}
