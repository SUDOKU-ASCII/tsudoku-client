package core

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/netip"
	"testing"

	"github.com/SUDOKU-ASCII/tsudoku/route"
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
