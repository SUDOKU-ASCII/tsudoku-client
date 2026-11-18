package core

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"runtime"
	"slices"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/buf"
	"github.com/sagernet/sing/common/bufio"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"go4.org/netipx"

	"github.com/SUDOKU-ASCII/tsudoku/mux"
	"github.com/SUDOKU-ASCII/tsudoku/proxy"
	"github.com/SUDOKU-ASCII/tsudoku/route"
)

// startTUN captures the system's traffic, all but that to the server,
// whose address is excluded from the routes.
func (e *engine) startTUN(server netip.Addr, lan []netip.Addr) error {
	opts := tun.Options{
		Name:         tun.CalculateInterfaceName(""),
		Inet4Address: []netip.Prefix{tunNet4},
		Inet6Address: []netip.Prefix{tunNet6},
		MTU:          65535,
		AutoRoute:    true,
		StrictRoute:  runtime.GOOS != "darwin", // on macOS, the client points DNS at us
		Logger:       singLog{},
		// The utun's pending packets are bounded by its socket's buffer.
		EXP_MultiPendingPackets: runtime.GOOS == "darwin",
	}
	// The local network's addresses, link-local, private and multicast, are
	// left to it: the Mac's Continuity, as iPhone Mirroring, and devices on
	// the network, are reached by them, and none leaves it.
	for _, p := range local.Prefixes() {
		if p.Addr().Is4() {
			opts.Inet4RouteExcludeAddress = append(opts.Inet4RouteExcludeAddress, p)
		} else {
			opts.Inet6RouteExcludeAddress = append(opts.Inet6RouteExcludeAddress, p)
		}
	}
	// The server, and the DoH servers given by address, are reached past
	// the TUN: tsudoku's resolver dials as the system routes, and through
	// the TUN, before the lists of China's networks load, would ask through
	// the server and be answered with CDNs abroad, cached for an hour.
	for _, ip := range append(dohAddrs(e.cfg.DNS), server) {
		if ip.Is4() {
			opts.Inet4RouteExcludeAddress = append(opts.Inet4RouteExcludeAddress, netip.PrefixFrom(ip, 32))
		} else if ip.IsValid() {
			opts.Inet6RouteExcludeAddress = append(opts.Inet6RouteExcludeAddress, netip.PrefixFrom(ip, 128))
		}
	}
	if err := e.phys.prepareTUN(&opts, e.st); err != nil {
		return err
	}
	e.ds = newDNSServer(e.fake, e.phys, e.cfg.DNS, lan)
	e.ds.far = e.far
	var err error
	if e.tunIf, err = tun.New(opts); err != nil {
		return err
	}
	stack := e.st.Stack
	if runtime.GOOS == "android" {
		stack = "gvisor"
	}
	e.stack, err = tun.NewStack(stack, tun.StackOptions{
		Context:                e.ctx,
		Tun:                    e.tunIf,
		TunOptions:             opts,
		UDPTimeout:             5 * time.Minute,
		ICMPTimeout:            10 * time.Second,
		UDPMapping:             tun.NATMappingAddressAndPortDependent, // a flow per target, routed as one
		Handler:                e,
		Logger:                 singLog{},
		ForwarderBindInterface: runtime.GOOS == "darwin",
		InterfaceFinder:        e.phys.finder,
	})
	if err == nil {
		err = e.stack.Start()
	}
	if err == nil {
		err = e.tunIf.Start()
	}
	if err != nil {
		e.stopTUN()
		return err
	}
	e.tunName = opts.Name
	// A new network has new local servers, and maybe other answers; when the
	// physical interface itself changes, drop stale upstream sessions too.
	e.phys.onChange(func(switched bool) {
		e.dns.Flush()
		if l := localServers(e.phys.ifName()); len(l) > 0 {
			e.ds.lan.Store(&l)
		}
		if switched {
			logf(lInfo, "tun › network changed, resetting upstream sessions")
			e.resetUpstream()
		}
	})
	return nil
}

