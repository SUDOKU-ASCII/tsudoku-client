package gui

import (
	"image/png"
	"math"
	"os"
	"testing"
	"time"

	"github.com/SUDOKU-ASCII/tsudoku-client/ctl"
	"github.com/SUDOKU-ASCII/tsudoku-client/profile"
	"github.com/egoist/mygo/ui"
)

func TestMain(m *testing.M) {
	if err := registerFonts(); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

// fakeApp is an app with a session that has run for a while, without a
// window or a core.
func fakeApp(ph phase) *App {
	st := &profile.Store{}
	cfg := profile.Defaults()
	cfg.ServerKey, cfg.PrivateKey = "Xk87sqxvH-zGh4", "pV0x2eLr9Qf"
	cfg.Server = "103.21.44.8:443"
	st.Add("Tokyo — Shibuya", cfg)
	cfg.Server = "sg.example.net:8443"
	cfg.LowEntropy = true
	st.Add("Singapore", cfg)
	cfg.Server = "fra.example.net:443"
	cfg.LowEntropy = false
	st.Add("Frankfurt", cfg)
	a := newApp(st, &usage{hours: map[int64][2]uint64{}})
	a.ses = &session{a: a, phase: ph}
	now := time.Now()
	for h := range 24 * 30 {
		t := now.Add(-time.Duration(h) * time.Hour)
		w := 0.5 + 0.5*math.Sin(float64(t.Hour())/24*2*math.Pi-1.6)
		w *= 0.55 + 0.45*math.Sin(float64(h/24)*0.9) // a rhythm of the days
		if t.Weekday() == time.Sunday {
			w *= 1.6
		}
		a.usage.add(t, uint64(w*40e6), uint64(w*900e6*(1+0.3*math.Sin(float64(h)))))
	}
	if ph == idle {
		return a
	}
	s := a.ses
	s.since = now.Add(-(1*time.Hour + 12*time.Minute + 9*time.Second))
	s.up, s.down = 48_300_000, 1_270_000_000
	s.delay = &ctl.Delay{MS: 42}
	for i := range 200 {
		x := float64(i)
		down := 400e3 + 300e3*math.Sin(x/9) + 250e3*math.Sin(x/3.1)
		if i > 150 && i < 170 {
			down += 3.2e6 * math.Sin((x-150)/20*math.Pi)
		}
		up := 40e3 + 30e3*math.Sin(x/5+1) + 20e3*math.Sin(x/2.3)
		if i%37 == 0 {
			down = 0
		}
		s.rate.push(sample{float32(max(up, 0)), float32(max(down, 0))})
	}
	s.at = now.Add(-2 * time.Second)
	for range 26 {
		a.v.puzzle.step()
	}
	hosts := []string{"www.google.com", "api.github.com", "i.ytimg.com", "", "baidu.com", "update.googleapis.com", "cdn.discordapp.com", "", "registry.npmjs.org", "time.apple.com"}
	for i, h := range hosts {
		cn := ctl.Connection{ID: string(rune('a' + i)), Network: "tcp", Inbound: "TUN", Host: h, Port: 443, Route: "proxy",
			Start: now.Add(-time.Duration(i*i*7+3) * time.Second), Up: uint64(i*i) * 3100, Down: uint64(i*i*i+1) * 41000}
		switch h {
		case "":
			cn.IP, cn.Network, cn.Port, cn.Rule = "142.250.72.14", "udp", 443, ""
		case "baidu.com":
			cn.Route, cn.Rule = "direct", "direct.txt"
		case "time.apple.com":
			cn.Inbound, cn.Port = "Socks5", 123
		}
		s.conns = append(s.conns, cn)
	}
	s.lists = []ctl.List{
		{Name: "AWAvenue-Ads-Rule-Clash.yaml", URL: "x", Route: "reject", Size: 812, Updated: now.Add(-3 * time.Hour), Heeded: true},
		{Name: "_DOMAIN-SUFFIX,github.com", Route: "proxy", Heeded: true},
		{Name: "direct.txt", URL: "x", Route: "direct", Size: 116254, Updated: now.Add(-3 * time.Hour), Heeded: true},
		{Name: "cncidr.txt", URL: "x", Route: "direct", Size: 8921, Updated: now.Add(-50 * time.Hour), Heeded: true},
	}
	msgs := []struct{ l, m string }{
		{"info", "tsudoku 2.0.0 starting, tun utun7 (gvisor)"},
		{"info", "dns: fake-ip 198.18.0.0/15, answering on 198.18.0.2:53"},
		{"debug", "pool: session 1 open to 103.21.44.8:443 in 84ms"},
		{"info", "rules: direct.txt 116254 rules, cncidr.txt 8921 rules"},
		{"warning", "rules: AWAvenue-Ads-Rule-Clash.yaml: download failed directly, trying through the server"},
		{"debug", "tcp www.google.com:443 → proxy"},
		{"error", "dial api.example.invalid:443: server: no such host"},
		{"info", "api: serving on 127.0.0.1:9090"},
	}
	for i, m := range msgs {
		s.logs.push(ctl.Log{Time: now.Add(time.Duration(i-len(msgs)) * 13 * time.Second), Level: m.l, Message: m.m})
	}
	a.v.tests = map[string]*ctl.Delay{a.st.Nodes[0].ID: {MS: 48}, a.st.Nodes[1].ID: {MS: 412}, a.st.Nodes[2].ID: {Error: "timeout"}}
	return a
}

// render draws a's view at w×h, settled, to $SNAP/name.png, and checks
// that what it made reads its signals in bindings and writes them in
// handlers, and asks for no frames once settled.
func render(t *testing.T, name string, a *App, w, h float32, dark, insets bool) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(a.view, w, h, ui.TesterOptions{Dark: dark, ReduceMotion: true})
	tt.SetScale(2)
	if insets {
		tt.SetInsets(44, 0, 24, 0)
	}
	tt.Frame()
	tt.Advance(2 * time.Second)
	tt.Frame()
	snapshot(t, name, tt)
	check(t, name, tt)
	return tt
}

