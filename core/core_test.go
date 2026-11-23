package core

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-client/profile"
	"github.com/SUDOKU-ASCII/tsudoku/session"

	"golang.org/x/net/dns/dnsmessage"
)

func TestFakeIPs(t *testing.T) {
	f := newFakeIPs(nil)
	a, b := f.addr("a.example"), f.addr("b.example")
	if a == b || !fakeNet.Contains(a) || a == fakeNet.Addr() {
		t.Fatalf("addresses %v %v", a, b)
	}
	if f.addr("a.example") != a {
		t.Fatal("a name's address changed")
	}
	if n, fake := f.name(a); n != "a.example" || !fake {
		t.Fatalf("name(%v) = %q, %v", a, n, fake)
	}
	if n, fake := f.name(netip.MustParseAddr("198.18.200.1")); n != "" || !fake {
		t.Fatal("an unused fake address named something")
	}
	if _, fake := f.name(netip.MustParseAddr("1.1.1.1")); fake {
		t.Fatal("a real address taken as fake")
	}
	// A successor keeps the names, and gives the next.
	h := f.export()
	if len(h.Names) != 3 {
		t.Fatalf("exported %d names, want the 3 up to the last used", len(h.Names))
	}
	g := newFakeIPs(h)
	if n, _ := g.name(b); n != "b.example" || g.addr("c.example") == a || g.addr("c.example") == b {
		t.Fatal("the successor lost the pool")
	}
	// Round: the oldest name loses its address.
	for i := range fakeSize {
		f.addr(strconv.Itoa(i) + ".example")
	}
	if n, _ := f.name(a); n == "a.example" {
		t.Fatal("the pool did not come round")
	}
	if len(f.addrs) >= fakeSize {
		t.Fatalf("%d names kept", len(f.addrs))
	}
}

func ask(t *testing.T, name string, typ dnsmessage.Type) []byte {
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{ID: 7, RecursionDesired: true})
	b.StartQuestions()
	b.Question(dnsmessage.Question{Name: dnsmessage.MustNewName(name), Type: typ, Class: dnsmessage.ClassINET})
	m, err := b.Finish()
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func parse(t *testing.T, m []byte) (dnsmessage.Header, []dnsmessage.Resource) {
	var p dnsmessage.Parser
	h, err := p.Start(m)
	if err != nil {
		t.Fatal(err)
	}
	p.SkipAllQuestions()
	rs, err := p.AllAnswers()
	if err != nil {
		t.Fatal(err)
	}
	return h, rs
}

func TestDNSAnswer(t *testing.T) {
	d := &dnsServer{fake: newFakeIPs(nil)}
	resp, _, _ := d.answer(ask(t, "Example.COM.", dnsmessage.TypeA))
	h, rs := parse(t, resp)
	if h.ID != 7 || !h.Response || h.RCode != dnsmessage.RCodeSuccess || len(rs) != 1 {
		t.Fatalf("A: %+v %v", h, rs)
	}
	ip := netip.AddrFrom4(rs[0].Body.(*dnsmessage.AResource).A)
	if n, _ := d.fake.name(ip); n != "example.com" || rs[0].Header.TTL != fakeTTL {
		t.Fatalf("A: %v names %q", ip, n)
	}
	for _, typ := range []dnsmessage.Type{dnsmessage.TypeAAAA, dnsmessage.TypeHTTPS} {
		resp, _, _ := d.answer(ask(t, "example.com.", typ))
		if h, rs := parse(t, resp); h.RCode != dnsmessage.RCodeSuccess || len(rs) != 0 {
			t.Fatalf("%v: want no data, got %v %v", typ, h.RCode, rs)
		}
	}
	// The fake address's reverse name gives the name back.
	b := ip.As4()
	rev := []byte{}
	for i := 3; i >= 0; i-- {
		rev = append(rev, []byte(netip.AddrFrom4([4]byte{0, 0, 0, b[i]}).String()[6:]+".")...)
	}
	resp, _, _ = d.answer(ask(t, string(rev)+"in-addr.arpa.", dnsmessage.TypePTR))
	if _, rs := parse(t, resp); len(rs) != 1 || rs[0].Body.(*dnsmessage.PTRResource).PTR.String() != "example.com." {
		t.Fatalf("PTR: %v", rs)
	}
	// Local names and private reverse names go to the local network,
	// others to DoH.
	for name, want := range map[string]bool{"printer.local.": true, "nas.": true, "1.1.168.192.in-addr.arpa.": true,
		"1.1.1.1.in-addr.arpa.": false} {
		typ := dnsmessage.TypeA
		if len(name) > 12 {
			typ = dnsmessage.TypePTR
		}
		resp, q, local := d.answer(ask(t, name, typ))
		if resp != nil || q == nil || local != want {
			t.Errorf("%s: answered %v, local %v", name, resp != nil, local)
		}
	}
	if resp, q, _ := d.answer([]byte{1, 2, 3}); resp != nil || q != nil {
		t.Fatal("garbage answered")
	}
}

