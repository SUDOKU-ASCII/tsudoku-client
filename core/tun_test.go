package core

import (
	"context"
	"io"
	"net"
	"net/netip"
	"testing"

	"github.com/sagernet/sing/common/bufio"
	M "github.com/sagernet/sing/common/metadata"

	"github.com/SUDOKU-ASCII/tsudoku/route"
)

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