// local are the addresses that do not leave the local network, but the
// TUN's own, which the system asks for DNS. IPv6's private addresses
// hold the TUN's, and stay.
var local = func() *netipx.IPSet {
	var b netipx.IPSetBuilder
	for _, p := range []string{
		"10.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12", "192.168.0.0/16",
		"224.0.0.0/4", "255.255.255.255/32",
		"fe80::/10", "ff00::/8",
	} {
		b.AddPrefix(netip.MustParsePrefix(p))
	}
	b.RemovePrefix(tunNet4.Masked())
	s, _ := b.IPSet()
	return s
}()

func (e *engine) stopTUN() {
	if e.stack != nil {
		e.stack.Close()
	}
	if e.tunIf != nil {
		e.tunIf.Close()
	}
}

func tunOwn(ip netip.Addr) bool {
	ip = ip.Unmap()
	return tunNet4.Contains(ip) || tunNet6.Contains(ip)
}

// JudgeFlow sends DNS to us, refuses non-DNS traffic to the TUN's own
// addresses (such as Android's DoT probe to 172.19.0.2:853) and fake
// addresses that name nothing, as after a restart, and takes the rest.
func (e *engine) JudgeFlow(network uint8, _, dst netip.AddrPort, _ []byte) tun.FlowVerdict {
	if dst.Port() == 53 {
		if network == 17 {
			return tun.FlowVerdict{Action: tun.ActionHijackDNS}
		}
		return tun.FlowVerdict{Action: tun.ActionAccept}
	}
	if tunOwn(dst.Addr()) {
		return tun.FlowVerdict{Action: tun.ActionReject}
	}
	if name, fake := e.fake.name(dst.Addr()); fake && name == "" {
		return tun.FlowVerdict{Action: tun.ActionReject}
	}
	return tun.FlowVerdict{Action: tun.ActionAccept}
}

// NewDNSPacket answers a query at once if it can, the stack waiting on it;
// else it forwards it, as many at once as there are slots.
func (e *engine) NewDNSPacket(m []byte, _, dst M.Socksaddr, w N.PacketWriter) {
	resp, q, local := e.ds.answer(m)
	switch {
	case resp != nil:
		w.WritePacket(packet(w, resp), dst)
	case q != nil && e.ds.acquire():
		m = append([]byte(nil), m...) // the stack's buffer is not ours past the call
		go func() {
			defer e.ds.release()
			if resp := e.ds.forward(m, q, local, false); resp != nil {
				w.WritePacket(packet(w, resp), dst)
			}
		}()
	}
}

// packet is p as w writes it, with the room w puts its headers in.
func packet(w N.PacketWriter, p []byte) *buf.Buffer {
	front := N.CalculateFrontHeadroom(w)
	b := buf.NewSize(front + len(p) + N.CalculateRearHeadroom(w))
	b.Resize(front, 0)
	b.Write(p)
	return b
}

// ended tells the stack a flow ended, if it asked: its TCP never does.
func ended(onClose N.CloseHandlerFunc, err error) {
	if onClose != nil {
		onClose(err)
	}
}

// flowOf describes the flow to dst, routed.
func (e *engine) flowOf(ctx context.Context, network string, src, dst M.Socksaddr) (*flow, error) {
	f := &flow{Network: network, Source: src.AddrPort(), Port: dst.Port}
	ip := dst.Addr.Unmap()
	if dst.Port != 53 && tunOwn(ip) {
		return nil, errReject
	}
	if name, fake := e.fake.name(ip); fake {
		if name == "" {
			return nil, errStale
		}
		f.Host = name
	} else {
		f.IP = ip
	}
	f.Action, f.Rule = e.rt.Route(f.Host, f.IP)
	if f.Host != "" && f.Rule == "" {
		if ip, rule := e.byAddress(ctx, f.Host); rule != "" {
			f.Action, f.Rule, f.IP = route.Direct, rule, ip
		}
	}
	return f, nil
}