func TestReverseAddr(t *testing.T) {
	for name, want := range map[string]string{
		"4.3.2.1.in-addr.arpa": "1.2.3.4",
		"b.a.9.8.7.6.5.0.4.0.0.0.3.0.0.0.2.0.0.0.1.0.0.0.0.0.0.0.1.2.3.4.ip6.arpa": "4321:0:1:2:3:4:567:89ab",
		"3.2.1.in-addr.arpa": "", "x.3.2.1.in-addr.arpa": "", "example.com": "",
	} {
		ip, ok := reverseAddr(name)
		if ok != (want != "") || ok && ip != netip.MustParseAddr(want) {
			t.Errorf("%s: %v %v, want %q", name, ip, ok, want)
		}
	}
}

func TestNameservers(t *testing.T) {
	resolv := "# comment\nnameserver 192.168.1.1\nnameserver 127.0.0.53\nnameserver fe80::1%en0\nnameserver 192.168.1.1\nnameserver 172.19.0.2\n"
	got := nameservers([]byte(resolv), "nameserver")
	if !slices.Equal(got, []netip.Addr{netip.MustParseAddr("192.168.1.1"), netip.MustParseAddr("fe80::1%en0")}) {
		t.Errorf("resolv.conf: %v", got)
	}
	scutil := "resolver #1\n  nameserver[0] : 10.0.0.1\n  nameserver[1] : 198.18.0.5\n  if_index : 14 (en0)\n"
	got = nameservers([]byte(scutil), "nameserver")
	if !slices.Equal(got, []netip.Addr{netip.MustParseAddr("10.0.0.1")}) {
		t.Errorf("scutil: %v", got)
	}
}

// A core that can't start says why, and undoes what it did.
func TestStartFails(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	st := &ctl.Start{Config: profile.Defaults()}
	st.Config.Server, st.Config.Listen = "127.0.0.1:1", ln.Addr().String()
	_, st.Config.ServerKey = session.GenerateKey()
	st.Config.PrivateKey, _ = session.GenerateKey()
	// It names the address taken; the words for why are the system's.
	if _, err := start(st); err == nil || !strings.Contains(err.Error(), ln.Addr().String()) {
		t.Fatalf("start: %v", err)
	}
}

