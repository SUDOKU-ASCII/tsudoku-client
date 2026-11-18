package core

import (
	"context"
	"io"
	"net"
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/buf"
	"github.com/sagernet/sing/common/bufio"
	M "github.com/sagernet/sing/common/metadata"

	"github.com/SUDOKU-ASCII/tsudoku/proxy"
	"github.com/SUDOKU-ASCII/tsudoku/route"
)

func TestResetUpstreamOnNetworkSwitch(t *testing.T) {
	e := &engine{}
	e.sessions.conns = make(map[*trackedConn]struct{})
	c1, c2 := net.Pipe()
	defer c2.Close()
	tc := &trackedConn{Conn: c1, e: e}
	e.sessions.conns[tc] = struct{}{}

	firstPool := &proxy.Client{}
	e.quicPool.Store(firstPool)
	e.newQUIC = func() *proxy.Client { return &proxy.Client{} }

	e.resetUpstream()

	// Existing session socket must close immediately so mux rotates without waiting on TCP timeout.
	b := make([]byte, 1)
	if _, err := c2.Read(b); err == nil {
		t.Fatal("expected tracked connection to be closed on resetUpstream")
	}
	if e.quicPool.Load() == firstPool {
		t.Fatal("expected quicPool to rotate on resetUpstream")
	}
	if e.sessions.done {
		t.Fatal("resetUpstream must leave sessions open for new dials")
	}
}

func TestJudgeFlowAndGVisor(t *testing.T) {
	if !tun.WithGVisor {
		t.Fatal("core must be built with -tags=with_gvisor")
	}
	rt, err := route.New("pac", nil)
	if err != nil {
		t.Fatal(err)
	}
	e := &engine{ctx: context.Background(), rt: rt, phys: &physical{}, fake: newFakeIPs(nil), flows: newFlows()}
	src := netip.MustParseAddrPort("172.19.0.1:50000")

	// UDP/53 hijacks DNS; TCP/53 accepts into serveTCP.
	if got := e.JudgeFlow(17, src, netip.AddrPortFrom(tunDNS, 53), nil).Action; got != tun.ActionHijackDNS {
		t.Fatalf("UDP 53 action = %v, want ActionHijackDNS", got)
	}
	if got := e.JudgeFlow(6, src, netip.AddrPortFrom(tunDNS, 53), nil).Action; got != tun.ActionAccept {
		t.Fatalf("TCP 53 action = %v, want ActionAccept", got)
	}

	// Android Private DNS probes to 172.19.0.2:853 (or IPv6 TUN address) must
	// reject immediately instead of timing out over the physical network.
	for _, dst := range []string{"172.19.0.2:853", "172.19.0.1:80", "[fdfe:dcba:9876::2]:853"} {
		ap := netip.MustParseAddrPort(dst)
		if got := e.JudgeFlow(6, src, ap, nil).Action; got != tun.ActionReject {
			t.Fatalf("JudgeFlow(%s) = %v, want ActionReject", dst, got)
		}
		if _, err := e.flowOf(e.ctx, "tcp", M.SocksaddrFromNetIP(src), M.SocksaddrFromNetIP(ap)); err != errReject {
			t.Fatalf("flowOf(%s) err = %v, want errReject", dst, err)
		}
	}
}

// The stacks give no onClose for TCP, nor may they for UDP: a flow that
// ends, or fails, must not take the core with it.
func TestFlowsWithoutOnClose(t *testing.T) {
	rt, err := route.New("direct", nil)
	if err != nil {
		t.Fatal(err)
	}
	e := &engine{ctx: context.Background(), rt: rt, phys: &physical{}, fake: newFakeIPs(nil), flows: newFlows()}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err == nil {
			io.Copy(c, c)
			c.Close()
		}
	}()
	app, stack := net.Pipe()
	done := make(chan struct{})
	go func() {
		e.NewConnectionEx(e.ctx, stack, M.ParseSocksaddr("172.19.0.1:50000"),
			M.SocksaddrFromNetIP(netip.MustParseAddrPort(ln.Addr().String())), nil)
		close(done)
	}()
	b := make([]byte, 2)
	if _, err := app.Write([]byte("hi")); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(app, b); err != nil || string(b) != "hi" {
		t.Fatalf("echo: %q, %v", b, err)
	}
	app.Close()
	<-done

	// A fake address that names nothing fails at once.
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	e.NewPacketConnectionEx(e.ctx, bufio.NewPacketConn(pc), M.ParseSocksaddr("172.19.0.1:50000"),
		M.ParseSocksaddr("198.18.0.9:443"), nil)
}

// The stack writes its headers in front of a datagram, in the room it
// asks for.
func TestUDPHeadroom(t *testing.T) {
	rt, err := route.New("direct", nil)
	if err != nil {
		t.Fatal(err)
	}
	e := &engine{ctx: context.Background(), rt: rt, phys: &physical{}, fake: newFakeIPs(nil), flows: newFlows()}
	echo, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer echo.Close()
	go func() {
		b := make([]byte, 64)
		n, from, err := echo.ReadFrom(b)
		if err == nil {
			echo.WriteTo(b[:n], from)
		}
	}()
	c := &stackConn{in: make(chan []byte, 1), out: make(chan string, 1), closed: make(chan struct{})}
	c.in <- []byte("hi")
	go e.NewPacketConnectionEx(e.ctx, c, M.ParseSocksaddr("172.19.0.1:50000"),
		M.SocksaddrFromNetIP(netip.MustParseAddrPort(echo.LocalAddr().String())), nil)
	if got := <-c.out; got != "hi" {
		t.Fatalf("echo: %q", got)
	}
	c.Close()
}

// stackConn is a flow as the stack gives it, wanting 28 bytes in front.
type stackConn struct {
	in     chan []byte
	out    chan string
	closed chan struct{}
	once   sync.Once
}

func (c *stackConn) FrontHeadroom() int { return 28 }

func (c *stackConn) ReadPacket(b *buf.Buffer) (M.Socksaddr, error) {
	select {
	case p := <-c.in:
		b.Write(p)
		return M.Socksaddr{}, nil
	case <-c.closed:
		return M.Socksaddr{}, net.ErrClosed
	}
}

func (c *stackConn) WritePacket(b *buf.Buffer, _ M.Socksaddr) error {
	defer b.Release()
	b.ExtendHeader(28)
	c.out <- string(b.Bytes()[28:])
	return nil
}

func (c *stackConn) Close() error                     { c.once.Do(func() { close(c.closed) }); return nil }
func (c *stackConn) LocalAddr() net.Addr              { return nil }
func (c *stackConn) SetDeadline(time.Time) error      { return nil }
func (c *stackConn) SetReadDeadline(time.Time) error  { return nil }
func (c *stackConn) SetWriteDeadline(time.Time) error { return nil }