// adopt routes f by the host it was sniffed to name, if a rule matches
// that. Its address goes: the application's own DNS may have answered from
// abroad, through the server, with a CDN abroad, and what goes direct is
// dialed by our answer.
func (e *engine) adopt(f *flow, host string) {
	if a, rule := e.rt.Route(host, netip.Addr{}); rule != "" {
		f.Host, f.Action, f.Rule, f.IP = host, a, rule, netip.Addr{}
	} else if e.stranded(f) {
		f.Host, f.IP = host, netip.Addr{} // dialed by name, over IPv4
	}
}

// stranded tells whether f goes direct to an IPv6 address on a network
// without IPv6, as when an application asks its own DNS, which answers
// for IPv6 since the TUN has it: such a flow goes by the name it was
// sniffed to name, else is refused at once, for the application to try
// IPv4, not left to time out.
func (e *engine) stranded(f *flow) bool {
	return f.Action == route.Direct && f.IP.Is6() && !e.phys.has6()
}

var (
	errStale  = errors.New("a fake address that names nothing")
	errReject = errors.New("rejected")
	errLoop   = errors.New("a fake address, direct")
	errNo6    = errors.New("no IPv6 on this network")
)

func (f *flow) target() string {
	if f.Host != "" {
		return net.JoinHostPort(f.Host, strconv.Itoa(int(f.Port)))
	}
	return netip.AddrPortFrom(f.IP, f.Port).String()
}

func (e *engine) NewConnectionEx(ctx context.Context, conn net.Conn, src, dst M.Socksaddr, onClose N.CloseHandlerFunc) {
	if dst.Port == 53 { // DNS over TCP
		e.ds.serveTCP(conn)
		ended(onClose, nil)
		return
	}
	f, err := e.flowOf(ctx, "tcp", src, dst)
	if err == nil && f.Host == "" && (f.Rule == "" && e.rt.Mode() == "pac" || e.stranded(f)) && sniffed[f.Port] {
		// By an address no rule matched, which the application found by
		// its own DNS or by heart: the host it names in TLS or HTTP
		// routes it, if a rule matches that.
		var host string
		if conn, host = sniff(conn); host != "" {
			e.adopt(f, host)
		}
	}
	var up net.Conn
	if err == nil {
		up, err = e.dial(ctx, "tcp", f)
	}
	if err != nil {
		logf(lDebug, "tun › tcp %s → %s: %v", src, dst, err)
		conn.Close()
		ended(onClose, err)
		return
	}
	logf(lDebug, "tun › tcp %s → %s · %s", src, f.target(), f.Action)
	e.flows.add(f, func() { conn.Close(); up.Close() })
	err = bufio.CopyConn(ctx, conn, bufio.NewInt64CounterConn(up, []*atomic.Int64{&f.down}, []*atomic.Int64{&f.up}))
	f.done()
	ended(onClose, err)
}