func snapshot(t *testing.T, name string, tt *ui.Tester) {
	t.Helper()
	if dir := os.Getenv("SNAP"); dir != "" {
		f, err := os.Create(dir + "/" + name + ".png")
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(f, tt.Image())
		f.Close()
	}
}

func check(t *testing.T, name string, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("%s: signals read once: %v", name, u)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("%s: signals written where they should not be: %v", name, w)
	}
	if e := tt.StaticEffects(); len(e) > 0 {
		t.Errorf("%s: effects following nothing: %v", name, e)
	}
}

// withMobile runs fn as on a phone or a tablet.
func withMobile(on bool, fn func()) {
	old := mobile
	mobile = on
	defer func() { mobile = old }()
	fn()
}

// Each skin draws every page on the desktop, and the home, the nodes, the
// activity and the settings on a phone and on a tablet, light and dark.
func TestSkins(t *testing.T) {
	defer setSkin("")
	for _, sk := range skins {
		setSkin(sk.id)
		for _, dark := range []bool{false, true} {
			mode := "light"
			if dark {
				mode = "dark"
			}
			n := sk.id + "-" + mode
			for pg := range pages {
				a := fakeApp(running)
				a.page.Set(page(pg))
				render(t, n+"-"+pages[pg].name, a, 1040, 680, dark, false)
			}
			ed := fakeApp(running)
			ed.page.Set(pageNodes)
			ed.edit.Set(newEditor(&ed.st.Nodes[1]))
			render(t, n+"-edit", ed, 1040, 680, dark, false)
			withMobile(true, func() {
				for _, pg := range []page{pageOverview, pageNodes, pageLogs, pageSettings, pageUsage} {
					a := fakeApp(running)
					a.page.Set(pg)
					render(t, n+"-phone-"+pages[pg].name, a, 390, 844, dark, true)
				}
				render(t, n+"-tablet", fakeApp(running), 1180, 820, dark, true)
				render(t, n+"-tablet-upright", fakeApp(running), 820, 1180, dark, true)
			})
		}
	}
}

