package core

import (
	"bytes"
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku/route"
	"github.com/sagernet/quic-go"
)

func TestSniff(t *testing.T) {
	for _, tc := range []struct {
		host  string
		hello func(net.Conn)
	}{
		{"www.bilibili.com", func(c net.Conn) { tls.Client(c, &tls.Config{ServerName: "www.bilibili.com"}).Handshake() }},
		{"example.cn", func(c net.Conn) { io.WriteString(c, "GET / HTTP/1.1\r\nHost: example.cn:8080\r\n\r\n") }},
		{"", func(c net.Conn) { io.WriteString(c, "SSH-2.0-OpenSSH_9.9\r\n") }},
	} {
		a, b := net.Pipe()
		go tc.hello(a)
		conn, host := sniff(b)
		if host != tc.host {
			t.Errorf("sniffed %q, not %q", host, tc.host)
		}
		// What was read is read again, and then what follows.
		go io.WriteString(a, "after")
		buf := make([]byte, 64<<10)
		n, _ := io.ReadAtLeast(conn, buf, 5)
		if n < 5 || (tc.host == "example.cn" && string(buf[:4]) != "GET ") {
			t.Errorf("%q: read %q", tc.host, buf[:n])
		}
		a.Close()
		b.Close()
	}
}

func TestByAddress(t *testing.T) {
	rt, err := route.New("pac", []string{"127.0.0.0/8"})
	if err != nil {
		t.Fatal(err)
	}
	e := &engine{rt: rt} // the system resolves, for a name of its own
	if ips, err := net.DefaultResolver.LookupHost(context.Background(), "localhost.localdomain"); err != nil || ips[0] != "127.0.0.1" {
		t.Skip(ips, err) // under a TUN, or without the name
	}
	if ip, rule := e.byAddress(context.Background(), "localhost.localdomain"); !ip.IsLoopback() || rule == "" {
		t.Errorf("by address: %v %q", ip, rule)
	}
	if ip, rule := e.byAddress(context.Background(), "127.0.0.1"); ip.IsValid() || rule != "" {
		t.Errorf("an address by address: %v %q", ip, rule)
	}
	rt.SetMode("global")
	if ip, rule := e.byAddress(context.Background(), "localhost.localdomain"); ip != (netip.Addr{}) || rule != "" {
		t.Errorf("global mode by address: %v %q", ip, rule)
	}
}

func TestSniffQUIC(t *testing.T) {
	for _, v := range []quic.Version{quic.Version1, quic.Version2} {
		ln, err := net.ListenPacket("udp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		go quic.DialAddr(ctx, ln.LocalAddr().String(), &tls.Config{ServerName: "www.bilibili.com", NextProtos: []string{"h3"}},
			&quic.Config{Versions: []quic.Version{v}})
		var h quicHello
		name, ok := "", false
		buf := make([]byte, 2048)
		for i := 0; i < 4 && !ok; i++ {
			ln.SetReadDeadline(time.Now().Add(time.Second))
			n, _, err := ln.ReadFrom(buf)
			if err != nil {
				t.Fatal(v, err)
			}
			if !h.add(bytes.Clone(buf[:n])) {
				t.Fatal(v, "not an Initial")
			}
			name, ok = h.serverName()
		}
		if name != "www.bilibili.com" {
			t.Errorf("%v: sniffed %q", v, name)
		}
		cancel()
		ln.Close()
	}
	var h quicHello
	if h.add([]byte("\x17\x03\x03 not QUIC at all")) {
		t.Error("TLS taken for QUIC")
	}
}

func TestDoHAddrs(t *testing.T) {
	if l := dohAddrs(nil); len(l) != 2 || l[0].String() != "223.5.5.5" {
		t.Errorf("by default %v", l)
	}
	if l := dohAddrs([]string{"https://dns.alidns.com/dns-query", "https://[2400:3200::1]/dns-query"}); len(l) != 1 || !l[0].Is6() {
		t.Errorf("given %v", l)
	}
}