// dial reaches f's target as routed: through the server, or directly over
// the physical network.
func (e *engine) dial(ctx context.Context, network string, f *flow) (net.Conn, error) {
	switch f.Action {
	case route.Reject:
		return nil, errReject
	case route.Proxy:
		return e.open(f.target())
	}
	ip := f.IP // the address the application chose or byAddress found
	if !ip.IsValid() {
		ips, err := e.dns.Lookup(ctx, f.Host)
		if err != nil {
			return nil, err
		}
		if !e.phys.has6() {
			ips = slices.DeleteFunc(ips, netip.Addr.Is6)
		}
		if len(ips) == 0 {
			return nil, errors.New("no address for " + f.Host)
		}
		ip = ips[0]
		f.IP = ip // to show: the flow is not yet listed
	}
	if fakeNet.Contains(ip) { // DoH failed, and the system asked us
		return nil, errLoop
	}
	if ip.Is6() && !e.phys.has6() {
		return nil, errNo6
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return e.phys.dialer.DialContext(ctx, network, netip.AddrPortFrom(ip, f.Port).String())
}

func (e *engine) NewPacketConnectionEx(ctx context.Context, conn N.PacketConn, src, dst M.Socksaddr, onClose N.CloseHandlerFunc) {
	f, err := e.flowOf(ctx, "udp", src, dst)
	var held [][]byte // read to sniff, and sent first
	if err == nil && f.Host == "" && (f.Rule == "" && e.rt.Mode() == "pac" || e.stranded(f)) && f.Port == 443 {
		// QUIC by an address no rule matched: as by TCP, the name in its
		// ClientHello routes it, if a rule matches that.
		var host string
		if held, host = sniffQUIC(conn); host != "" {
			e.adopt(f, host)
		}
	}
	var d proxy.Datagrams
	var head []byte // the target as the server takes it, before each datagram
	if err == nil {
		switch f.Action {
		case route.Reject:
			err = errReject
		case route.Proxy:
			if d, err = e.cl.OpenUDP(); err == nil {
				head = socksAddr(f)
			}
		default:
			var c net.Conn
			if c, err = e.dial(ctx, "udp", f); err == nil {
				d = &rawUDP{Conn: c, b: make([]byte, 64<<10)}
			}
		}
	}
	if err != nil {
		logf(lDebug, "tun › udp %s → %s: %v", src, dst, err)
		conn.Close()
		ended(onClose, err)
		return
	}
	logf(lDebug, "tun › udp %s → %s · %s", src, f.target(), f.Action)
	e.flows.add(f, func() { conn.Close(); d.Close() })
	for _, p := range held {
		f.up.Add(int64(len(p)))
		d.WriteDatagram(append(slices.Clip(head), p...))
	}
	go func() { // down, until either side closes
		defer conn.Close()
		for {
			p, err := d.ReadDatagram()
			if err != nil {
				return
			}
			if head != nil { // the source, which is the target
				n := addrSize(p)
				if n == 0 || n > len(p) {
					continue
				}
				p = p[n:]
			}
			f.down.Add(int64(len(p)))
			if conn.WritePacket(packet(conn, p), dst) != nil {
				return
			}
		}
	}()
	b := buf.NewPacket()
	for { // up, until the flow is idle or closed
		b.Reset()
		b.Resize(len(head), 0)
		if _, err = conn.ReadPacket(b); err != nil {
			break
		}
		if head != nil && len(head)+b.Len() > mux.MaxDatagram {
			continue // more than a session carries
		}
		f.up.Add(int64(b.Len()))
		copy(b.ExtendHeader(len(head)), head)
		if err = d.WriteDatagram(b.Bytes()); err != nil {
			break
		}
	}
	b.Release()
	d.Close()
	f.done()
	ended(onClose, err)
}

// rawUDP is a connected UDP socket as datagrams.
type rawUDP struct {
	net.Conn
	b []byte
}

func (u *rawUDP) ReadDatagram() ([]byte, error) {
	n, err := u.Read(u.b)
	return u.b[:n], err
}

func (u *rawUDP) WriteDatagram(p []byte) error {
	_, err := u.Write(p)
	return err
}

// socksAddr is f's target as a SOCKS5 address, the form tsudoku's
// datagrams begin with.
func socksAddr(f *flow) []byte {
	var b []byte
	switch {
	case f.Host != "":
		b = append([]byte{3, byte(len(f.Host))}, f.Host...)
	case f.IP.Is4():
		b = append([]byte{1}, f.IP.AsSlice()...)
	default:
		b = append([]byte{4}, f.IP.AsSlice()...)
	}
	return binary.BigEndian.AppendUint16(b, f.Port)
}

// addrSize is the size of the SOCKS5 address p begins with, or 0.
func addrSize(p []byte) int {
	if len(p) < 2 {
		return 0
	}
	switch p[0] {
	case 1:
		return 1 + 4 + 2
	case 4:
		return 1 + 16 + 2
	case 3:
		return 2 + int(p[1]) + 2
	}
	return 0
}