// The window idles: once drawn, it asks for no frames, even as a second
// of traffic passes.
func TestIdle(t *testing.T) {
	for _, phone := range []bool{false, true} {
		withMobile(phone, func() {
			a := fakeApp(running)
			tt := ui.NewTesterWith(a.view, 1040, 680, ui.TesterOptions{ReduceMotion: true})
			if phone {
				tt.Resize(390, 844)
			}
			tt.Frame()
			tt.Advance(2 * time.Second)
			tt.Frame()
			if tt.FrameRequested() {
				t.Errorf("phone %v: asks for frames idle", phone)
			}
			a.ses.rate.push(sample{1e5, 2e6})
			bump(a.t.traffic)
			tt.Frame()
			tt.Advance(2 * time.Second)
			tt.Frame()
			if tt.FrameRequested() {
				t.Errorf("phone %v: asks for frames after a second of traffic", phone)
			}
			if !tt.HasText("1.9") {
				t.Errorf("phone %v: the speed of the second does not show: %v", phone, tt.Texts())
			}
		})
	}
}

// In each skin the page takes the pointer: nothing a skin lays over the
// paper comes between it and what is clicked, on the desktop's rail or
// the phone's tabs.
func TestSkinsClick(t *testing.T) {
	defer setSkin("")
	for _, sk := range skins {
		setSkin(sk.id)
		for _, phone := range []bool{false, true} {
			withMobile(phone, func() {
				a := fakeApp(running)
				w, h := float32(1040), float32(680)
				if phone {
					w, h = 390, 844
				}
				tt := ui.NewTester(a.view, w, h)
				tt.Frame()
				if err := tt.Click(tr("Nodes")); err != nil {
					t.Fatalf("%s (phone %v): %v", sk.id, phone, err)
				}
				tt.Frame()
				if a.page.Peek() != pageNodes {
					t.Errorf("%s (phone %v): a click on Nodes went nowhere", sk.id, phone)
				}
			})
		}
	}
}

// A skin unknown, as one of a later version, is the default; the trans
// skin took neobrutalism's place.
func TestSkinOf(t *testing.T) {
	if skinOf("") != skins[0] || skinOf("nope") != skins[0] {
		t.Error("an unknown skin is not the default")
	}
	if skinOf("neo").id != "trans" {
		t.Error("neobrutalism is not the trans skin")
	}
	for _, sk := range skins {
		if skinOf(sk.id) != sk {
			t.Errorf("%s: not found", sk.id)
		}
	}
}

