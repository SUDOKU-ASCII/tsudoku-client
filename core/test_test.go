package core

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku/proxy"
	"github.com/SUDOKU-ASCII/tsudoku/session"

	"github.com/SUDOKU-ASCII/tsudoku-desktop/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-desktop/profile"
)

// TestNode tests a node through a real server, and leaves nothing open.
func TestNode(t *testing.T) {
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	defer web.Close()
	spriv, spub := session.GenerateKey()
	cpriv, _ := session.GenerateKey()
	cred, _ := session.Credential(cpriv)
	hs, err := session.NewServer(spriv, []string{cred}, 0)
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go proxy.NewServer(hs, nil, nil).Serve(ln)

	var open atomic.Int32
	dial := func(ctx context.Context, network, address string) (net.Conn, error) {
		c, err := (&net.Dialer{}).DialContext(ctx, network, address)
		if err == nil {
			open.Add(1)
			c = &counted{Conn: c, open: &open}
		}
		return c, err
	}
	cfg := profile.Defaults()
	cfg.Server, cfg.ServerKey, cfg.PrivateKey = ln.Addr().String(), spub, cpriv
	d := testNode(context.Background(), &ctl.Test{ID: "a", URL: web.URL, Config: cfg}, dial)
	if d.ID != "a" || d.Error != "" || d.MS < 1 {
		t.Fatalf("delay %+v", d)
	}
	if n := open.Load(); n != 0 {
		t.Fatalf("%d connections left open", n)
	}
	cfg.ServerKey, _ = session.GenerateKey() // the wrong key
	if d := testNode(context.Background(), &ctl.Test{ID: "b", URL: web.URL, Config: cfg}, dial); d.Error == "" {
		t.Fatal("a wrong key passed")
	}
	time.Sleep(10 * time.Millisecond)
	if n := open.Load(); n != 0 {
		t.Fatalf("%d connections left open", n)
	}
}

type counted struct {
	net.Conn
	open   *atomic.Int32
	closed atomic.Bool
}

func (c *counted) Close() error {
	if !c.closed.Swap(true) {
		c.open.Add(-1)
	}
	return c.Conn.Close()
}