// The external API's changes of mode and log level reach the client, and
// its log level is ours.
func TestExternalTells(t *testing.T) {
	l, err := ctl.Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	tok := ctl.Token()
	acc := make(chan *ctl.Conn)
	go func() { c, _ := l.Accept(tok, time.Now().Add(5*time.Second), nil); acc <- c }()
	c, err := ctl.Dial(l.Addr(), tok)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	client := <-acc
	defer client.Close()
	logTo.Store(c)
	defer logTo.Store(nil)

	st := &ctl.Start{Config: profile.Defaults()}
	st.Config.Server, st.Config.Rules = "127.0.0.1:1", []string{"_DOMAIN-SUFFIX,example.com"}
	_, st.Config.ServerKey = session.GenerateKey()
	st.Config.PrivateKey, _ = session.GenerateKey()
	e, err := start(st)
	if err != nil {
		t.Fatal(err)
	}
	defer e.stop()
	h := e.external()
	do := func(method, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, "/configs", strings.NewReader(body)))
		return rec
	}
	if rec := do(http.MethodPatch, `{"mode":"Direct","log-level":"debug"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("patch: %d %s", rec.Code, rec.Body)
	}
	for {
		var ev ctl.Event
		if err := client.Recv(&ev); err != nil {
			t.Fatal(err)
		}
		if ev.Mode != "" || ev.Level != "" {
			if ev.Mode != "direct" || ev.Level != "debug" {
				t.Fatalf("told %+v", ev)
			}
			break
		}
	}
	var cf struct {
		Mode     string
		LogLevel string `json:"log-level"`
	}
	json.Unmarshal(do(http.MethodGet, "").Body.Bytes(), &cf)
	if cf.Mode != "direct" || cf.LogLevel != "debug" {
		t.Fatalf("configs %+v", cf)
	}
	for _, body := range []string{`{"mode":"nowhere"}`, `{"log-level":"loud"}`, `{"port":1}`} {
		if rec := do(http.MethodPatch, body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", body, rec.Code)
		}
	}
}

// Serve runs a core in the same process, hands over to a successor on
// Respawn, and stops cleanly when the client closes.
func TestServe(t *testing.T) {
	l, err := ctl.Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	tok := ctl.Token()
	go Serve(l.Addr(), tok)
	c, err := l.Accept(tok, time.Now().Add(5*time.Second), nil)
	if err != nil {
		t.Fatal(err)
	}
	st := &ctl.Start{Config: profile.Defaults()}
	st.Config.Server, st.Config.Rules = "127.0.0.1:1", []string{"_DOMAIN-SUFFIX,example.com"}
	_, st.Config.ServerKey = session.GenerateKey()
	st.Config.PrivateKey, _ = session.GenerateKey()
	if err := c.Send(st); err != nil {
		t.Fatal(err)
	}
	var ev ctl.Event
	for ev.Ready == nil {
		if err := c.Recv(&ev); err != nil {
			t.Fatal(err)
		}
	}

	nextTok := ctl.Token()
	if err := c.Send(ctl.Command{Respawn: nextTok}); err != nil {
		t.Fatal(err)
	}
	for ev.Handover == nil {
		if err := c.Recv(&ev); err != nil {
			t.Fatal(err)
		}
	}
	c.Close()

	c2, err := l.Accept(nextTok, time.Now().Add(5*time.Second), nil)
	if err != nil {
		t.Fatal(err)
	}
	st.Handover = ev.Handover
	if err := c2.Send(st); err != nil {
		t.Fatal(err)
	}
	ev = ctl.Event{}
	for ev.Ready == nil {
		if err := c2.Recv(&ev); err != nil {
			t.Fatal(err)
		}
	}
	c2.Close()
}

// Quiet stops 1 Hz traffic ticks and holds logs in memory while no window
// watches, then flushes both as soon as watching resumes.
func TestQuiet(t *testing.T) {
	l, err := ctl.Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	tok := ctl.Token()
	go Serve(l.Addr(), tok)
	c, err := l.Accept(tok, time.Now().Add(5*time.Second), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	st := &ctl.Start{Config: profile.Defaults()}
	st.Config.Server, st.Config.Rules = "127.0.0.1:1", []string{"_DOMAIN-SUFFIX,example.com"}
	_, st.Config.ServerKey = session.GenerateKey()
	st.Config.PrivateKey, _ = session.GenerateKey()
	if err := c.Send(st); err != nil {
		t.Fatal(err)
	}
	var ev ctl.Event
	for ev.Ready == nil {
		if err := c.Recv(&ev); err != nil {
			t.Fatal(err)
		}
	}

	q := true
	if err := c.Send(ctl.Command{Quiet: &q}); err != nil {
		t.Fatal(err)
	}
	// Ensure serve() processed Quiet by issuing a synchronous round-trip command.
	if err := c.Send(ctl.Command{Lists: true}); err != nil {
		t.Fatal(err)
	}
	for {
		ev = ctl.Event{}
		if err := c.Recv(&ev); err != nil {
			t.Fatal(err)
		}
		if ev.Lists != nil {
			break
		}
	}

	logf(lInfo, "held while sleeping 1")
	logf(lWarn, "held while sleeping 2")

	// Over 1.25 seconds of silence, neither Traffic nor Log may wake the socket.
	quietOK := make(chan ctl.Event, 1)
	go func() {
		var next ctl.Event
		if c.Recv(&next) == nil {
			quietOK <- next
		}
	}()
	select {
	case unexpected := <-quietOK:
		t.Fatalf("core woke socket while quiet: %+v", unexpected)
	case <-time.After(1250 * time.Millisecond):
	}

	q = false
	if err := c.Send(ctl.Command{Quiet: &q}); err != nil {
		t.Fatal(err)
	}
	events := make(chan ctl.Event, 8)
	go func() {
		if first, ok := <-quietOK; ok {
			events <- first
		}
		for {
			var next ctl.Event
			if c.Recv(&next) != nil {
				return
			}
			events <- next
		}
	}()
	var got1, got2, gotTraffic bool
	deadline := time.After(3 * time.Second)
	for !got1 || !got2 || !gotTraffic {
		select {
		case next := <-events:
			for _, l := range next.Logs {
				if l.Message == "held while sleeping 1" {
					got1 = true
				}
				if l.Message == "held while sleeping 2" {
					got2 = true
				}
			}
			if next.Traffic != nil {
				gotTraffic = true
			}
		case <-deadline:
			t.Fatalf("timed out waiting for wake flush (got1=%v got2=%v traffic=%v)", got1, got2, gotTraffic)
		}
	}
}

// Quiet and idle, the core looks less often, but the seconds it holds for
// the chart still count every second that passed.
func TestQuietSecondsWhole(t *testing.T) {
	if testing.Short() {
		t.Skip("waits for the core to slow its looks")
	}
	l, err := ctl.Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	tok := ctl.Token()
	go Serve(l.Addr(), tok)
	c, err := l.Accept(tok, time.Now().Add(5*time.Second), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	st := &ctl.Start{Config: profile.Defaults()}
	st.Config.Server = "127.0.0.1:1"
	_, st.Config.ServerKey = session.GenerateKey()
	st.Config.PrivateKey, _ = session.GenerateKey()
	if err := c.Send(st); err != nil {
		t.Fatal(err)
	}
	var ev ctl.Event
	for ev.Ready == nil {
		if err := c.Recv(&ev); err != nil {
			t.Fatal(err)
		}
	}

	q := true
	if err := c.Send(ctl.Command{Quiet: &q}); err != nil {
		t.Fatal(err)
	}
	quiet := time.Now()
	time.Sleep(stillEvery + time.Duration(stillLooks+2)*time.Second) // slowed, mid look
	q = false
	if err := c.Send(ctl.Command{Quiet: &q}); err != nil {
		t.Fatal(err)
	}
	away := time.Since(quiet)
	for {
		ev = ctl.Event{}
		if err := c.Recv(&ev); err != nil {
			t.Fatal(err)
		}
		if ev.Traffic != nil && len(ev.Traffic.Seconds) > 0 {
			break
		}
	}
	// A tick may have sent just as Quiet came: a second either way.
	if got, want := len(ev.Traffic.Seconds), int(away/time.Second); got < want-1 || got > want+1 {
		t.Fatalf("held %d seconds over %v away", got, away)
	}
}