// The skin chosen in the settings sets the view in it at once.
func TestSetSkin(t *testing.T) {
	defer setSkin("")
	a := fakeApp(running)
	a.page.Set(pageSettings)
	tt := ui.NewTester(a.view, 1040, 900)
	tt.Frame()
	trans := skinOf("trans")
	if err := tt.Click(trans.label()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if cur != trans || a.st.Settings.Skin != "trans" {
		t.Fatalf("the skin is %s, saved %q", cur.id, a.st.Settings.Skin)
	}
	if _, ok := tt.AccessNamed("♡"); !ok {
		t.Error("the page was not made anew in the skin")
	}
	check(t, "set skin", tt)
}

// A node edited low-entropy is saved so, and its link says so.
func TestEditLowEntropy(t *testing.T) {
	a := fakeApp(idle)
	a.page.Set(pageNodes)
	tt := ui.NewTester(a.view, 1040, 900)
	tt.Frame()
	a.edit.Set(newEditor(&a.st.Nodes[0]))
	tt.Frame()
	tt.Advance(time.Second)
	if err := tt.Click(tr("Low entropy")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(tr("Save")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	n := a.st.Nodes[0]
	if !n.Config.LowEntropy {
		t.Fatal("the node was not saved low-entropy")
	}
	if a.edit.Peek() != nil {
		t.Error("the editor stayed open")
	}
	cfg, _, err := profile.ParseLink(n.Config.Link(n.Name))
	if err != nil || !cfg.LowEntropy {
		t.Errorf("the link lost it: %v", err)
	}
	check(t, "edit", tt)
}

// Android's back closes what is open over a page, and goes back from a
// page to the overview, not out of the app.
func TestPhoneBack(t *testing.T) {
	withMobile(true, func() {
		a := fakeApp(running)
		tt := ui.NewTesterWith(a.view, 390, 844, ui.TesterOptions{ReduceMotion: true})
		a.page.Set(pageNodes)
		tt.Frame()
		for name, open := range map[string]func(){
			"editor": func() { a.edit.Set(newEditor(&a.st.Nodes[0])) },
			"share":  func() { a.qr.Set(a.st.Nodes[0].ID) },
			"menu":   func() { a.menu.Set(a.st.Nodes[0].ID) },
		} {
			open()
			tt.Frame()
			tt.Advance(time.Second)
			tt.Key(0, ui.KeyEscape) // as Android's back comes to what is open
			tt.Frame()
			tt.Advance(time.Second)
			if a.edit.Peek() != nil || a.qr.Peek() != "" || a.menu.Peek() != "" {
				t.Errorf("back left the %s open", name)
			}
			if a.page.Peek() != pageNodes {
				t.Errorf("back on the %s went to page %v", name, a.page.Peek())
			}
		}
		tt.Key(0, ui.KeyBack)
		tt.Frame()
		if a.page.Peek() != pageOverview {
			t.Errorf("back on the nodes went to %v", a.page.Peek())
		}
		a.page.Set(pageRules)
		tt.Frame()
		tt.Key(0, ui.KeyBack)
		tt.Frame()
		if a.page.Peek() != pageSettings {
			t.Errorf("back on the rules went to %v, not the settings", a.page.Peek())
		}
	})
}

// The phone's tabs open their pages, the activity on what it showed last.
func TestPhoneTabs(t *testing.T) {
	withMobile(true, func() {
		a := fakeApp(running)
		tt := ui.NewTester(a.view, 390, 844)
		tt.Frame()
		for i, want := range []page{pageNodes, pageLogs, pageSettings, pageOverview} {
			name := tabs[[]int{1, 2, 3, 0}[i]].name
			if err := tt.Click(tr(name)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if a.page.Peek() != want {
				t.Fatalf("tab %s shows page %v, want %v", name, a.page.Peek(), want)
			}
		}
		a.actC.Set(true)
		if err := tt.Click(tr("Activity")); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if a.page.Peek() != pageConns {
			t.Errorf("the activity tab shows page %v, want the connections", a.page.Peek())
		}
		check(t, "tabs", tt)
	})
}

// The window's view goes from the desktop's to the phone's as a tablet
// turns, and what it shows stays.
func TestPhoneOrTablet(t *testing.T) {
	withMobile(true, func() {
		a := fakeApp(running)
		tt := ui.NewTester(a.view, 1180, 820)
		tt.Frame()
		for _, sz := range []struct {
			w, h  float32
			phone bool
		}{{1180, 820, false}, {820, 1180, false}, {390, 844, true}, {844, 390, false}} {
			tt.Resize(sz.w, sz.h)
			tt.Frame()
			if a.v.phone != sz.phone {
				t.Errorf("%vx%v: phone %v, want %v", sz.w, sz.h, a.v.phone, sz.phone)
			}
		}
		check(t, "turns", tt)
	})
}

// The panel shows the state, and switches the session.
func TestPanel(t *testing.T) {
	a := fakeApp(running)
	tt := ui.NewTester(a.panelView, panelWidth, 420)
	tt.Frame()
	snapshot(t, "panel", tt)
	if !tt.HasText(a.st.Nodes[0].Name) {
		t.Error("the panel shows no node")
	}
	check(t, "panel", tt)
}

// The language chosen sets the view in it at once.
func TestChinese(t *testing.T) {
	defer setLang("en")
	a := fakeApp(running)
	tt := ui.NewTester(a.view, 1040, 680)
	tt.Frame()
	a.setLanguage("zh")
	tt.Frame()
	if !tt.HasText("已连接.") {
		t.Errorf("the overview is not in Chinese: %v", tt.Texts())
	}
	a.setLanguage("en")
}

// Android's back, which comes as Escape, goes back from a page of the
// settings to them.
func TestPhoneEscapeBack(t *testing.T) {
	withMobile(true, func() {
		a := fakeApp(running)
		a.page.Set(pageRules)
		tt := ui.NewTesterWith(a.view, 390, 844, ui.TesterOptions{ReduceMotion: true})
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if a.page.Peek() != pageSettings {
			t.Errorf("back on the rules went to %v", a.page.Peek())
		}
	})
}
